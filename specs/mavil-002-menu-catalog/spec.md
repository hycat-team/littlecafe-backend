# Feature Specification: Menu catalog (published menu, price, pickup slots)

**Feature Branch**: `feat/menu-catalog`

**Created**: 2026-12-04

**Status**: Draft

**Input**: Menu catalog — menu global + branch price override, publish/unpublish, pickup slot cho pre-order; phục vụ order và khách xem menu.

## Clarifications

### Session 2026-12-04

- Q: MenuItem availability là global hay override theo branch? → A: Global; branch chỉ override giá.
- Q: Override trùng/overlap khoảng hiệu lực xử lý thế nào? → A: Reject overlap; một item + branch chỉ có một override hiệu lực tại một thời điểm.
- Q: Pickup slot capacity/reservation thuộc ai? → A: Menu catalog sở hữu capacity + reserve/release; order gọi contract khi giữ/nhả chỗ.
- Q: Override cũ hết hiệu lực thế nào khi chỉ có effectiveAt? → A: Override mới đã duyệt thay thế override cũ từ effectiveAt; cũ vẫn giữ lịch sử.
- Q: Reservation pickup slot chạy thế nào? → A: Reserve ngay khi tạo pre-order PENDING_PAYMENT; TTL 15 phút; fail/hủy/hết hạn thì release; capacity được giảm nhưng không dưới reserved.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Guest/Guardian xem menu published theo branch (Priority: P1)

Guest hoặc Guardian mở menu của một branch và thấy các món đang published, còn
phục vụ, với giá hiệu lực của branch (giá global hoặc override đã được duyệt).
Không thấy món draft/archived hoặc override chưa duyệt.

**Why this priority**: Đây là nguồn dữ liệu bắt buộc để order tính giá và để khách
quyết định mua; không có luồng này thì order không thể tạo đúng price snapshot.

**Independent Test**: Với một branch, một menu item global published và một
override đã duyệt, gọi API đọc menu bằng Guest và kiểm tra chỉ thấy món published,
đúng giá hiệu lực, không thấy món archived.

**Acceptance Scenarios**:

1. **Given** menu item global đang published và branch không có override,
   **When** Guest đọc menu branch,
   **Then** thấy món với giá global.
2. **Given** branch có override đã duyệt và còn hiệu lực,
   **When** Guest đọc menu branch,
   **Then** thấy giá override, không phải giá global.
3. **Given** menu item đang draft/archived hoặc override chưa duyệt,
   **When** Guest đọc menu branch,
   **Then** không thấy item/override đó.

---

### User Story 2 - Admin quản lý menu global (Priority: P2)

Admin tạo/cập nhật món global, đặt giá VND, publish/unpublish hoặc archive món.
Thay đổi giá/chỉnh sửa không làm thay đổi price snapshot của order cũ.

**Why this priority**: Cần nguồn menu chuẩn trước khi Manager có thể override hoặc
order có thể bán món.

**Independent Test**: Admin tạo một món, publish, sửa giá, unpublish; kiểm tra
menu đọc được đúng version và order cũ vẫn giữ snapshot (order test riêng).

**Acceptance Scenarios**:

1. **Given** Admin đã đăng nhập,
   **When** Admin tạo món với giá VND hợp lệ,
   **Then** món ở trạng thái draft và chưa hiện cho Guest.
2. **Given** món draft,
   **When** Admin publish,
   **Then** món hiện trong menu published của branch (nếu không bị override chặn).
3. **Given** món đang published,
   **When** Admin archive/unpublish,
   **Then** món không còn hiện cho Guest; order mới không thể chọn món đó.

---

### User Story 3 - Manager đề xuất giá branch, Admin duyệt (Priority: P3)

Manager đề xuất giá override cho một món tại branch mình phụ trách. Override chỉ
có hiệu lực sau khi Admin duyệt; Manager không tự duyệt và không sửa giá global.

**Why this priority**: DEC-014 cho phép giá global + branch override nhưng yêu cầu
Admin duyệt; thiếu luồng này thì branch không thể có giá riêng hợp lệ.

**Independent Test**: Manager branch A tạo override, Guest vẫn thấy giá global;
Admin approve, Guest thấy giá override; Manager branch B không thấy/không sửa
override của branch A.

**Acceptance Scenarios**:

1. **Given** Manager có active grant tại branch A,
   **When** Manager tạo override cho món published,
   **Then** override ở trạng thái chờ duyệt và chưa ảnh hưởng giá hiển thị.
2. **Given** override đang chờ duyệt,
   **When** Admin approve,
   **Then** override có hiệu lực theo `effectiveAt` và giá branch đổi tương ứng.
3. **Given** Manager branch B,
   **When** Manager cố sửa override branch A,
   **Then** bị từ chối `403`.
4. **Given** override bị reject hoặc hết hiệu lực,
   **When** Guest đọc menu,
   **Then** dùng giá global.

---

### User Story 4 - Pickup slot cho pre-order (Priority: P4)

Manager/Admin cấu hình pickup slot của branch (khung giờ nhận pre-order) và khách
xem slot còn khả dụng trước khi đặt. Cách quản lý capacity/reservation cần được
chốt ở clarify.

**Why this priority**: Order pre-order cần slot hợp lệ; capacity/reservation do
Menu catalog sở hữu nên order chỉ gọi contract.

**Independent Test**: Tạo slot published cho branch với capacity, đọc danh sách
slot; reserve/release và kiểm tra không overbook; slot archived/hết hạn không hiện.

**Acceptance Scenarios**:

1. **Given** branch có pickup slot published còn hiệu lực và còn capacity,
   **When** Guest/Guardian đọc slot,
   **Then** thấy slot với thời gian bắt đầu/kết thúc và trạng thái còn chỗ.
2. **Given** slot đã archive/hết hạn,
   **When** đọc slot,
   **Then** không thấy slot đó.
3. **Given** Manager branch A,
   **When** tạo/sửa slot branch B,
   **Then** bị từ chối `403`.
4. **Given** slot còn đúng một chỗ,
   **When** hai reserve đồng thời,
   **Then** một thành công, một `409`; release trả chỗ đúng.

---

### Edge Cases

- Giá âm/không hợp lệ: từ chối `400`.
- Override trùng/overlap khoảng hiệu lực cho cùng item/branch: từ chối `409`;
  override mới có `effectiveAt` muộn hơn sẽ thay thế override cũ.
- Override chưa duyệt hoặc bị reject: không ảnh hưởng giá hiển thị.
- Món bị archive khi đang có override: override không còn hiệu lực hiển thị.
- Branch bị disable: menu/slot của branch không còn phục vụ.
- Request trùng (create/update/approve): idempotent/replay hoặc `409`.
- Pickup slot hết chỗ/không khả dụng: trả `409`; reserve/release atomic; reservation
  hết TTL 15 phút hoặc khi order fail/hủy thì release.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Menu item global MUST có tên, giá VND, trạng thái
  (`DRAFT`/`PUBLISHED`/`ARCHIVED`) và trạng thái còn phục vụ. Availability là
  global; branch chỉ override giá.
- **FR-002**: Admin MUST tạo/cập nhật/publish/unpublish/archive menu item global;
  không hard-delete item đã từng published. `PUBLISHED → DRAFT` khi unpublish;
  `ARCHIVED` là terminal (không republish; tạo item mới nếu cần).
- **FR-003**: Manager MUST tạo được đề xuất giá override cho menu item tại branch
  mình có active grant; override MUST có `branchId`, `menuItemId`, giá VND và
  `effectiveAt`. Override mới đã duyệt MUST thay thế override cũ từ `effectiveAt`;
  `effectiveAt` trùng/trước override hiện hành bị từ chối `409`.
- **FR-004**: Chỉ Admin được approve/reject override; override chưa approve MUST
  NOT ảnh hưởng giá hiển thị.
- **FR-005**: Giá hiệu lực của món tại branch MUST là override đã approve và còn
  hiệu lực; nếu không có thì dùng giá global published.
- **FR-006**: Guest/Guardian MUST đọc được menu published của branch; chỉ trả món
  published và còn phục vụ, không trả draft/archived/override chưa duyệt.
- **FR-007**: Staff/Manager MUST đọc được menu theo branch phục vụ; Manager MUST
  chỉ thấy/đề xuất override trong branch mình có grant; cross-branch MUST bị
  `403`.
- **FR-008**: Pickup slot MUST thuộc branch, có thời gian bắt đầu/kết thúc,
  capacity và trạng thái publish; Manager/Admin MUST quản lý slot theo quyền.
  Menu catalog MUST sở hữu capacity và cung cấp reserve/release cho order.
- **FR-009**: Hệ thống MUST chỉ trả pickup slot published/còn hiệu lực cho
  Guest/Guardian; slot archived/hết hạn MUST NOT hiển thị.
- **FR-010**: Mutation quan trọng (tạo/sửa/publish item, tạo/approve override,
  tạo/sửa slot) MUST idempotent bằng `Idempotency-Key`.
- **FR-011**: Mọi thay đổi publish/archive/override approval MUST có audit trail.
- **FR-012**: Giá MUST là số nguyên VND; thời gian `TIMESTAMPTZ` theo
  `Asia/Ho_Chi_Minh`; `effectiveAt` quyết định thời điểm override có hiệu lực.
- **FR-013**: Message client-facing MUST localize `vi` mặc định và `en`;
  identifier/log nội bộ giữ tiếng Anh.
- **FR-014**: Contract-first; không thêm endpoint/RPC/event ngoài contract đã duyệt.
- **FR-015**: Hệ thống MUST không tạo entity/route/event/fixture minh hoạ ngoài
  phạm vi menu/pickup slot.
- **FR-016**: Reserve/release pickup slot capacity MUST atomic. Reservation MUST
  được tạo ngay khi order pre-order vào `PENDING_PAYMENT`, có TTL 15 phút (theo
  `payment.expired_minutes`); thanh toán fail/hủy/hết hạn MUST release; hết
  capacity trả `409`. Capacity có thể giảm nhưng MUST NOT thấp hơn `reserved`.

### Key Entities *(include if data involved)*

- **MenuItem**: món global; tên, giá VND, trạng thái, còn phục vụ; version theo
  thời gian publish.
- **BranchMenuOverride**: giá override cho một món tại một branch; `branchId`,
  `menuItemId`, giá, `effectiveAt`, trạng thái duyệt, người duyệt/thời điểm.
- **PickupSlot**: khung giờ nhận pre-order của branch; start/end, capacity,
  trạng thái publish; Menu catalog sở hữu reserve/release capacity.
- **Branch**: do Commerce/Identity sở hữu; menu/override/slot chỉ lưu `branchId`.
- **PriceSnapshot**: thuộc order; menu chỉ cung cấp giá hiệu lực tại thời điểm đọc.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% món hiển thị cho Guest là published, còn phục vụ và không
  archived.
- **SC-002**: 100% giá hiển thị đúng override đã duyệt còn hiệu lực; nếu không có
  override thì đúng giá global.
- **SC-003**: 100% override chưa duyệt/bị reject không ảnh hưởng giá hiển thị.
- **SC-004**: 100% thao tác publish/archive/override approval có audit.
- **SC-005**: 100% request trùng với cùng idempotency key không tạo bản ghi trùng.
- **SC-006**: Manager chỉ thao tác được trong branch có grant; 100% cross-branch
  bị từ chối.
- **SC-007**: 100% pickup slot hiển thị là published/còn hiệu lực; slot hết hạn
  không hiển thị.
- **SC-008**: 0 trường hợp overbook pickup slot; reserve/release atomic và trả
  đúng capacity còn lại.

## Assumptions

- Nguồn đã duyệt: `DEC-014` (menu/giá global + branch override; Admin duyệt
  override; branch do Admin tạo), ERD `Menu`/`BranchMenuOverride`, `WF-002`.
- Admin quản lý menu global; Manager đề xuất override tại branch; Admin duyệt.
- Branch do Commerce/Identity sở hữu; menu chỉ lưu `branchId`, không FK xuyên DB.
- Giá là số nguyên VND; `effectiveAt` theo `Asia/Ho_Chi_Minh`.
- `effectiveAt` trong quá khứ được hiểu là có hiệu lực ngay; nếu trùng/trước
  override hiện hành thì bị từ chối `409` (supersede rule).
- Tên món không bắt buộc unique; phân biệt bằng `menuItemId`.
- Branch existence/active do Identity; menu chỉ lưu `branchId` và fail closed nếu
  contract xác nhận branch không hợp lệ.
- Feature này **không** làm order lifecycle/payment/voucher/3D/RAG.
- Hình ảnh/category/description món chưa có trong nguồn đã duyệt → ngoài scope
  cho đến khi có yêu cầu.
- Pickup slot capacity/reservation thuộc Menu catalog; order gọi reserve/release
  contract khi tạo/hủy pre-order; TTL 15 phút theo `payment.expired_minutes`.
- Availability là global; branch override chỉ thay đổi giá, không thay đổi
  availability.

## Out of Scope

- Order lifecycle, payment/refund, wallet/ledger, voucher/promotion.
- Hình ảnh/media, category, description món (chưa có nguồn đã duyệt).
- Giao diện quản trị/frontend; feature chỉ cung cấp contract/API.
- 3D guide, RAG, activity/competition booking.
- Dữ liệu mẫu/fixture hoặc endpoint ngoài menu/pickup slot.
