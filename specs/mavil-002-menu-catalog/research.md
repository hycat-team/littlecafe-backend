# Research — Menu catalog

**Feature**: `specs/mavil-002-menu-catalog` | **Date**: 2026-12-04 | **Plan**: [plan.md](./plan.md)

## 1. Module placement

**Decision**: Menu thuộc Commerce/Order module theo ERD. Entity/repository/usecase/
handler nằm trong `services/commerce/internal/modules/order/**`; không tạo module
`menu` riêng.

**Rationale**: ERD ghi `Commerce | Order | Menu, BranchMenuOverride, ...`; thêm
module mới sẽ trái architecture hiện hành và cần ADR.

**Alternatives considered**:
- Module `menu` riêng trong Commerce: cô lập file tốt hơn nhưng trái ERD/DDD và
  tăng boundary không có trong tài liệu.
- Service riêng: over-engineering, trái DEC-008.

**Risk**: feature order đang có code trong cùng package; phải merge order trước
hoặc serialize/rebase. Nếu developer muốn tách module `menu`, cần ADR + plan lại.

## 2. Contract surface

**Decision**: HTTP endpoints dưới `/api/v1/order`:
- Public read: `GET /order/menu?branchId=...`, `GET /order/pickup-slots?branchId=...`.
- Admin menu item: `GET/POST /order/menu-items`, `PATCH /order/menu-items/{menuItemId}`,
  `POST /order/menu-items/{menuItemId}/publish`, `/archive`.
- Override: `GET /order/menu-items/{menuItemId}/overrides`, `POST .../overrides`
  (Manager), `POST /order/menu-overrides/{overrideId}/approve|reject` (Admin).
- Pickup slot admin: `GET/POST /order/pickup-slots`, `PATCH /order/pickup-slots/{slotId}`,
  `POST /order/pickup-slots/{slotId}/publish|archive`.
- Reserve/release capacity là **application interface nội bộ Commerce**, không
  phải HTTP public. Order feature gọi qua port `MenuReader`/`PickupSlotReserver`
  sau merge.

**Rationale**: Nginx route `/api/v1/order/**` → Commerce; resource plural/kebab;
không thêm HTTP nội bộ cho reserve/release.

**Alternatives considered**:
- gRPC cho menu/order: cùng service, không cần.
- HTTP public reserve/release: mở surface không cần thiết, khó bảo vệ.

## 3. Effective price

**Decision**: Giá hiệu lực = override approved mới nhất có `effective_at <= now`
cho `(menuItemId, branchId)`; nếu không có thì giá global published. Override mới
approved thay thế override cũ từ `effectiveAt`; `effectiveAt` trùng/trước override
hiện hành bị `409`. Giữ lịch sử override; không xóa.

**Rationale**: Clarify chốt supersede; tránh overlap/giá không xác định; order
price snapshot vẫn do order lưu.

**Alternatives considered**:
- Thêm `endsAt`: rõ nhưng thêm field/validation; clarify chọn supersede.
- Cho overlap/latest wins: mơ hồ, khó audit.

## 4. Pickup slot reservation

**Decision**: `capacity`, `reserved`, `available = capacity - reserved`.
Reserve ngay khi order pre-order vào `PENDING_PAYMENT`; TTL 15 phút theo
`payment.expired_minutes`; release khi payment fail/hủy/hết hạn. Reserve/release
atomic (transaction + row lock/optimistic version). Capacity có thể giảm nhưng
không dưới `reserved`; hết capacity trả `409`.

**Rationale**: Clarify chốt mô hình; tránh overbook khi nhiều người đặt chỗ cuối.

**Alternatives considered**:
- Reserve sau thanh toán: đơn giản nhưng race/overbook.
- Không reserve: không đảm bảo capacity.
- Capacity cố định sau publish: kém linh hoạt.

## 5. RBAC và Identity dependency

**Decision**: Admin quản lý global menu; Manager đề xuất override/slot tại branch
có active grant; Admin approve/reject; Guest/Guardian đọc public; Staff đọc menu
theo branch. Handler cần Identity auth middleware set actor context; trước khi có
Identity, chỉ làm application/domain + test bằng `dto.Actor`/stub.

**Rationale**: DEC-013/DEC-014; cùng dependency với order feature.

**Alternatives considered**:
- Tự parse JWT/header trong menu handler: loại vì trùng Identity và không an toàn.
- Bỏ qua branch check: loại vì trái RBAC.

## 6. Idempotency và audit

**Decision**: Mutation tạo/sửa/publish/archive item, tạo/approve/reject override,
tạo/sửa/publish/archive slot dùng `Idempotency-Key`. Audit các thao tác
publish/archive/override approval/reservation release qua `audit.Recorder`.

**Rationale**: API convention + Constitution; audit retention DEC-025.

**Alternatives considered**:
- Không idempotent: retry tạo bản ghi trùng.
- Audit trong handler: dễ bỏ sót; đặt ở use case.

## 7. Data và migration

**Decision**: Một migration Goose tạo `menu_items`, `branch_menu_overrides`,
`pickup_slots`, `pickup_slot_reservations`; index theo branch/status/effective_at/
slot; unique/constraint chống overlap; check money/capacity. `menu_item_id`,
`branch_id`, `order_id` là tham chiếu mềm/ID, không FK xuyên service.

**Rationale**: Data-and-migrations convention; atomic reservation cần bảng
reservation + counter.

**Alternatives considered**:
- Không bảng reservation, chỉ counter: khó audit/release/idempotency.
- Nhiều migration nhỏ: tăng conflict; một migration cho feature.

**Blocker**: order feature đã có migration Commerce; cần developer exception hoặc
merge order trước.

## 8. Testing

**Decision**:
- Unit: effective price/override supersede, status transitions, capacity math,
  reservation TTL/release, authorization.
- Repository: migration on empty DB; unique/overlap/atomic capacity.
- Contract: OpenAPI generate + handler compile.
- Handler/E2E: blocked by Identity; dùng fake actor/port trong test.

**Rationale**: Gate scoped test-race; full `make check` close-out.

## 9. Open dependencies / risks

- Identity auth middleware (handlers, branch context) — deferred D-02.
- Branch existence/status (Identity) — deferred D-03.
- Order feature merge (same Commerce module/migration/contract) — exception approved
  2026-12-04; merge order first, menu rebase.
- Order integration: developer approved 2026-12-04 — order feature updates
  `MenuReader`/use cases when resumed; menu provides implementation (D-01).
- Contract/DI/router shared files — serialize/rebase.
