# Data Model — Menu catalog

**Feature**: `specs/mavil-002-menu-catalog` | **Date**: 2026-12-04 | **Plan**: [plan.md](./plan.md)

## 1. Quy ước chung

- PostgreSQL `littlecafe_commerce`; snake_case DB; PascalCase Go; camelCase JSON.
- ID UUIDv7; tiền `BIGINT` VND; thời gian `TIMESTAMPTZ`/`Asia/Ho_Chi_Minh`.
- `branch_id`, `menu_item_id`, `order_id` là tham chiếu mềm/ID; không FK xuyên service.
- Audit dùng `audit_log`/`audit.Recorder` shared; feature không tạo bảng audit riêng.

## 2. Entity `MenuItem` (`menu_items`)

| Field | Type | Constraint | Ghi chú |
|---|---|---|---|
| `id` | uuid | PK | UUIDv7 |
| `name` | varchar(255) | NOT NULL | Tên món |
| `price` | bigint | NOT NULL, >= 0 | Giá global VND |
| `status` | varchar(16) | NOT NULL | `DRAFT`, `PUBLISHED`, `ARCHIVED` |
| `available` | boolean | NOT NULL default true | Availability global |
| `published_at` | timestamptz | NULL | Lần publish gần nhất |
| `archived_at` | timestamptz | NULL | Khi archive |
| `created_at` | timestamptz | NOT NULL | Audit |
| `updated_at` | timestamptz | NOT NULL | Audit |

**Status transitions**:
- `DRAFT → PUBLISHED` (publish)
- `PUBLISHED → DRAFT` (unpublish)
- `DRAFT/PUBLISHED → ARCHIVED` (archive; terminal, không hard-delete)

**Indexes**: `(status, created_at DESC, id DESC)`, `(available)`.

## 3. Entity `BranchMenuOverride` (`branch_menu_overrides`)

| Field | Type | Constraint | Ghi chú |
|---|---|---|---|
| `id` | uuid | PK | UUIDv7 |
| `menu_item_id` | uuid | NOT NULL, index | Tham chiếu menu item |
| `branch_id` | uuid | NOT NULL, index | Branch |
| `price` | bigint | NOT NULL, >= 0 | Giá override VND |
| `effective_at` | timestamptz | NOT NULL | Bắt đầu hiệu lực |
| `status` | varchar(16) | NOT NULL | `PROPOSED`, `APPROVED`, `REJECTED`, `SUPERSEDED` |
| `proposed_by` | uuid | NOT NULL | Manager account |
| `approved_by` | uuid | NULL | Admin account |
| `approved_at` | timestamptz | NULL | |
| `superseded_at` | timestamptz | NULL | Set khi override mới thay thế |
| `created_at` | timestamptz | NOT NULL | |
| `updated_at` | timestamptz | NOT NULL | |

**Rules**:
- Manager chỉ tạo `PROPOSED` tại branch có active grant.
- Admin approve → `APPROVED`, set `approved_by/at`; reject → `REJECTED`.
- Override mới approved có `effective_at > effective_at` của override active sẽ
  thay thế: set override cũ `status=SUPERSEDED`, `superseded_at = new.effective_at`.
- `effective_at <=` override active → `409`.
- Không xóa override; giữ lịch sử.

**Indexes**: `(menu_item_id, branch_id, status, effective_at DESC)`.

## 4. Entity `PickupSlot` (`pickup_slots`)

| Field | Type | Constraint | Ghi chú |
|---|---|---|---|
| `id` | uuid | PK | UUIDv7 |
| `branch_id` | uuid | NOT NULL, index | Branch |
| `start_at` | timestamptz | NOT NULL | Bắt đầu khung giờ |
| `end_at` | timestamptz | NOT NULL | Kết thúc khung giờ |
| `capacity` | integer | NOT NULL, >= 0 | Tổng chỗ |
| `reserved` | integer | NOT NULL, >= 0, <= capacity | Chỗ đang giữ |
| `status` | varchar(16) | NOT NULL | `DRAFT`, `PUBLISHED`, `ARCHIVED` |
| `created_at` | timestamptz | NOT NULL | |
| `updated_at` | timestamptz | NOT NULL | |

**Rules**:
- `start_at < end_at`.
- `available = capacity - reserved`.
- Reserve atomic: `UPDATE ... SET reserved = reserved + 1 WHERE id = ? AND reserved < capacity` (hoặc lock).
- Capacity giảm không dưới `reserved`.
- Status transitions: `DRAFT → PUBLISHED → ARCHIVED`; `PUBLISHED → DRAFT` (unpublish).

**Indexes**: `(branch_id, status, start_at)`.

## 5. Entity `PickupSlotReservation` (`pickup_slot_reservations`)

| Field | Type | Constraint | Ghi chú |
|---|---|---|---|
| `id` | uuid | PK | UUIDv7 |
| `slot_id` | uuid | NOT NULL, index | FK `pickup_slots(id)` cùng DB |
| `order_id` | uuid | NOT NULL, index | Order tham chiếu mềm |
| `status` | varchar(16) | NOT NULL | `HELD`, `CONFIRMED`, `RELEASED`, `EXPIRED` |
| `expires_at` | timestamptz | NOT NULL | TTL 15 phút cho `HELD` |
| `released_at` | timestamptz | NULL | Khi release/expire |
| `created_at` | timestamptz | NOT NULL | |

**Rules**:
- Một order pre-order có tối đa một reservation active (`HELD`/`CONFIRMED`).
- Tạo reservation ngay khi order `PENDING_PAYMENT`; TTL 15 phút.
- Payment confirmed → `CONFIRMED` (không release theo TTL).
- Payment fail/hủy/hết TTL → `RELEASED`/`EXPIRED`, giảm `reserved`.
- Release idempotent: không giảm hai lần.
- Không hard-delete reservation; giữ audit.

**Indexes**: `(slot_id, status)`, `(order_id, status)`, `(expires_at)` cho job expire.

## 6. Effective price resolution

```text
given menuItemID, branchID, at=now:
  override = approved override for (menuItemID, branchID)
             where effective_at <= at and (superseded_at is null or superseded_at > at)
             order by effective_at desc
  price = override.price if exists else menuItem.price (PUBLISHED + available)
```

- Chỉ dùng item `PUBLISHED` + `available=true`.
- Override `PROPOSED`/`REJECTED`/`SUPERSEDED` không ảnh hưởng giá.

## 7. Migration outline

Một migration timestamp `YYYYMMDDHHMMSS_create_menu_catalog.sql`:
1. `menu_items` + indexes/check.
2. `branch_menu_overrides` + indexes/check.
3. `pickup_slots` + indexes/check.
4. `pickup_slot_reservations` + indexes/FK slot.
5. Down: drop reservations → slots → overrides → menu_items.

**Blocker**: order feature đã có migration Commerce; cần exception/merge order trước.
