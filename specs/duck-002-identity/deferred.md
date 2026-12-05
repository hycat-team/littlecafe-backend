# Deferred - Identity

Công việc phát hiện khi làm Identity nhưng **không thuộc feature này**. Không mục nào ở đây chặn việc đóng `duck-002-identity`.

## Entries

### D-01 - Account deletion và pseudonymization

- **Vấn đề**: người dùng chưa có chức năng xóa account/pseudonymize PII; dữ liệu trẻ em và audit vẫn giữ nguyên.
- **Vì sao ngoài phạm vi**: cần kiểm tra nghĩa vụ tài chính với Order/Wallet và policy retention trước khi xóa; spec ghi rõ out of scope.
- **Điều kiện gỡ**: Wallet/Order có kiểm tra nghĩa vụ và một feature riêng cho deletion/pseudonymization.
- **Ảnh hưởng task đã tick**: không.

### D-02 - Assignment, order, wallet, reporting, 3D/RAG

- **Vấn đề**: Identity chỉ cung cấp read contract; chưa có consumer Order/Wallet/ Experience/AI và chưa có assignment vận hành.
- **Vì sao ngoài phạm vi**: thuộc feature Order/Wallet/Experience/AI.
- **Điều kiện gỡ**: các feature tương ứng dùng `IdentityReadService` hoặc module contract.
- **Ảnh hưởng task đã tick**: không.

### D-03 - BFF web/mobile và mobile app

- **Vấn đề**: BFF giữ token server-side và Google OAuth state chưa triển khai trong repo backend.
- **Vì sao ngoài phạm vi**: nằm ở `littlecafe-web` / `littlecafe-mobile`.
- **Điều kiện gỡ**: feature BFF/mobile dùng cookie HttpOnly và exchange code đã có.
- **Ảnh hưởng task đã tick**: không; backend đã trả token body + cookie.

### D-04 - MFA, nhà cung cấp đăng nhập khác, đổi email/avatar

- **Vấn đề**: chỉ hỗ trợ Google; chưa có MFA, provider khác, đổi email, avatar.
- **Vì sao ngoài phạm vi**: spec out of scope.
- **Điều kiện gỡ**: feature identity mở rộng với contract mới.
- **Ảnh hưởng task đã tick**: không.

### D-05 - Admin đặt mật khẩu tạm / reset hộ người dùng

- **Vấn đề**: Admin không có chức năng reset password thay người dùng.
- **Vì sao ngoài phạm vi**: spec out of scope; reset self-service đã có.
- **Điều kiện gỡ**: quyết định bảo mật/vận hành mới.
- **Ảnh hưởng task đã tick**: không.

### D-06 - Xóa branch, đổi code branch, permission table chi tiết

- **Vấn đề**: branch code bất biến, không xóa branch; quyền chỉ theo 4 role.
- **Vì sao ngoài phạm vi**: spec out of scope.
- **Điều kiện gỡ**: feature quản trị branch/permission riêng.
- **Ảnh hưởng task đã tick**: không.

### D-07 - Staging E2E và load test SC-008

- **Vấn đề**: chưa có quyền truy cập staging/credentials để chạy quickstart và load test p95 ≤ 300 ms / 100 concurrent.
- **Vì sao ngoài phạm vi**: phụ thuộc môi trường staging và dữ liệu thật.
- **Điều kiện gỡ**: cấp quyền staging, chạy T122/T123 theo quickstart.
- **Ảnh hưởng task đã tick**: T122/T123 ghi BLOCKED, không ảnh hưởng code.

### D-08 - Audit retention job (2y/5y/30d)

- **Vấn đề**: chính sách retention đã ghi nhận nhưng chưa có job tự động.
- **Vì sao ngoài phạm vi**: thuộc vận hành/ops, không phải Identity runtime.
- **Điều kiện gỡ**: ops thêm job theo DEC-025.
- **Ảnh hưởng task đã tick**: T125 ghi nhận policy + owner.
