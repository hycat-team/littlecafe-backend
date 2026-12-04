# Event Contract: Identity Notification Events

**Feature**: `duck-002-identity`
**Producer**: Commerce/Identity
**Consumer**: Platform/Notification
**Canonical file**: `contracts/asyncapi/asyncapi.yaml`
**Status**: Draft; canonical AsyncAPI updated during implementation.

## 1. Envelope

Theo `EventEnvelope` hiện có:

```json
{
  "messageId": "uuid",
  "eventType": "identity.registration_otp.requested",
  "eventVersion": 1,
  "occurredAt": "2026-12-04T10:00:00+07:00",
  "producer": "commerce",
  "traceId": "trace-id",
  "locale": "vi",
  "payload": {}
}
```

- `messageId` dùng inbox dedup.
- `locale` dùng render email; thiếu → `vi`.
- Event được ghi outbox trong cùng transaction nghiệp vụ.
- Không chứa email/phone.

## 2. Events

### 2.1. `identity.registration_otp.requested`

Routing key: `identity.registration_otp.requested`
Queue: `platform.notification.identity`

```json
{
  "registrationId": "uuid",
  "otp": "123456",
  "expiresAt": "2026-12-04T10:15:00+07:00"
}
```

- Phát khi register hoặc resend registration OTP.
- Platform lấy email qua gRPC `GetRegistrationContact(registrationId)`.
- Nếu registration đã hết hạn/xóa: permanent failure → DLQ (không retry vô hạn).

### 2.2. `identity.password_reset_otp.requested`

Routing key: `identity.password_reset_otp.requested`
Queue: `platform.notification.identity`

```json
{
  "accountId": "uuid",
  "otp": "123456",
  "expiresAt": "2026-12-04T10:15:00+07:00"
}
```

- Chỉ phát cho account `ACTIVE`.
- Platform lấy email qua `GetAccountContact(accountId)`.

### 2.3. `identity.google_unlink_otp.requested`

Routing key: `identity.google_unlink_otp.requested`
Queue: `platform.notification.identity`

```json
{
  "accountId": "uuid",
  "otp": "123456",
  "expiresAt": "2026-12-04T10:15:00+07:00"
}
```

- Chỉ phát khi account có password local và yêu cầu unlink Google.
- Platform lấy email qua `GetAccountContact(accountId)`.

### 2.4. `identity.account_invite.created`

Routing key: `identity.account_invite.created`
Queue: `platform.notification.identity`

```json
{
  "inviteId": "uuid",
  "token": "opaque-invite-token",
  "expiresAt": "2026-12-07T10:00:00+07:00"
}
```

- Phát khi tạo invite hoặc resend (event mới, cùng inviteId, expiry mới).
- Platform lấy email qua `GetAccountInviteContact(inviteId)`.
- Token là credential một lần; TTL 72h; không log/audit.

## 3. Consumer semantics

Platform `IdentityNotificationWorker`:

1. Register consumer cho queue `platform.notification.identity`; prefetch/concurrency từ topology.
2. Dedup `messageId` bằng `inbox_messages` / `notification.notifications.message_id` unique.
3. Resolve contact qua Identity gRPC:
   - `GetRegistrationContact`
   - `GetAccountContact`
   - `GetAccountInviteContact`
4. Nếu contact không tồn tại/hết hạn:
   - Registration/notification secret expired: `PermanentError` → DLQ.
   - Identity gRPC unavailable: `RetryableError` → retry.
5. Render template `vi/en` bằng `html/template`.
6. Gửi Brevo qua `ports.EmailSender`; ghi `notifications` + `delivery_attempts`.
7. `email.enabled=false`: ghi `SKIPPED`, ack; local dev không gửi.
8. Lỗi transient (timeout, 5xx): `RetryableError`; permanent (4xx invalid email): `PermanentError`; hết retry → DLQ.
9. Không lưu email/OTP/token trong DB Platform.

## 4. Templates

| Template | Locale | Data |
|---|---|---|
| `identity.verify_email` | vi/en | `OTPCode`, `ExpiryMinutes`, `ProductName`, `BrandName`, `Year` |
| `identity.reset_password` | vi/en | `OTPCode`, `ExpiryMinutes`, `ProductName`, `BrandName`, `Year` |
| `identity.google_unlink` | vi/en | `OTPCode`, `ExpiryMinutes`, `ProductName`, `BrandName`, `Year` |
| `identity.account_invite` | vi/en | `InviteLink`, `InviterName`, `RoleName`, `BranchName`, `ExpiryHours`, `ProductName`, `BrandName`, `Year` |

- Subject:
  - `[LittleCafe] Mã xác thực đăng ký`
  - `[LittleCafe] Đặt lại mật khẩu`
  - `[LittleCafe] Xác nhận bỏ liên kết Google`
  - `[LittleCafe] Lời mời tham gia đội ngũ`
- Link invite lấy từ Platform config `notification.web_base_url` + `accept_invite_path`.

## 5. Retry/DLQ

- Exchange `littlecafe.events`; queue `platform.notification.identity`; DLX `littlecafe.events.dlx`; DLQ `platform.notification.identity.dlq`.
- Retry giới hạn theo topology/consumer; lỗi retryable requeue; permanent DLQ.
- Metrics: publish/consume counters, queue/DLQ depth.
- Replay policy: DLQ replay thủ công; event có `eventVersion`; additive field only.

## 6. Security/PII

- Không email/phone trong event/payload.
- OTP/token được phép trong event gửi email; TTL ngắn, single-use; không log/audit.
- Platform không lưu credential; chỉ giữ template/ids/status.
- Contact gRPC chỉ nội bộ mTLS; không log email.
- Audit chỉ IDs/role/branch/reason.
