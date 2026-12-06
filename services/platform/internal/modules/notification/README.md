# Module notification

Module này tuân theo Clean Architecture với bốn lớp `domain`, `application`, `infrastructure` và `presentation`.

## Phạm vi hiện tại

- Migration `20261204121000_notification_identity.sql` tạo schema `notification` cùng hai bảng `notification.notifications` và `notification.delivery_attempts` (Goose Up/Down).
- `domain/entities` và `domain/constants` định nghĩa `Notification`, `DeliveryAttempt` và enum channel/locale/status khớp check constraint.
- `domain/repositories` và `infrastructure/persistence` cung cấp repository GORM transaction-aware qua `GetDB(ctx)`: tạo notification, tra cứu theo `message_id` để dedupe, cập nhật status/attempts/sent_at/last_error, tạo delivery attempt và list theo status/created_at.
- Chưa có consumer event, template, use case gửi email hoặc gRPC contact client; các phần đó chỉ được bổ sung khi workflow, quyền sở hữu dữ liệu và contract tương ứng được duyệt.
- Module này chỉ đọc/ghi persistence của chính nó; không truy cập persistence của module khác. Service sở hữu được ghi trong `docs/system-design/architecture.md`.

Không lưu email, OTP, reset token hay invite token trong database Platform; `message_id` là khóa dedupe theo event envelope và delivery attempt chỉ giữ provider/status/error code.

## Localization

- Nội dung gửi ra client (email/SMS/nội dung notification) dùng message key và bundle riêng của service dưới `locales/vi.json`, `locales/en.json`, đăng ký lúc boot qua `i18n.Default().Register(...)`.
- Consumer đọc `EventEnvelope.locale` rồi gọi `i18n.WithLocale(ctx, locale)` trước khi render; thiếu locale thì dùng `vi`.
- Key mới phải có đủ bản `vi`/`en`; test kiểm tra parity trước khi merge.
