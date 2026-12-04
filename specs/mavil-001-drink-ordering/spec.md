# Feature Specification: Đặt đồ uống (Drink ordering)

**Feature Branch**: `feat/drink-ordering`

**Created**: 2026-12-04

**Status**: Draft

**Input**: Order (WF-002) — Guardian đặt đồ uống tại quán/pre-order, thanh toán, Staff phục vụ, hủy/hoàn tiền; voucher/promotion để deferred.

## Clarifications

### Session 2026-12-04

- Q: Phần ví/thanh toán có thuộc feature order này không? → A: Không; payment/refund là feature riêng, order chờ feature đó (không tự implement debit/credit/refund/ledger).
- Q: Menu/giá có thuộc feature order này không? → A: Không; Menu để lại cho lần Spec Kit spec tiếp theo, order chỉ đọc menu đã published.
- Q: Xử lý thứ tự khi Menu/payment để sau? → A: Payment/refund để tương lai, không chặn và không bàn lại ở feature này; các phần còn lại của order làm bình thường.
- Q: Guardian trả tiền mặt tại quầy thì order ở trạng thái nào? → A: Giữ `PENDING_PAYMENT`; Staff ghi nhận cash thì mới chuyển `PAID`, sau đó mới accept/prepare.
- Q: Pickup slot của pre-order do ai quyết định? → A: Menu quyết định slot/capacity; order chọn `pickupSlotId`, reserve/release qua contract, snapshot `pickupSlotStart/End`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Guardian đặt và theo dõi đơn đồ uống (Priority: P1)

Guardian đã đăng nhập chọn món từ menu đang published, chọn hình thức
table service, counter collection hoặc pre-order pickup slot, thanh toán bằng
ví, direct QR hoặc tiền mặt tại quầy, rồi theo dõi trạng thái phục vụ. Nếu hủy
trước khi quán bắt đầu pha chế, Guardian được yêu cầu hoàn 100% qua contract
payment/refund; order chỉ `REFUNDED` khi contract xác nhận credit thành công.

**Why this priority**: Đây là luồng giá trị cốt lõi của WF-002; không có luồng
này thì các phần vận hành/đối soát phía sau không có dữ liệu.

**Independent Test**: Có thể test độc lập bằng một Guardian, một menu published
và một branch active: tạo order, thanh toán, xem trạng thái, hủy trước prep và
kiểm tra ví/ledger mà không cần Staff thao tác.

**Acceptance Scenarios**:

1. **Given** Guardian đã đăng nhập, menu/branch đang published và món còn phục vụ,
   **When** Guardian tạo order với các món/số lượng và hình thức nhận,
   **Then** order được tạo với price snapshot tại thời điểm đặt và ở trạng thái
   `PENDING_PAYMENT`; order chưa vào pha chế.
2. **Given** order đã `PAID` và quán chưa bắt đầu pha chế,
   **When** Guardian hủy order,
   **Then** order `CANCELLED` và phát sinh yêu cầu hoàn 100%; order chỉ chuyển
   `REFUNDED` khi contract payment/refund xác nhận credit thành công.
3. **Given** Guardian chọn `pickupSlotId` đang published và còn chỗ,
   **When** Guardian tạo order,
   **Then** order reserve đúng slot, snapshot start/end và giữ `PENDING_PAYMENT`;
   nếu slot hết chỗ/không hợp lệ thì `409`/`503` và không tạo order.
4. **Given** Guardian thanh toán bằng direct QR,
   **When** giao dịch hoàn tất,
   **Then** ví **không** được credit; giao dịch được ghi là thanh toán dịch vụ.
5. **Given** số dư ví không đủ,
   **When** Guardian chọn thanh toán bằng ví,
   **Then** thanh toán thất bại, ví không bị debit và order không vào pha chế.
6. **Given** Guardian chọn trả tiền mặt tại quầy,
   **When** Guardian tạo order,
   **Then** order ở `PENDING_PAYMENT`; **When** Staff ghi nhận cash,
   **Then** order chuyển `PAID` và mới được accept/prepare.

---

### User Story 2 - Staff vận hành order tại branch (Priority: P2)

Staff được assignment tại branch nhận các order đã thanh toán, pha chế, phục vụ
và ghi nhận hoàn tất. Staff cũng tạo được order walk-in tại quầy với QR hoặc
tiền mặt, không gắn account/wallet và không tạo top-up.

**Why this priority**: Nếu không có bước vận hành, order đã trả không thể hoàn
tất và số liệu phục vụ/đối soát không đầy đủ.

**Independent Test**: Dùng một order `PAID` và một Staff có assignment đúng
branch: accept → prepare → serve → complete; sau đó tạo một order walk-in bằng
QR/cash và kiểm tra transaction, không có wallet credit.

**Acceptance Scenarios**:

1. **Given** order đã `PAID` và Staff có assignment đúng branch,
   **When** Staff nhận order,
   **Then** order chuyển `PREPARING`; order chưa thanh toán không được nhận.
2. **Given** order đang `PREPARING`,
   **When** Staff phục vụ và ghi hoàn tất,
   **Then** order lần lượt `SERVED`/`COMPLETED` và có audit cho thay đổi trạng thái.
3. **Given** khách walk-in tại quầy không có account,
   **When** Staff tạo order và ghi QR hoặc tiền mặt,
   **Then** order/transaction được ghi nhận, không link account/wallet, không
   tạo top-up và không phải pre-order.
4. **Given** order đã thanh toán nhưng quán không thể phục vụ,
   **When** Staff/Manager hủy order,
   **Then** order được hủy và phát sinh nghĩa vụ hoàn 100%; nghĩa vụ chỉ hoàn tất
   sau khi credit ví thành công.

---

### User Story 3 - Manager giám sát, xử lý ngoại lệ và đối soát (Priority: P3)

Manager xem được order/cash/refund trong branch mình phụ trách, xử lý trường hợp
quán không phục vụ được hoặc hủy hợp lệ, và đối soát giao dịch order với ví.

**Why this priority**: Cần cho vận hành thực tế và kiểm soát tài chính, nhưng phụ
thuộc dữ liệu order/payment đã có từ P1/P2.

**Independent Test**: Dùng order ở nhiều trạng thái trong một branch: Manager
lookup thấy đúng service/payment/refund state; thao tác ngoài branch bị từ chối;
hủy hợp lệ tạo refund obligation và credit ví đúng.

**Acceptance Scenarios**:

1. **Given** order thuộc branch của Manager,
   **When** Manager lookup order,
   **Then** thấy đúng trạng thái service, payment và refund hiện tại.
2. **Given** Manager thao tác order của branch khác,
   **When** gửi yêu cầu,
   **Then** bị từ chối `403`.
3. **Given** một refund đã credit ví thành công,
   **When** Manager đối soát,
   **Then** ledger/order/refund khớp nhau; không có giao dịch treo không giải thích.

---

### Edge Cases

- Thanh toán fail/timeout: order giữ `PENDING_PAYMENT`, cho retry; hết hạn thì hủy.
- Webhook trùng hoặc sai chữ ký: bỏ qua/`400`; không credit ví và không chuyển `PAID`.
- Số tiền webhook không khớp: giữ pending, không credit/chuyển trạng thái.
- Direct QR bị hiểu nhầm là top-up: không credit ví, chỉ ghi payment dịch vụ.
- Hủy sau khi quán đã bắt đầu pha chế: chưa có quyết định; không tự xử lý trong feature này.
- Pickup slot không hợp lệ/hết chỗ: contract Menu/branch trả lỗi; order trả `409`/`503`
  và không tạo order.
- Credit hoàn tiền thất bại: giữ refund obligation, retry; không đánh dấu hoàn tất.
- Request trùng (create/pay/cancel): replay kết quả cũ hoặc `409` nếu payload khác.
- Walk-in không account: chỉ ghi transaction, không tạo wallet/top-up.
- Cash receipt trùng: idempotent/audit, không tạo top-up.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Hệ thống MUST cho phép Guest xem menu/branch công khai; Guardian đã
  đăng nhập MUST xem được menu và trạng thái món trước khi đặt.
- **FR-002**: Guardian MUST tạo được order với món/số lượng, branch, hình thức
  nhận (table service, counter collection hoặc pre-order pickup slot); Staff MUST
  tạo được order walk-in tại counter; order MUST chốt price snapshot tại thời
  điểm đặt.
- **FR-003**: Order MUST hỗ trợ account của Guardian hoặc không account (walk-in);
  mọi tham chiếu account trong dữ liệu MUST dùng `account_id`.
- **FR-004**: Mutation tạo order, thanh toán, hủy order MUST idempotent; request
  trùng MUST replay kết quả cũ hoặc trả `409` nếu payload khác.
- **FR-005**: Order MUST ghi nhận/xác nhận thanh toán qua contract payment/refund
  bên ngoài cho ví, direct QR hoặc tiền mặt tại quầy; order MUST NOT tự debit/
  credit ví, tự xử lý provider hoặc tạo top-up. Direct QR MUST NOT credit ví;
  cash tại quầy MUST NOT tạo top-up. Thanh toán tiền mặt giữ order
  `PENDING_PAYMENT` cho đến khi Staff ghi nhận; sau xác nhận mới chuyển `PAID`.
- **FR-006**: Order MUST chỉ vào pha chế sau khi thanh toán được xác minh; order
  chưa thanh toán MUST NOT được Staff nhận.
- **FR-007**: Order MUST có vòng đời tối thiểu `PENDING_PAYMENT` → `PAID` →
  `PREPARING` → `SERVED` → `COMPLETED`; nhánh hủy/hoàn dùng trạng thái hủy và
  refund tương ứng.
- **FR-008**: Hủy trước khi bắt đầu pha chế, hoặc quán không thể phục vụ sau khi
  đã thanh toán, MUST yêu cầu hoàn 100% qua contract payment/refund; order chỉ
  `REFUNDED` khi contract xác nhận credit thành công. Refund obligation/credit
  thuộc feature payment/refund; order giữ trạng thái/yêu cầu cho đến khi có xác nhận.
- **FR-009**: Pre-order MUST chọn `pickupSlotId` published và reserve capacity
  ngay khi order vào `PENDING_PAYMENT` (TTL 15 phút); snapshot
  `pickupSlotStart/End`; hết chỗ trả `409`. Hủy/thanh toán fail/hết hạn MUST
  release reservation. Slot/capacity do Menu sở hữu; order không tự quản capacity.
- **FR-016**: Reservation pickup slot MUST idempotent theo `orderID`; release
  MUST an toàn khi retry; order MUST lưu `pickupSlotId` và
  `pickupReservationId` để đối soát.
- **FR-010**: Staff MUST chỉ vận hành order trong branch/assignment hợp lệ;
  Manager MUST chỉ xem/xử lý order trong branch được grant; Guardian MUST chỉ
  xem/hủy order của mình; cross-branch/không có quyền MUST bị từ chối `403`.
- **FR-011**: Order lookup MUST hiển thị trạng thái service, payment và refund;
  Manager MUST đối soát được order với giao dịch/ref tham chiếu.
- **FR-012**: Các thay đổi trạng thái quan trọng, cash receipt, refund và hủy
  order MUST có audit trail.
- **FR-013**: Message trả ra client MUST localize theo `vi` mặc định và `en`;
  identifier/log nội bộ giữ tiếng Anh.
- **FR-014**: Hệ thống MUST không tạo entity/route/RPC/event/fixture minh hoạ
  ngoài phạm vi order đã được duyệt.
- **FR-015**: Walk-in order MUST không có account, không link wallet, không
  pre-order và không tạo top-up; Staff MUST ghi nhận order/transaction tại counter
  theo assignment.

### Key Entities *(include if data involved)*

- **Account**: người đặt/nhận hoàn; có thể không có với walk-in; tham chiếu dữ
  liệu dùng `account_id`.
- **Menu item / Price snapshot**: món thuộc feature Menu; giá được chốt tại thời điểm
  đặt (price snapshot) thuộc order và không đổi khi menu thay đổi sau đó.
- **Order / Order line**: đơn, hình thức nhận, branch, account (optional), tổng
  tiền, trạng thái và các dòng món.
- **Pickup slot / Reservation**: slot thuộc Menu; order lưu `pickupSlotId`,
  `pickupReservationId` và snapshot `pickupSlotStart/End`.
- **Payment**: giao dịch ví/direct QR/cash do feature payment/refund sở hữu; order
  giữ tham chiếu/trạng thái thanh toán cần cho vòng đời order.
- **Cash receipt**: ghi nhận tiền mặt tại quầy thuộc feature payment/refund;
  không tạo top-up; có Staff/audit.
- **Refund obligation**: nghĩa vụ hoàn tiền do feature payment/refund sở hữu và
  xử lý; order chỉ yêu cầu/kích hoạt khi hủy hợp lệ.
- **Payment/refund ledger entry**: bút toán immutable thuộc feature payment/refund.
- **Staff assignment**: assignment/branch dùng để kiểm tra quyền vận hành.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Guardian hoàn tất một order (từ lúc mở menu đến khi thanh toán
  thành công) trong ≤ 3 phút với luồng happy path.
- **SC-002**: 100% order đã `PAID` chỉ vào pha chế sau khi thanh toán được xác
  minh; 0 order chưa thanh toán được nhận.
- **SC-003**: 100% order hủy hợp lệ trước khi bắt đầu pha chế (hoặc quán không
  phục vụ được) được hoàn 100%; nghĩa vụ hoàn tiền không mất khi credit fail.
- **SC-004**: 100% order walk-in được ghi nhận mà không credit ví và không tạo
  top-up.
- **SC-005**: Với retry/webhook trùng, 0 trường hợp charge/credit trùng.
- **SC-006**: 100% order lookup hiển thị đúng trạng thái service/payment/refund;
  Manager đối soát được giao dịch branch.
- **SC-007**: 100% yêu cầu xem/thao tác order trái quyền (khác account, khác
  branch, thiếu assignment) bị từ chối.

## Assumptions

- Nguồn nghiệp vụ đã duyệt: `UR-002`, `WF-002`, `BR-010..BR-019`, `DEC-015`,
  `DEC-016`, `DEC-018`, `DEC-013` và ERD/DDD hiện hành.
- **Menu là feature riêng** (Spec Kit spec tiếp theo); order chỉ đọc menu đã
  published và không tự quản lý/publish menu.
- Pickup slot/capacity do contract Menu/branch quyết định; order chọn
  `pickupSlotId`, reserve/release qua contract, snapshot `pickupSlotStart/End` và
  không tự quản capacity.
- **Payment/refund là feature riêng** (WF-005/WF-006); order không tự implement
  debit/credit/refund obligation/ledger/payment provider mà phụ thuộc contract của
  feature payment/refund.
- Trong lúc chờ hai feature trên, order feature chỉ có thể hoàn tất ở mức
  lifecycle/contract và test bằng contract stub; end-to-end bị block.
- Tiền là số nguyên VND; thời gian theo `Asia/Ho_Chi_Minh`; price snapshot được
  chốt tại thời điểm đặt.
- payOS dùng cho collection thuộc feature payment/refund; payout/withdrawal không thuộc
  feature này.
- Role/permission theo DEC-013; `GUARDIAN` không branch, `STAFF`/`MANAGER` bắt
  buộc `branchId`, `ADMIN` platform-wide.
- Walk-in không có account/wallet; nếu xác định được payer thì link payer/order.
- Mọi tham chiếu account trong DB dùng `account_id` (Go `AccountID`, JSON
  `accountId`).
- Order mutation quan trọng dùng `Idempotency-Key` theo API convention.

## Out of Scope

- **Payment/refund implementation** (WF-005/WF-006): top-up, direct QR provider,
  cash receipt, wallet debit/credit, refund obligation, ledger, withdrawal/payout.
  Order chỉ phụ thuộc contract của feature payment/refund.
- **Menu management**: CRUD menu, branch override, publish/duyệt menu — để lại
  cho Spec Kit spec tiếp theo. Order chỉ đọc menu published.
- **Voucher/promotion**: chưa có trong requirement/workflow/DEC đã duyệt; quy tắc
  “hủy order đã thanh toán → tạo voucher bằng giá trị order” cần quyết định mới
  trước khi implement.
- Hoàn một phần sau khi quán đã bắt đầu pha chế: policy chưa chốt.
- Delivery ngoài quán, kits/e-commerce.
- Activity/competition booking, 3D guide, RAG.
- Dữ liệu mẫu/fixture hoặc endpoint/RPC/event ngoài order.
