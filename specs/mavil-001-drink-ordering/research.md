# Research — Đặt đồ uống (Drink ordering)

**Feature**: `specs/mavil-001-drink-ordering` | **Date**: 2026-12-04 | **Plan**: [plan.md](./plan.md)

## 1. Phạm vi và dependency

**Decision**: Feature sở hữu Order module và order lifecycle. Menu published,
payment/refund và assignment là contract ngoài feature; plan định nghĩa port ở
`application/ports` và không triển khai implementation của các contract này
trong feature hiện tại.

**Rationale**: Clarification chốt Menu và payment/refund thuộc feature sau; order
vẫn cần contract để biên dịch và test. Tách port giữ boundary và cho phép feature
sau cắm implementation mà không sửa use case.

**Alternatives considered**:
- Nhúng menu/payment implementation vào order: loại vì vượt scope và trộn module.
- Chờ toàn bộ dependency rồi mới làm order: loại vì block feature và không có
  artifact để review.
- Gọi trực tiếp DB/repository của module khác: loại vì vi phạm Constitution II.

**Bổ sung sau clarify**:
- Cash tại quầy: order giữ `PENDING_PAYMENT`; Staff ghi nhận cash mới chuyển
  `PAID`, sau đó mới accept/prepare.
- Pickup slot: Menu/branch contract quyết định slot/capacity; order chỉ lưu
  `pickupSlotStart/End` và validate `start < end`, không tự quản capacity.

## 2. State machine

**Decision**: Order dùng các trạng thái:
`PENDING_PAYMENT → PAID → PREPARING → SERVED → COMPLETED`.
Nhánh hủy: `PENDING_PAYMENT → CANCELLED` (không hoàn); `PAID → CANCELLED` khi
đủ điều kiện, kèm refund obligation bên ngoài; order chỉ chuyển `REFUNDED` sau
khi nhận xác nhận credit thành công. Không cho hủy/hoàn khi đã `PREPARING` trong
feature này (policy chưa chốt).

**Rationale**: Bám WF-002 và BR-010/BR-011; tách trạng thái order khỏi trạng thái
refund obligation để không đánh dấu hoàn tất khi credit chưa xảy ra.

**Alternatives considered**:
- Dùng `REFUNDED` ngay khi hủy: loại vì có thể credit fail.
- Thêm state mới ngoài workflow: loại vì Constitution/DDD yêu cầu không tạo state
  ngoài tài liệu.

## 3. Price snapshot

**Decision**: Mỗi order line lưu `menu_item_id`, `item_name_snapshot`,
`unit_price_snapshot`, `quantity`, `line_total`; order lưu `subtotal`, `total`.
Giá lấy từ menu published tại thời điểm tạo order; thay đổi menu sau đó không ảnh
hưởng order cũ.

**Rationale**: BR-010/BR-018 yêu cầu order lookup và đối soát đúng giá; ERD có
`PriceSnapshot`. Snapshot tránh phụ thuộc dữ liệu menu thay đổi.

**Alternatives considered**:
- Join menu live khi đọc order: loại vì giá có thể đổi, phá audit/refund.
- Lưu JSON toàn bộ menu: loại vì khó query/đối soát.

## 4. Idempotency

**Decision**: Dùng `shared/presentation/middleware.IdempotencyMiddleware` cho
`createOrder`, `cancelOrder` và các mutation order quan trọng; scope
`userId + method + path + key`, TTL 24h; thiếu key → 400; payload khác → 409;
Redis lỗi → 503 fail closed.

**Rationale**: BR/API convention yêu cầu idempotency cho order/payment/cancel;
dùng middleware sẵn có, không tự viết store.

**Alternatives considered**:
- Idempotency tự viết trong use case: loại vì trùng shared middleware và dễ lệch.
- Không idempotent: loại vì retry client có thể tạo đơn trùng.

## 5. Pagination và query

**Decision**: `GET /order/orders` dùng cursor pagination mặc định (`limit` 20,
max 100, `cursor` opaque, `ORDER BY created_at DESC, id DESC`); filter theo
`status`, `branchId`, `accountId` theo quyền; không dùng offset cho client-facing.

**Rationale**: API convention §7; cursor ổn định khi order tăng.

**Alternatives considered**:
- Offset: loại cho client-facing; chỉ dùng admin table nếu có.

## 6. Authorization

**Decision**: Kiểm tra theo thứ tự: authN → role → branch → ownership →
assignment/state. Guardian chỉ thấy/hủy order của mình; Staff chỉ vận hành order
trong branch/assignment; Manager chỉ branch được grant; cross-branch → 403.

**Rationale**: DEC-013, BR-005/BR-009, Constitution Access Control.

**Alternatives considered**:
- Chỉ kiểm tra role: loại vì bỏ qua ownership/assignment.
- Cho Manager thấy mọi branch: loại vì trái DEC-013.

## 7. Walk-in và cash

**Decision**: Walk-in dùng cùng `POST /order/orders` với `serviceMode=WALK_IN`
(hoặc operation riêng nếu contract cần), do Staff tạo; không account/wallet,
không pre-order; ghi transaction/payment reference do contract ngoài trả về.

**Rationale**: BR-015/BR-019/BR-025; walk-in vẫn cần order/participant record.

**Alternatives considered**:
- Tạo endpoint/entity riêng cho walk-in: loại nếu không cần thiết; ưu tiên tái sử
  dụng order aggregate với discriminator.

## 8. Contract và error code

**Decision**: Thiết kế operation/schema trong `contracts/order-api.md` (feature),
sau đó cập nhật canonical `contracts/openapi/components.yaml` và regenerate
`generated.gen.go`. Error code nghiệp vụ mới dùng prefix `ORDER_` và phải đăng ký
tại `littlecafe-docs/api/error-codes.md` trước khi dùng.

**Rationale**: Contract-first + error registry (Constitution I/III, API convention).

**Alternatives considered**:
- Trả message string tự do: loại vì client khó rẽ nhánh.
- Đặt code trong handler: loại vì registry/CI check.

## 9. Database và migration

**Decision**: Một migration Goose timestamp trong
`services/commerce/database/migrations/`, tạo `orders` và `order_lines` (+ index
theo `branch_id`, `account_id`, `status`, `created_at`). Không FK xuyên service;
`menu_item_id` là tham chiếu mềm + snapshot. `account_id` nullable cho walk-in.

**Rationale**: Data-and-migrations convention; một open feature/một service.

**Alternatives considered**:
- Nhiều migration nhỏ: loại để giảm conflict; một migration cho feature.
- FK sang menu nếu menu ở feature khác: loại vì cross-feature/cross-service
  dependency và thứ tự migration.

## 10. Test strategy

**Decision**:
- Unit test: state machine, price snapshot, authorization matrix, idempotency
  interaction, cancel eligibility.
- Repository test: migration chạy trên DB rỗng; index/constraint.
- Contract test: OpenAPI generate + handler compile; request/response shape.
- Integration: dùng contract stub cho menu/payment/refund/assignment; ghi rõ
  end-to-end bị block đến khi feature dependency có implementation thật.

**Rationale**: Gate phase scoped `go test -race`; không chạy full `make check`
giữa phase. Test double chỉ ở test, không tạo fixture production.

**Alternatives considered**:
- E2E thật khi chưa có dependency: loại vì tạo mock production/fixture trái quy
  tắc.

## 11. Out of scope (ghi nhận)

- Voucher/promotion (cần quyết định mới).
- Hoàn một phần sau khi bắt đầu pha chế (policy chưa chốt).
- Menu management, payment/refund ledger, top-up/withdrawal, payout.
- Delivery, kits/e-commerce, activity/competition, 3D, RAG.

## 12. Menu integration update (2026-12-04)

- `MenuReader` đổi sang `GetEffectiveMenu`, `GetPickupSlot`,
  `ReservePickupSlot`, `ReleasePickupSlot`.
- Pre-order chọn `pickupSlotId`, reserve trong cùng UoW với tạo order (TTL 15m),
  snapshot start/end; release khi cancel/payment fail/expire.
- Order lưu `pickupSlotId`/`pickupReservationId`; migration mới thêm cột.
- E2E vẫn chờ Menu implementation + Identity.
