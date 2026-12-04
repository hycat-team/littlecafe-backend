# Module identity

Module này tuân theo Clean Architecture với bốn lớp `domain`, `application`, `infrastructure` và `presentation`.

Đã có entity, repository interface, GORM persistence và các adapter cache/security (auth state, OTP, registration, password reset, token) cùng DI provider. Use case, handler, endpoint, RPC và event nghiệp vụ vẫn chưa có; chỉ bổ sung chúng sau khi workflow, quyền sở hữu dữ liệu và contract tương ứng được duyệt. Module này chỉ đọc/ghi persistence của chính nó; không truy cập persistence của module khác. Service sở hữu được ghi trong `docs/system-design/architecture.md`.

