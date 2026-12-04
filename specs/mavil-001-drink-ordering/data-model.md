# Data Model — Đặt đồ uống (Drink ordering)

**Feature**: `specs/mavil-001-drink-ordering` | **Date**: 2026-12-04 | **Plan**: [plan.md](./plan.md)

## 1. Quy ước chung

- DB: PostgreSQL `littlecafe_commerce`, snake_case; Go exported field dùng
  PascalCase; JSON client-facing camelCase.
- ID: UUIDv7 (`shared/pkg/id`).
- Tiền: `BIGINT` / `int64`, đơn vị VND, không âm; không dùng floating point.
- Thời gian: `TIMESTAMPTZ`, business calendar `Asia/Ho_Chi_Minh`.
- Mọi tham chiếu account dùng **`account_id`** (Go `AccountID`, JSON `accountId`).
- Không FK xuyên service. `menu_item_id` là tham chiếu mềm + snapshot; payment/
  refund reference do contract ngoài cung cấp.
- Audit dùng `audit_log` dùng chung; feature không tạo bảng audit riêng.

## 2. Entity `Order` (`orders`)

| Field | Type | Constraint | Ghi chú |
|---|---|---|---|
| `id` | uuid | PK | UUIDv7 |
| `branch_id` | uuid | NOT NULL, index | Branch sở hữu bởi Commerce/Identity; order chỉ lưu ID |
| `account_id` | uuid | NULL, index | Guardian/owner; NULL cho walk-in; quy ước `account_id` |
| `service_mode` | varchar(32) | NOT NULL | `TABLE_SERVICE`, `COUNTER_COLLECTION`, `PRE_ORDER`, `WALK_IN` |
| `status` | varchar(32) | NOT NULL, index | `PENDING_PAYMENT`, `PAID`, `PREPARING`, `SERVED`, `COMPLETED`, `CANCELLED`, `REFUNDED` |
| `subtotal` | bigint | NOT NULL, >= 0 | Tổng trước giảm giá (feature này không có voucher) |
| `total` | bigint | NOT NULL, >= 0 | Số tiền phải trả |
| `pickup_slot_id` | uuid | NULL, index | Slot được chọn; bắt buộc khi `service_mode=PRE_ORDER` |
| `pickup_reservation_id` | uuid | NULL, index | Reservation do Menu trả về khi reserve |
| `pickup_slot_start` | timestamptz | NULL | Snapshot từ Menu; bắt buộc khi `PRE_ORDER` |
| `pickup_slot_end` | timestamptz | NULL | Snapshot từ Menu; bắt buộc khi `PRE_ORDER` |
| `payment_method` | varchar(16) | NULL | `WALLET`, `DIRECT_QR`, `CASH`; set khi payment được xác nhận |
| `payment_reference` | varchar(128) | NULL | Tham chiếu payment/cash receipt bên ngoài; không lưu secret |
| `paid_at` | timestamptz | NULL | Set khi payment được xác nhận |
| `cancelled_at` | timestamptz | NULL | Set khi hủy |
| `refund_requested_at` | timestamptz | NULL | Set khi tạo yêu cầu hoàn |
| `refunded_at` | timestamptz | NULL | Set khi credit hoàn thành |
| `created_at` | timestamptz | NOT NULL | Audit/order lookup |
| `updated_at` | timestamptz | NOT NULL | Audit |

**Indexes**:
- `(branch_id, created_at DESC, id DESC)` cho danh sách theo branch.
- `(account_id, created_at DESC, id DESC)` cho Guardian.
- `(status, created_at DESC)` cho vận hành/lọc trạng thái.

**Uniqueness**: không có natural unique key; idempotency do middleware/Redis.
Nếu cần chống trùng theo client, dùng `Idempotency-Key` thay vì unique DB.

## 3. Entity `OrderLine` (`order_lines`)

| Field | Type | Constraint | Ghi chú |
|---|---|---|---|
| `id` | uuid | PK | UUIDv7 |
| `order_id` | uuid | NOT NULL, FK `orders(id)`, index | Cùng module/DB |
| `menu_item_id` | uuid | NOT NULL | Tham chiếu mềm tới menu item (feature Menu) |
| `item_name_snapshot` | varchar(255) | NOT NULL | Tên tại thời điểm đặt |
| `unit_price_snapshot` | bigint | NOT NULL, >= 0 | Giá tại thời điểm đặt |
| `quantity` | integer | NOT NULL, > 0 | Số lượng |
| `line_total` | bigint | NOT NULL, >= 0 | `unit_price_snapshot * quantity` |
| `created_at` | timestamptz | NOT NULL | Audit |

**Constraint**: `line_total = unit_price_snapshot * quantity` được kiểm tra ở
domain/use case; DB có `CHECK (quantity > 0 AND unit_price_snapshot >= 0 AND line_total >= 0)`.

## 4. Entity ngoài feature (tham chiếu)

| Entity | Owner | Cách order dùng |
|---|---|---|
| Account | Commerce/Identity | Chỉ lưu `account_id`; không đọc bảng account |
| MenuItem / BranchMenuOverride | Feature Menu (deferred) | Qua `MenuReader` port; lưu snapshot |
| Payment / PaymentStatus | Feature thanh toán (deferred) | Qua `PaymentPort`; lưu `payment_reference` + `paid_at` |
| RefundObligation | Feature thanh toán (deferred) | Qua `RefundPort`; order lưu mốc thời gian/ref |
| Staff assignment | Identity/Experience (theo quyết định hiện hành) | Qua `AssignmentChecker` port; không đọc DB khác |

## 5. State transitions

| From | Event | To | Guard | Side effect |
|---|---|---|---|---|
| — | Create order | `PENDING_PAYMENT` | menu published, input hợp lệ | Price snapshot, idempotency record |
| `PENDING_PAYMENT` | Payment confirmed | `PAID` | payment/ref hợp lệ | `paid_at`, `payment_reference` |
| `PENDING_PAYMENT` | Staff records cash at counter | `PAID` | Staff assignment/branch | `paid_at`, `payment_method=CASH`, `payment_reference`, audit |
| `PENDING_PAYMENT` | Payment fail/expire | `CANCELLED` | — | `cancelled_at`; không hoàn |
| `PENDING_PAYMENT` | Guardian cancel | `CANCELLED` | owner | Không hoàn |
| `PAID` | Staff accept | `PREPARING` | assignment + branch | Audit |
| `PAID` | Cancel eligible | `CANCELLED` | trước prep, đủ điều kiện | `refund_requested_at`, refund obligation |
| `PREPARING` | Serve | `SERVED` | assignment | Audit |
| `SERVED` | Complete | `COMPLETED` | assignment | Audit |
| `CANCELLED` | Refund credited | `REFUNDED` | refund confirmed | `refunded_at`, audit |
| `CANCELLED` | Refund credit fail | `CANCELLED` | — | Giữ obligation; retry; không `REFUNDED` |

**Không cho phép trong feature này**: hủy/hoàn sau `PREPARING` (policy chưa chốt);
chuyển trực tiếp `PENDING_PAYMENT → PREPARING`.

## 6. Validation rules

- `service_mode=PRE_ORDER` ⇒ chọn `pickup_slot_id` published; order reserve qua
  Menu contract (TTL 15 phút), snapshot `pickup_slot_start/end`, release khi
  cancel/fail/expire; order không tự quản capacity.
- `service_mode=WALK_IN` ⇒ `account_id NULL`; Guardian flow ⇒ `account_id NOT NULL`.
- Order phải có ít nhất một `OrderLine`; quantity > 0.
- `total = subtotal` trong feature này (không voucher/discount).
- `payment_reference` không bắt buộc với cash tại quầy; vẫn phải có xác nhận
  payment từ contract ngoài trước `PAID`.
- Không log `payment_reference` nếu chứa dữ liệu nhạy cảm; không log PII.

## 7. Migration outline

Một migration timestamp `YYYYMMDDHHMMSS_create_orders.sql` (tạo bằng
`make migrate-create svc=commerce name=create_orders`):

1. `CREATE TABLE orders (...)` + check constraints + indexes.
2. `CREATE TABLE order_lines (...)` + FK `order_id` + check constraints.
3. `-- +goose Down`: drop `order_lines`, `orders`.

Không tạo bảng menu/payment/refund/assignment trong feature này.
