# Feature Specification: Identity — Account, AuthN, RBAC, Branch và Guardian-Child

**Feature Branch**: `duck-002-identity`

**Created**: 2026-12-04

**Status**: Draft

**Input**: Identity module: đăng ký/đăng nhập Guardian bằng email/password và Google, xác thực OTP qua email, quên/đặt lại mật khẩu, quản lý phiên, RBAC 4 role theo branch, quản lý branch, Child/GuardianLink, invite Staff/Manager và Guardian thứ hai, audit, cùng các primitive authorization cho module khác dùng.

## Clarifications

### Session 2026-12-04

- Q: Ngoài luồng invite qua email, Admin/Manager có được grant/revoke role trực tiếp cho account đã tồn tại không? → A: Có. Grant trực tiếp cho account đã tồn tại và invite cho account chưa tồn tại; hai luồng cùng tồn tại.
- Q: Khi email đã có account password nhưng chưa liên kết Google, feature này có làm luồng liên kết Google không? → A: Có. Người dùng đăng nhập password rồi liên kết Google; không tự động gộp account.
- Q: Khi Google đăng nhập với email đang có pending registration trong OTP, hệ thống nên xử lý thế nào? → A: Hủy pending registration và tạo account Google; không dùng password/displayName từ pending chưa xác thực.
- Q: Event gửi email OTP/invite có được chứa OTP hoặc reset token ngắn hạn không? → A: Có. Event/outbox được chứa OTP/token ngắn hạn để Platform gửi email; không chứa email/phone và không ghi credential vào log/audit.
- Q: Identity có cần cung cấp read contract cho module/service khác lấy child snapshot và email contact không? → A: Có, tối thiểu. Account summary, branch, GuardianLink, child snapshot (nickname/DOB/gender) và email contact; chỉ dữ liệu cần thiết, không expose password/role history.
- Q: Khi Admin enable lại một branch đã disable, các Staff/Manager grant cũ nên xử lý thế nào? → A: Grant cũ vẫn còn và tự động có hiệu lực lại khi branch active.
- Q: Khi accept invite tạo account mới cho Staff/Manager, cần thu những field nào? → A: Bắt buộc displayName, password và phone.
- Q: ChildProfile nên dùng enum gender nào và Identity có giới hạn tuổi khi tạo Child không? → A: Gender `MALE|FEMALE|OTHER|UNSPECIFIED`; DOB không ở tương lai; Identity không giới hạn tuổi, eligibility thuộc Experience.
- Q: Khi resend invite Staff/Manager, thời hạn của invite nên xử lý thế nào? → A: Gia hạn 72 giờ kể từ lần resend; giữ nguyên token/invite, audit và rate limit.
- Q: Luồng invite qua email có được dùng để mời GUARDIAN hoặc ADMIN không? → A: Không. Invite chỉ cho STAFF/MANAGER; GUARDIAN tự đăng ký, ADMIN seed/direct grant.
- Q: Khi reset password với logoutAllDevices=false, các phiên hiện có nên bị xử lý thế nào? → A: Giữ tất cả đến khi hết hạn; chỉ thu hồi toàn bộ khi logoutAllDevices=true.
- Q: Chức năng đổi mật khẩu khi đã đăng nhập có cần tùy chọn logoutAllDevices giống reset password không? → A: Có, cùng semantics; mặc định false.
- Q: Account đang DISABLED có được nhận OTP và reset password không? → A: Không. Chỉ account ACTIVE nhận OTP; request vẫn trả 202 để chống enumeration.
- Q: Account tạo bằng Google (chưa có password) có được dùng forgot-password để đặt password không? → A: Có. OTP chứng minh quyền sở hữu email; đặt password để dùng cả Google và password login.
- Q: Đổi mật khẩu khi đã đăng nhập có bắt buộc nhập mật khẩu hiện tại không? → A: Có nếu account đã có password; account Google-only được đặt password lần đầu mà không cần mật khẩu cũ.
- Q: Admin có được xem dữ liệu ChildProfile không, hay chỉ được thu hồi GuardianLink theo ID? → A: Admin KHÔNG được đọc ChildProfile; chỉ được thu hồi GuardianLink theo linkId. Đây là cách giữ Constitution V (Guardian-Child check).
- Q: Grant role trực tiếp nên nhận account mục tiêu bằng email hay accountId? → A: Email. Hệ thống resolve account đã tồn tại; không log email.
- Q: Feature này có làm chức năng bỏ liên kết Google khỏi account không? → A: Có, nhưng chỉ khi account đã có password local; unlink phải xác thực lại OTP qua email. Google-only MUST bị từ chối.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Guardian đăng ký, xác thực OTP và đăng nhập (Priority: P1)

Guest đăng ký tài khoản Guardian bằng email/password. Hệ thống gửi OTP qua email; tài khoản chỉ được tạo sau khi OTP được xác thực. Guest cũng có thể đăng nhập/đăng ký bằng Google đã xác thực email. Sau khi xác thực, Guardian đăng nhập và nhận phiên làm việc.

**Why this priority**: Mọi journey của Guardian (child, order, booking, wallet) đều cần account và phiên đăng nhập. Đây là nền tảng của toàn bộ Identity.

**Independent Test**: Có thể test độc lập bằng một email mới: gửi đăng ký, nhận OTP qua môi trường test, xác thực, kiểm tra account `ACTIVE` + role `GUARDIAN`, auto-login và gọi được profile của mình.

**Acceptance Scenarios**:

1. **Given** Guest nhập email, password, displayName và phone hợp lệ, **When** gửi đăng ký, **Then** hệ thống trả `202` kèm registrationId, email đã che một phần, thời hạn OTP và thời gian được gửi lại; chưa tạo account và chưa cấp phiên.
2. **Given** đang có registration chờ xác thực, **When** nhập đúng OTP trong 15 phút, **Then** account được tạo `ACTIVE`, có role `GUARDIAN`, được ghi audit và tự động đăng nhập.
3. **Given** OTP đã hết hạn hoặc bị dùng, **When** xác thực, **Then** yêu cầu bị từ chối và không tạo account.
4. **Given** đã nhập sai OTP 5 lần, **When** thử tiếp, **Then** OTP bị hủy; người dùng phải gửi lại OTP mới sau thời gian chờ.
5. **Given** đã gửi OTP, **When** yêu cầu gửi lại trước 60 giây, **Then** yêu cầu bị từ chối với `429`; sau 60 giây được gửi OTP mới.
6. **Given** email đang có registration chờ, **When** đăng ký lại cùng email, **Then** dữ liệu chờ được ghi đè, OTP mới được gửi và registrationId cũ vẫn dùng được.
7. **Given** email đã có account, **When** đăng ký lại, **Then** trả `409` và không tạo account mới.
8. **Given** Google trả về email đã xác thực và chưa có account, **When** đăng nhập Google, **Then** account `ACTIVE` + `GUARDIAN` được tạo, bỏ qua OTP và tự động đăng nhập.
9. **Given** email đã có account password nhưng chưa liên kết Google, **When** đăng nhập Google, **Then** trả `409` và hướng dẫn đăng nhập password để liên kết.
10. **Given** đã đăng nhập bằng password, **When** liên kết Google cùng email, **Then** liên kết được tạo, audit ghi nhận; một Google identity không được thuộc hai account.
11. **Given** account có password local và đã liên kết Google, **When** yêu cầu bỏ liên kết và xác thực OTP email, **Then** liên kết Google bị xóa, audit ghi nhận; password vẫn đăng nhập được.
12. **Given** account Google-only chưa có password local, **When** yêu cầu bỏ liên kết Google, **Then** bị từ chối.
13. **Given** account đang `DISABLED`, **When** đăng nhập, **Then** bị từ chối với `403`.
14. **Given** email chưa được xác thực (chưa có account), **When** đăng nhập, **Then** bị từ chối với `401`.
15. **Given** Guardian đang đăng nhập, **When** cập nhật displayName/phone, **Then** thay đổi có hiệu lực; email không thay đổi được trong feature này.

---

### User Story 2 - Quản lý phiên đăng nhập (Priority: P2)

Guardian/Staff/Manager/Admin quản lý phiên: làm mới phiên, đăng xuất thiết bị hiện tại, đăng xuất toàn bộ thiết bị. Khi quyền hoặc trạng thái account thay đổi, phiên cũ phải mất hiệu lực.

**Why this priority**: Bảo vệ account và đảm bảo thay đổi quyền có hiệu lực ngay; là điều kiện cho UAT-007.

**Independent Test**: Đăng nhập hai phiên, làm mới một phiên, dùng lại phiên cũ, đăng xuất một/all và kiểm tra hành vi truy cập.

**Acceptance Scenarios**:

1. **Given** phiên làm mới còn hiệu lực, **When** làm mới, **Then** hệ thống cấp phiên truy cập mới và phiên làm mới mới; phiên làm mới cũ không dùng lại được.
2. **Given** phiên làm mới cũ đã được xoay vòng, **When** dùng lại, **Then** toàn bộ family phiên bị thu hồi và yêu cầu bị từ chối.
3. **Given** đang đăng nhập nhiều thiết bị, **When** đăng xuất thiết bị hiện tại, **Then** chỉ family hiện tại bị thu hồi.
4. **Given** đang đăng nhập nhiều thiết bị, **When** đăng xuất toàn bộ, **Then** tất cả phiên bị thu hồi và phiên truy cập hiện tại mất hiệu lực.
5. **Given** role grant bị thu hồi, **When** dùng phiên cũ, **Then** phiên cũ bị từ chối; phiên làm mới (nếu còn) nhận quyền hiện tại.
6. **Given** account bị disable, **When** dùng bất kỳ phiên nào, **Then** bị từ chối với `403`.
7. **Given** đã đăng nhập, **When** đổi mật khẩu với `logoutAllDevices=false`, **Then** password đổi và các phiên hiện có vẫn giữ nguyên; với `true`, toàn bộ phiên bị thu hồi. Account đã có password phải nhập đúng mật khẩu hiện tại; Google-only được đặt lần đầu.

---

### User Story 3 - Quên và đặt lại mật khẩu (Priority: P3)

Người dùng quên mật khẩu có thể yêu cầu OTP qua email, xác thực OTP, nhận mã đặt lại dùng một lần và đặt mật khẩu mới. Người dùng chọn có đăng xuất toàn bộ thiết bị hay không.

**Why this priority**: Cần cho khả năng tự phục hồi account; tránh phụ thuộc Admin.

**Independent Test**: Với account `ACTIVE`, yêu cầu OTP, xác thực, đặt mật khẩu mới, kiểm tra mật khẩu cũ không còn dùng được và hành vi session theo `logoutAllDevices`.

**Acceptance Scenarios**:

1. **Given** email tồn tại hoặc không tồn tại, **When** yêu cầu quên mật khẩu, **Then** hệ thống trả cùng một kết quả `202` để không lộ email có tồn tại hay không.
2. **Given** account `ACTIVE` và OTP còn hiệu lực, **When** xác thực OTP đúng, **Then** hệ thống trả mã đặt lại dùng một lần, hiệu lực 15 phút.
3. **Given** mã đặt lại hợp lệ, **When** đặt mật khẩu mới với `logoutAllDevices=false`, **Then** mật khẩu đổi nhưng các phiên hiện có vẫn giữ nguyên đến khi hết hạn.
4. **Given** mã đặt lại hợp lệ, **When** đặt mật khẩu mới với `logoutAllDevices=true`, **Then** mật khẩu đổi và toàn bộ phiên bị thu hồi.
5. **Given** account Google-only chưa có password, **When** hoàn tất forgot-password, **Then** account có password và có thể đăng nhập bằng cả Google và password.
6. **Given** mã đặt lại đã dùng hoặc hết hạn, **When** dùng lại, **Then** yêu cầu bị từ chối.
7. **Given** vừa gửi OTP, **When** yêu cầu gửi lại trước 60 giây, **Then** trả `429`.

---

### User Story 4 - Quản lý role và branch (Priority: P4)

Admin quản lý branch và grant role. Manager chỉ grant/revoke Staff tại branch mình đang active. Mọi thay đổi role/branch có lịch sử, audit và làm mới hiệu lực phiên.

**Why this priority**: Là nền tảng phân quyền cho Staff/Manager/Admin và cross-branch; UAT-007 phụ thuộc trực tiếp.

**Independent Test**: Seed một Admin, hai branch A/B, một Manager A; grant/revoke các role, kiểm tra cross-branch, last-admin và audit.

**Acceptance Scenarios**:

1. **Given** Admin đang active, **When** tạo `MANAGER` tại branch A cho account đã tồn tại (theo email), **Then** grant được tạo, audit ghi nhận và phiên cũ của target mất hiệu lực.
2. **Given** Manager active tại branch A, **When** grant `STAFF` tại branch A, **Then** thành công.
3. **Given** Manager active tại branch A, **When** grant `STAFF` tại branch B, **Then** trả `403`.
4. **Given** Manager, **When** grant `MANAGER` hoặc `ADMIN`, **Then** trả `403`.
5. **Given** chỉ còn một Admin active, **When** revoke hoặc disable Admin đó, **Then** yêu cầu bị từ chối.
6. **Given** grant đã revoke, **When** xem lịch sử, **Then** grant cũ vẫn còn trong lịch sử/audit và không xuất hiện trong phiên mới.
7. **Given** account có nhiều role, **When** dùng đồng thời, **Then** quyền là additive nhưng không bypass GuardianLink/ownership.
8. **Given** branch bị disable, **When** grant mới hoặc request branch-scoped, **Then** bị từ chối; grant cũ vẫn giữ lịch sử.
9. **Given** branch đã disable, **When** Admin enable lại, **Then** branch hoạt động lại và grant cũ có hiệu lực trở lại theo trạng thái.
10. **Given** Admin tạo/sửa branch, **When** đổi code, **Then** bị từ chối; code là bất biến.

---

### User Story 5 - Quản lý Child và GuardianLink (Priority: P5)

Guardian tạo ChildProfile tối thiểu và liên kết với mình. Một Child có thể có nhiều Guardian. Guardian có thể mời Guardian thứ hai bằng mã dùng một lần; Guardian/Admin có thể thu hồi liên kết.

**Why this priority**: Child là đối tượng trung tâm của booking/competition/wallet; dữ liệu trẻ em phải được bảo vệ đúng GuardianLink.

**Independent Test**: Seed một Guardian; tạo Child; mời Guardian thứ hai; kiểm tra quyền truy cập, thu hồi link và dữ liệu tối thiểu.

**Acceptance Scenarios**:

1. **Given** Guardian đã đăng nhập và có phone, **When** tạo Child với nickname/DOB/gender, **Then** ChildProfile và GuardianLink `ACTIVE` được tạo, audit ghi nhận.
2. **Given** Guardian chưa có phone, **When** tạo Child, **Then** yêu cầu bị từ chối và hướng dẫn cập nhật profile.
3. **Given** Guardian A có link active, **When** xem/sửa Child, **Then** được phép.
4. **Given** Guardian B không có link, **When** xem Child của A, **Then** trả `403`.
5. **Given** Guardian A tạo mã mời 48 giờ, **When** Guardian B nhập mã còn hiệu lực, **Then** GuardianLink `ACTIVE` thứ hai được tạo, audit ghi nhận.
6. **Given** mã mời đã dùng hoặc hết hạn, **When** nhập lại, **Then** bị từ chối.
7. **Given** Guardian A thu hồi link của mình, **When** Guardian B vẫn còn link, **Then** B vẫn truy cập được; A bị `403`.
8. **Given** không còn GuardianLink active, **When** bất kỳ Guardian nào truy cập Child, **Then** bị từ chối; ChildProfile vẫn được giữ theo policy.
9. **Given** Staff không có assignment, **When** cố truy cập dữ liệu Child qua Identity, **Then** bị từ chối; Staff chỉ xem participant data theo assignment ở module vận hành.
10. **Given** Admin, **When** thu hồi GuardianLink theo linkId, **Then** link bị revoke và audit ghi nhận; Admin MUST NOT có chức năng đọc ChildProfile.

---

### User Story 6 - Mời Staff/Manager qua email (Priority: P6)

Admin mời Manager; Manager mời Staff tại branch mình. Người được mời nhận email, mở liên kết, tạo account nếu chưa có hoặc nhận role nếu đã có account.

**Why this priority**: Cần cấp account cho vận hành mà không dùng mật khẩu tạm hoặc tự grant tùy tiện.

**Independent Test**: Seed Admin/Manager; tạo invite; accept bằng account mới và account đã tồn tại; kiểm tra email mismatch, branch disable, invite hết hạn và quyền của inviter.

**Acceptance Scenarios**:

1. **Given** Admin, **When** mời Manager tại branch A, **Then** invite `PENDING` được tạo, email được gửi và audit ghi nhận.
2. **Given** Manager active tại branch A, **When** mời Staff tại branch A, **Then** thành công.
3. **Given** Manager active tại branch A, **When** mời Staff tại branch B hoặc mời Manager/Admin, **Then** trả `403`.
4. **Given** người được mời chưa có account, **When** accept bằng đúng email với displayName, password và phone hợp lệ, **Then** account `ACTIVE` + role + branch grant được tạo, không cần OTP vì email đã được chứng minh qua invite.
5. **Given** người được mời đã có account, **When** accept khi đăng nhập đúng email, **Then** role grant được tạo; nếu email khác, trả `403`.
6. **Given** inviter mất quyền tại branch hoặc branch bị disable trước khi accept, **When** accept, **Then** bị từ chối.
7. **Given** đã có active grant trùng, **When** accept, **Then** trả `409`.
8. **Given** invite hết hạn hoặc đã dùng, **When** accept, **Then** bị từ chối.
9. **Given** Admin/Manager, **When** revoke hoặc resend invite, **Then** trạng thái/expiry được cập nhật (resend gia hạn 72 giờ), audit ghi nhận, resend bị giới hạn tần suất.

---

### User Story 7 - Quản trị account, audit và authorization nội bộ (Priority: P7)

Admin quản lý account: tìm kiếm, xem, disable/enable, thu hồi phiên. Mọi thay đổi quan trọng được audit. Các module/service khác kiểm tra account/branch/GuardianLink qua Identity thay vì đọc dữ liệu trực tiếp.

**Why this priority**: Vận hành, bảo mật và ranh giới dữ liệu; cần cho các feature Order/Activity/Wallet/AI sau này.

**Independent Test**: Seed Admin; list/filter account; disable/enable; revoke session; kiểm tra audit và các kết quả authorization nội bộ.

**Acceptance Scenarios**:

1. **Given** Admin, **When** tìm account theo email/role/branch/status, **Then** chỉ trả dữ liệu tối thiểu cần thiết.
2. **Given** Admin disable account, **When** account đăng nhập/làm mới phiên, **Then** bị từ chối; toàn bộ phiên bị thu hồi.
3. **Given** Admin enable lại account, **When** account đăng nhập, **Then** thành công nếu mật khẩu hợp lệ.
4. **Given** Admin thu hồi phiên của account, **When** account dùng phiên cũ, **Then** bị từ chối.
5. **Given** role/account/branch/GuardianLink/invite thay đổi, **When** kiểm tra audit, **Then** có actor, action, target, thời gian; không có PII.
6. **Given** module/service khác cần kiểm tra account/branch/GuardianLink hoặc lấy child snapshot/email contact, **When** gọi Identity, **Then** nhận đúng dữ liệu tối thiểu theo quyền hiện tại.
7. **Given** một module/service tự đọc dữ liệu nội bộ của Identity, **Then** bị coi là vi phạm boundary.
8. **Given** người dùng yêu cầu xóa account, **When** gọi chức năng, **Then** nhận thông báo tính năng chưa hỗ trợ trong phạm vi này (deferred).
9. **Given** hệ thống mới chưa có Admin, **When** chạy bootstrap Admin đầu tiên, **Then** tạo được đúng một Admin active ngoài giao diện công khai.

---

### Edge Cases

- Đăng ký đồng thời cùng email: chỉ một registration/account thắng; yêu cầu còn lại nhận `409` hoặc bị ghi đè theo quy tắc pending.
- OTP hết hạn đúng lúc confirm; OTP bị dùng đồng thời trên hai thiết bị.
- OTP đúng nhưng registration đã bị overwrite bởi lần đăng ký mới.
- Gửi lại OTP ngay sau khi vừa confirm thành công.
- Google trả email đã tồn tại với account password; Google trả email chưa verify.
- Google đăng nhập khi đang có pending registration cùng email: pending bị hủy, account Google được tạo; OTP cũ không còn dùng được.
- Unlink Google khi account Google-only hoặc OTP xác thực unlink hết hạn/sai.
- Account bị disable giữa lúc refresh hoặc reset password; account disabled yêu cầu reset nhưng không nhận OTP.
- Child có dateOfBirth ở tương lai hoặc gender ngoài enum.
- Role grant/revoke đồng thời trên cùng account; grant trùng; revoke last Admin.
- Manager mất quyền hoặc branch bị disable giữa lúc tạo và accept invite; account hiện có bị disable trước khi accept.
- Branch code trùng; branch disable khi đang có request.
- GuardianLink trùng; revoke link cuối cùng; ChildProfile còn nhưng không còn Guardian.
- Guardian invite code bị dùng đồng thời; code hết hạn; Guardian B đã có link.
- Account invite hết hạn; accept sai email; accept khi đã có grant; invite bị revoke; resend invite đã accepted/revoked; tạo invite cho branch disabled.
- Phiên làm mới bị dùng lại sau rotation; logout-all khi đang có request khác.
- Email delivery thất bại, chậm hoặc trùng; OTP hết hạn trước khi email đến.
- Client mất registrationId nhưng còn email; client gửi cả hai nhưng registrationId hết hạn.
- PII/credential xuất hiện trong log, audit hoặc event.
- Người dùng cố đổi email hoặc role của mình ngoài quyền.

## Requirements *(mandatory)*

### Functional Requirements

**Account và đăng ký**

- **FR-001**: Hệ thống MUST cho phép Guest đăng ký Guardian bằng email, password, displayName và phone; validate định dạng, độ mạnh password và độ dài field.
- **FR-002**: Hệ thống MUST đảm bảo email unique không phân biệt hoa/thường; email đã có account trả `409` và không tạo account mới.
- **FR-003**: Hệ thống MUST gửi OTP 6 chữ số qua email; OTP có hiệu lực 15 phút, được gửi lại tối đa một lần mỗi 60 giây và bị hủy sau 5 lần nhập sai.
- **FR-004**: Hệ thống MUST lưu tạm thông tin đăng ký và OTP ngoài dữ liệu nghiệp vụ lâu dài; không tạo account trước khi OTP được xác thực.
- **FR-005**: Đăng ký thành công MUST trả `202` kèm registrationId, email đã che một phần, thời hạn OTP và thời gian được gửi lại; không cấp phiên.
- **FR-006**: Xác thực OTP MUST chấp nhận registrationId hoặc email (ưu tiên registrationId), tạo account `ACTIVE`, grant `GUARDIAN`, audit và tự động đăng nhập.
- **FR-007**: Gửi lại OTP MUST chấp nhận registrationId hoặc email (ưu tiên registrationId; nếu registrationId không tìm thấy/hết hạn thì fallback email); nếu đăng ký lại cùng email đang pending, hệ thống MUST ghi đè dữ liệu chờ và gửi OTP mới.
- **FR-008**: Đăng nhập/đăng ký bằng Google MUST được hỗ trợ; email đã được Google xác thực MUST bỏ qua OTP và tạo account `ACTIVE` + `GUARDIAN`. Nếu đang có pending registration cùng email, pending MUST bị hủy trước khi tạo account Google.
- **FR-009**: Nếu email đã có account password nhưng chưa liên kết Google, đăng nhập Google MUST trả `409`; người dùng MUST có thể đăng nhập password rồi liên kết Google. Một Google identity MUST chỉ thuộc một account; link MUST được audit.
- **FR-010**: Đăng nhập email/password MUST trả `401` generic khi sai thông tin, `403` khi account `DISABLED`; hệ thống MUST không lockout theo số lần sai.
- **FR-011**: Hệ thống MUST cho phép người dùng xem/cập nhật displayName và phone; email là bất biến trong feature này.
- **FR-012**: Guardian MUST có phone trước khi tạo Child/GuardianLink; account Google có thể bổ sung phone sau khi đăng nhập nhưng trước khi tạo Child.

**Phiên đăng nhập**

- **FR-013**: Hệ thống MUST cấp phiên truy cập ngắn hạn (15 phút) và phiên làm mới dài hạn (30 ngày); phiên làm mới MUST được xoay vòng mỗi lần sử dụng.
- **FR-014**: Hệ thống MUST phát hiện việc dùng lại phiên làm mới đã xoay vòng và thu hồi toàn bộ family phiên liên quan.
- **FR-015**: Người dùng MUST có thể đăng xuất thiết bị hiện tại hoặc toàn bộ thiết bị.
- **FR-016**: Khi role grant/revoke hoặc account disable, phiên truy cập cũ MUST mất hiệu lực; phiên làm mới còn hiệu lực MUST nhận quyền hiện tại khi làm mới. Password change/reset chỉ thu hồi toàn bộ phiên khi `logoutAllDevices=true`; khi `false`, phiên hiện có được giữ nguyên.
- **FR-017**: Hệ thống MUST không áp dụng idle timeout cho phiên làm mới; không yêu cầu người dùng đăng nhập lại chỉ vì không hoạt động.
- **FR-018**: Kênh web/mobile MUST giữ phiên phía server; credential dài hạn MUST không được trả cho trình duyệt/app client.

**Quên và đặt lại mật khẩu**

- **FR-019**: Yêu cầu quên mật khẩu MUST luôn trả cùng một kết quả `202` cho email tồn tại và không tồn tại. Chỉ account `ACTIVE` mới được tạo OTP; account `DISABLED` hoặc không tồn tại MUST không nhận email.
- **FR-020**: OTP quên mật khẩu MUST tuân thủ cùng quy tắc 6 chữ số, 15 phút, gửi lại 60 giây và tối đa 5 lần nhập sai.
- **FR-021**: Xác thực OTP quên mật khẩu MUST trả mã đặt lại mật khẩu dùng một lần, hiệu lực 15 phút.
- **FR-022**: Đặt lại mật khẩu MUST yêu cầu mã đặt lại hợp lệ và password mới; mã MUST bị vô hiệu sau khi dùng. Account Google-only chưa có password MUST có thể đặt password qua luồng này.
- **FR-023**: Đặt lại mật khẩu MUST có tùy chọn `logoutAllDevices`, mặc định `false`; `true` thu hồi toàn bộ phiên, `false` giữ nguyên các phiên hiện có đến khi hết hạn.
- **FR-024**: Đặt lại mật khẩu với `logoutAllDevices=false` MUST giữ nguyên các phiên hiện có đến khi hết hạn; với `logoutAllDevices=true` MUST thu hồi toàn bộ phiên.

**Role và branch**

- **FR-025**: Hệ thống MUST hỗ trợ bốn role chính thức `GUARDIAN`, `STAFF`, `MANAGER`, `ADMIN`; `GUEST` là chưa đăng nhập, không phải role.
- **FR-026**: Một account MUST có thể giữ nhiều role và nhiều active grant ở nhiều branch; quyền là additive theo chức năng.
- **FR-027**: `STAFF` và `MANAGER` MUST bắt buộc branch; `GUARDIAN` và `ADMIN` MUST không có branch.
- **FR-028**: Admin MUST grant/revoke mọi role; Manager MUST chỉ grant/revoke `STAFF` tại branch mình có active `MANAGER` grant; không role nào được tự nâng quyền. Grant/revoke trực tiếp MUST áp dụng cho account đã tồn tại, nhận email để resolve account; invite là luồng bổ sung cho account chưa tồn tại hoặc khi muốn cấp qua email.
- **FR-029**: Hệ thống MUST ngăn revoke/disable Admin active cuối cùng.
- **FR-030**: Grant/revoke MUST giữ lịch sử, audit, và MUST không xóa grant cũ; chỉ grant active mới xuất hiện trong phiên.
- **FR-031**: Hệ thống MUST ngăn tạo grant active trùng cùng account/role/branch.
- **FR-032**: Admin MUST tạo, cập nhật và disable/enable branch; code branch là bất biến; không có xóa branch.
- **FR-033**: Branch bị disable MUST chặn grant mới và request branch-scoped; grant cũ MUST giữ lịch sử và có hiệu lực lại khi branch được enable.
- **FR-034**: Hệ thống MUST kiểm tra quyền theo thứ tự: xác thực → role → branch → ownership/GuardianLink → assignment/state; bước sau không thay thế bước trước.
- **FR-035**: Request cross-branch MUST trả `403` nếu không có active grant đúng branch.
- **FR-036**: Các module/service khác MUST kiểm tra account status, role/branch và GuardianLink qua Identity; MUST NOT đọc trực tiếp dữ liệu nội bộ của Identity.

**Child và GuardianLink**

- **FR-037**: Guardian MUST tạo ChildProfile với nickname, dateOfBirth và gender; gender MUST là `MALE|FEMALE|OTHER|UNSPECIFIED`; dateOfBirth MUST không ở tương lai. Identity MUST NOT giới hạn tuổi; eligibility thuộc module Experience. Hệ thống MUST tạo GuardianLink `ACTIVE` trong cùng nghiệp vụ.
- **FR-038**: Child MUST không có login riêng; mọi truy cập dữ liệu trẻ em MUST qua GuardianLink active hoặc assignment vận hành hợp lệ.
- **FR-039**: Một Child MUST có thể có nhiều Guardian; mỗi cặp Guardian–Child MUST chỉ có tối đa một link active.
- **FR-040**: Guardian MUST chỉ xem/sửa Child khi có link active; Guardian khác không có link MUST nhận `403`. Admin MUST NOT có chức năng đọc ChildProfile; Admin chỉ được thu hồi GuardianLink theo linkId. Dữ liệu trẻ em MUST NOT xuất hiện trong log/audit.
- **FR-041**: Guardian/Admin MUST có thể thu hồi GuardianLink; thu hồi một link MUST không ảnh hưởng link của Guardian khác.
- **FR-042**: Guardian MUST tạo mã mời Guardian thứ hai dùng một lần, hiệu lực 48 giờ; accept MUST tạo link active, audit và bị giới hạn tần suất.
- **FR-043**: Staff MUST không truy cập trực tiếp dữ liệu Child qua Identity; Staff chỉ xem participant data theo assignment do module vận hành kiểm tra.

**Invite Staff/Manager**

- **FR-044**: Admin/Manager MUST tạo invite Staff/Manager bằng email, role và branch; branch MUST đang `ACTIVE`; invite có hiệu lực 72 giờ, dùng một lần và có trạng thái `PENDING`/`ACCEPTED`/`REVOKED`; hết hạn được suy ra từ thời điểm. Invite MUST NOT thay thế grant trực tiếp cho account đã tồn tại.
- **FR-045**: Manager MUST chỉ mời `STAFF` tại branch mình active; Admin MUST có thể mời `STAFF` hoặc `MANAGER`. Invite MUST NOT dùng cho `GUARDIAN` hoặc `ADMIN`.
- **FR-046**: Accept invite MUST kiểm tra email khớp, mã mời còn hiệu lực, inviter còn quyền, branch còn active, account hiện có (nếu có) đang `ACTIVE` và không có grant trùng.
- **FR-047**: Nếu người được mời chưa có account, accept MUST yêu cầu displayName, password và phone, tạo account `ACTIVE` (email đã được chứng minh qua invite) và role grant; nếu đã có account, accept MUST chỉ tạo role grant.
- **FR-048**: Accept invite MUST không yêu cầu OTP.
- **FR-049**: Admin/Manager MUST có thể revoke hoặc resend invite; chỉ invite `PENDING` chưa hết hạn mới được resend; resend MUST giữ nguyên token/invite, gia hạn `expiresAt` thêm 72 giờ kể từ lần resend, bị giới hạn tần suất và audit.

**Quản trị, audit và tích hợp**

- **FR-050**: Admin MUST tìm kiếm/xem account, disable/enable account và thu hồi toàn bộ phiên của account.
- **FR-051**: Hệ thống MUST audit role grant/revoke, branch create/update/disable, GuardianLink create/revoke, account disable/enable, invite create/accept/revoke/resend, refresh reuse detection, logout-all, Google link/unlink request/confirm và admin revoke sessions.
- **FR-052**: Audit MUST có actor, action, target, thời gian và lý do (nếu có); MUST không chứa email, phone, password, OTP hoặc credential.
- **FR-053**: Hệ thống MUST gửi email OTP/invite qua dịch vụ thông báo; lỗi gửi MUST được ghi nhận, retry và không làm mất thông báo mà không có dấu vết.
- **FR-054**: Event/thông báo MUST không chứa PII. Event gửi email OTP/invite ĐƯỢC chứa OTP/token ngắn hạn để Platform gửi; credential MUST NOT xuất hiện trong log hoặc audit. Nội dung email MUST được render theo locale `vi`/`en`.
- **FR-055**: Hệ thống MUST trả lỗi an toàn, không lộ PII/credential; lỗi nghiệp vụ quan trọng MUST có mã ổn định và thông điệp localized.
- **FR-056**: Hệ thống MUST áp dụng rate limit chung ở biên; OTP có cooldown 60 giây và tối đa 5 lần sai; không có login lockout window.
- **FR-057**: Hệ thống MUST đảm bảo account, branch, GuardianLink và grant history không bị xóa bởi thao tác account thông thường; xóa/pseudonymize account là deferred.
- **FR-058**: Hệ thống MUST có cơ chế tạo Admin đầu tiên ngoài giao diện công khai.
- **FR-059**: Hệ thống MUST cung cấp read contract tối thiểu cho module nội bộ và service khác: account summary, branch, GuardianLink, child snapshot (nickname/DOB/gender) và email contact cho Platform. MUST NOT expose password, role history hoặc dữ liệu ngoài phạm vi cần thiết.
- **FR-060**: Hệ thống MUST giữ thời gian theo `Asia/Ho_Chi_Minh` và định danh ổn định cho entity/audit.
- **FR-061**: Đổi mật khẩu khi đã đăng nhập MUST có tùy chọn `logoutAllDevices`, mặc định `false`; `true` thu hồi toàn bộ phiên, `false` giữ nguyên phiên hiện có. Account đã có password MUST nhập đúng mật khẩu hiện tại; account Google-only được đặt password lần đầu mà không cần mật khẩu cũ.
- **FR-062**: Bỏ liên kết Google MUST chỉ cho phép khi account đã có password local và MUST xác thực lại OTP qua email; Google-only MUST bị từ chối. Unlink MUST được audit và MUST không làm mất đường đăng nhập còn lại.

### Key Entities

- **Account**: Người dùng đã đăng ký; email, displayName, phone, status, roles; không lưu role trực tiếp mà qua grant.
- **External Identity**: Liên kết account với Google identity đã xác thực.
- **Branch**: Đơn vị vận hành; code, name, contact, status; Admin quản lý.
- **Role Grant**: Account × role × branch; có lịch sử grant/revoke, actor, thời gian, lý do.
- **Child Profile**: Trẻ em; nickname, dateOfBirth, gender (`MALE|FEMALE|OTHER|UNSPECIFIED`); không có login.
- **Guardian Link**: Quan hệ Guardian–Child; active hoặc revoked; là điều kiện truy cập dữ liệu trẻ em.
- **Session**: Phiên truy cập ngắn hạn và phiên làm mới dài hạn; hỗ trợ rotate/revoke/reuse detection.
- **Account Invite**: Lời mời Staff/Manager qua email; role, branch, expiry, trạng thái, người mời/người nhận.
- **Guardian Invite**: Mã mời Guardian thứ hai; child, người tạo, expiry, dùng một lần.
- **Audit Event**: Bản ghi hành động quan trọng; actor, action, target, time, metadata không PII.
- **Notification Request**: Yêu cầu gửi email OTP/invite; template, locale, trạng thái giao, retry.

### Out of Scope

- Xóa account, pseudonymize PII và retention job sau account deletion.
- Assignment Staff vào session/competition và dữ liệu participant.
- Order, menu, giá, thanh toán, wallet, refund, withdrawal, payOS.
- Reporting/dashboard.
- 3D guide và RAG.
- Triển khai lớp tích hợp phiên phía server trong web/mobile repository.
- Mobile app.
- MFA, nhà cung cấp đăng nhập khác Google, đổi email, avatar.
- Admin đặt mật khẩu tạm hoặc reset mật khẩu thay người dùng.
- Bảng permission chi tiết ngoài bốn role.
- Nội dung nghiệp vụ của branch: menu, lịch, giá, khuyến mãi.
- Xóa branch hoặc thay đổi code branch sau khi tạo.

### Traceability

- Workflow: `WF-001` (`littlecafe-docs/workflows/account-and-guardian-child.md`).
- Business rules: `BR-001..BR-009`, `BR-060`, `BR-065`, `BR-066`.
- Requirements: `SR-001`, `SR-009`, `SR-013`; `UR-001`, `UR-007`, `UR-009`, `UR-012`.
- Decisions: `DEC-013`, `DEC-014`, `DEC-021`, `DEC-025`.
- UAT: `UAT-001`, `UAT-007`, `UAT-010`.
- NFR: `NFR-001`, `NFR-005`, `NFR-006`, `NFR-010`.
- Register baseline: `REG §3.2c` supporting module và `REG §3.2g` Task Package 1.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Guardian hoàn tất đăng ký → xác thực OTP → vào profile trong dưới 3 phút (không tính thời gian email bên ngoài bị chậm).
- **SC-002**: 100% chức năng được bảo vệ từ chối request thiếu phiên, phiên hết hạn hoặc phiên đã bị thu hồi.
- **SC-003**: 100% request cross-branch không có active grant đúng branch trả `403`.
- **SC-004**: 100% grant/revoke role, branch, GuardianLink, account disable/enable và invite được audit; lịch sử grant cũ vẫn tra cứu được.
- **SC-005**: OTP hết hiệu lực sau 15 phút; 0 OTP được chấp nhận sau khi hết hạn, sau khi dùng hoặc sau 5 lần sai; resend trước 60 giây bị từ chối.
- **SC-006**: 100% password reset dùng mã một lần; `logoutAllDevices=true` thu hồi 100% phiên, `false` giữ nguyên phiên hiện có đến khi hết hạn.
- **SC-007**: 100% invite kiểm tra email, quyền inviter, branch active và grant trùng; invite hết hạn/dùng lại bị từ chối.
- **SC-008**: 95% request của Identity có phản hồi ≤ 300 ms; hệ thống chịu được 100 concurrent users theo NFR-001.
- **SC-009**: 100% thông điệp client-facing có bản `vi` và `en`; response trả đúng ngôn ngữ của request.
- **SC-010**: 0 PII xuất hiện trong log, audit hoặc event; credential chỉ được phép trong event gửi email với TTL ngắn, không xuất hiện trong log/audit; 100% email giao dịch có ghi nhận lần gửi và retry khi lỗi.
- **SC-011**: 0 module/service khác đọc trực tiếp dữ liệu nội bộ của Identity; 100% kiểm tra quyền đi qua cơ chế tra cứu đã duyệt.
- **SC-012**: Audit giữ 2 năm; financial records 5 năm; backup 30 ngày theo DEC-025 (các job retention thuộc phạm vi vận hành).

## Assumptions

- Feature này bao gồm Commerce/Identity và Platform/Notification; email OTP/invite do Platform gửi qua dịch vụ email giao dịch.
- Event gửi email có thể mang OTP/token ngắn hạn; event không mang email/phone. Platform lấy địa chỉ nhận qua khả năng tra cứu nội bộ của Identity.
- Register chỉ tạo account khi OTP được confirm; không có trạng thái `PENDING_VERIFICATION` trong dữ liệu nghiệp vụ lâu dài.
- OTP dùng 6 chữ số, hiệu lực 15 phút, resend 60 giây, tối đa 5 lần nhập sai. Mỗi OTP mới reset bộ đếm attempts; OTP cũ bị vô hiệu.
- Phiên truy cập 15 phút; phiên làm mới 30 ngày; không idle timeout; không login lockout window.
- Email/password registration yêu cầu email, password, displayName, phone. Google lấy email/name từ Google và có thể bổ sung phone sau, nhưng phải có phone trước khi tạo Child. Accept invite tạo account mới yêu cầu displayName, password và phone.
- Google đã xác thực email thì bỏ qua OTP; email đã có account password thì trả `409` và yêu cầu liên kết sau khi đăng nhập.
- Nếu có pending registration cùng email khi Google đăng nhập, pending registration bị bỏ và account Google được tạo; người dùng có thể đặt mật khẩu sau.
- Đăng ký lại cùng email đang pending sẽ ghi đè dữ liệu chờ, giữ registrationId cũ và gửi OTP mới.
- Password reset dùng mã đặt lại một lần 15 phút; `logoutAllDevices` mặc định `false`. Khi `false`, các phiên hiện có không bị thu hồi; khi `true`, thu hồi toàn bộ. Đổi mật khẩu khi đã đăng nhập dùng cùng semantics. Chỉ account ACTIVE nhận OTP reset; account Google-only có thể đặt password qua reset.
- Đổi mật khẩu yêu cầu mật khẩu hiện tại nếu account đã có password; Google-only được đặt lần đầu.
- Admin không đọc ChildProfile; chỉ được thu hồi GuardianLink theo linkId. Điều này giữ Constitution V (Guardian-Child check).
- Grant trực tiếp nhận email của account đã tồn tại; email không được ghi vào log.
- Unlink Google yêu cầu account có password local và OTP xác thực qua email; Google-only không được unlink.
- Guardian invite dùng mã một lần 48 giờ, không tạo entity lâu dài; account invite Staff/Manager có hiệu lực 72 giờ và được lưu bền để list/revoke/resend. Invite chỉ áp dụng cho STAFF/MANAGER; GUARDIAN tự đăng ký, ADMIN seed/direct grant.
- ChildProfile dùng gender enum bốn giá trị; Identity không giới hạn tuổi, chỉ chặn ngày sinh tương lai.
- Branch code bất biến; branch không bị xóa; disable/enable thay đổi trạng thái.
- Account deletion/pseudonymization chưa làm trong feature này; sẽ mở feature sau khi Wallet/Order có kiểm tra nghĩa vụ tài chính.
- Web/mobile dùng mô hình phiên phía server; credential dài hạn không được trả cho browser/app client.
- Các quyết định nguồn: `DEC-013`, `DEC-014`, `DEC-021`, `DEC-025`, `SR-001`, `SR-009`; các thay đổi chi tiết OTP/phone/invite được ghi trong feature này.
- Mã lỗi nghiệp vụ Identity được khai báo trong OpenAPI `x-error-codes` trước khi dùng; không cập nhật registry thủ công trong docs repo.
- Thời gian nghiệp vụ dùng `Asia/Ho_Chi_Minh`; định danh dùng định danh ổn định.
- Các module Order/Wallet/Activity/AI sẽ dùng khả năng tra cứu tối thiểu của Identity (account summary, branch, GuardianLink, child snapshot, email contact); chưa triển khai consumer ngoài phạm vi Identity.
