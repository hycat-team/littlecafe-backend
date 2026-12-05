# Research: Identity — Account, AuthN, RBAC, Branch và Guardian-Child

**Feature**: `duck-002-identity`
**Date**: 2026-12-04
**Sources**: `spec.md`, `.specify/memory/constitution.md`, `docs/system-design/*`, `contracts/*`, `littlecafe-docs` (WF-001, BR-001..009, SR-001/009/013, DEC-013/014/021/025), smart-wardrobe-be reference implementation.

## 1. OTP registration và password reset

**Decision**: Dùng OTP 6 chữ số lưu hoàn toàn trong Redis; không tạo bảng `registration_tokens`, `email_verification_tokens` hay `password_reset_tokens`.

- Registration: Redis giữ temp data + email index + OTP + attempts + cooldown; TTL 15 phút; resend 60 giây; max 5 lần sai.
- Confirm OTP tạo account `ACTIVE` + `GUARDIAN` grant + audit + auto-login; Redis key bị xóa.
- Forgot password: OTP Redis; confirm OTP tạo reset token opaque 32 byte, digest Redis TTL 15 phút; reset dùng `GETDEL` một lần.
- Disabled account không nhận OTP reset; request vẫn 202.
- Google-only account có thể đặt password qua forgot-password.

**Rationale**: Dữ liệu tạm, TTL ngắn, tránh disk row; giảm PII/token tồn đọng; phù hợp flow smart-wardrobe.

**Alternatives considered**:
- Lưu token/OTP trong Postgres: bị loại vì tạo rác và tăng cleanup.
- JWT reset token: bị loại vì cần one-time/revoke; opaque Redis token đơn giản hơn.
- Gửi OTP ngay trong response: bị loại vì lộ credential.

## 2. Account creation timing

**Decision**: Account chỉ được tạo khi confirm OTP; register không tạo row `PENDING_VERIFICATION`.

**Rationale**: Tránh account rác; login trước confirm tự nhiên bị 401 vì chưa có account; không cần cleanup job.

**Alternatives considered**:
- Tạo `PENDING_VERIFICATION` ngay: cần state, cleanup, chặn login rõ hơn nhưng thêm disk row.
- Tạo `ACTIVE` ngay và chặn bằng cờ verified: dễ sinh account chưa verify tồn đọng.

## 3. Session và token

**Decision**:
- Access token ES256 TTL 15 phút.
- Refresh token opaque 32 byte; chỉ lưu SHA-256 digest trong `identity.refresh_sessions`; TTL 30 ngày.
- Rotation mỗi lần refresh; reuse detection revoke toàn bộ `family_id`.
- Logout revoke family hiện tại; logout-all revoke tất cả + bump `token_version`. Per-token blacklist đã bị loại bỏ; access token còn hạn tối đa 15 phút sau logout current.
- Không idle timeout, không login lockout.

**Rationale**: SR-001 yêu cầu rotation/reuse; không có yêu cầu idle/lockout. Refresh session cần bền để revoke/audit nên lưu Postgres, không Redis.

**Alternatives considered**:
- Refresh JWT trong DB: khó revoke/reuse detection; digest opaque tốt hơn.
- Refresh trong Redis: mất dữ liệu khi Redis restart; không phù hợp session dài hạn.

## 4. Token version cache

**Decision**: `accounts.token_version` là nguồn chuẩn trong Postgres; Redis cache `identity:auth_state:<accountId>` dạng JSON `{ver,status}` TTL 1h; lazy load khi miss; `DEL` sau mutation (grant/revoke/disable/password change).

- Identity auth middleware đọc Redis; miss đọc DB.
- Service khác đọc Redis; miss gọi gRPC `GetAccountAuthState`.
- JWT có claim `ver`; mismatch → 401; status != ACTIVE → 403.
- Redis lỗi: Identity fallback DB; service khác fallback gRPC; nếu cả hai fail → 503.

**Rationale**: Tránh đọc disk mỗi request; vẫn giữ DB authoritative; đáp ứng AC token cũ bị từ chối.

**Alternatives considered**:
- Chỉ DB: chậm.
- Chỉ Redis: không authoritative.
- Per-token blacklist: không xử lý role revoke toàn bộ.

## 5. Google OAuth với BFF

**Decision**: BFF quản lý OAuth state/PKCE và redirect; backend expose `POST /identity/auth/google/exchange` nhận `code` + `redirectUri` + `codeVerifier`, exchange và trả token. Backend validate `redirectUri` theo allowlist và dùng đúng redirect URI đó cho token exchange.

- Google verified email → tạo account `ACTIVE` + `GUARDIAN`, bỏ OTP.
- Google gặp pending registration cùng email → hủy pending, tạo account Google (không dùng password pending).
- Email đã có account password → 409; user login password rồi link Google.
- Link Google sau login; unlink chỉ khi có password local + OTP email.

**Rationale**: Phù hợp BFF login-forward đã chọn; backend không cần giữ state; BFF chịu trách nhiệm state/PKCE.

**Alternatives considered**:
- Backend-hosted OAuth redirect + cookie: khó với BFF/SSR.
- Auto-link Google với account password: rủi ro bảo mật/UX.
- ID token endpoint: cần thêm verifier; code exchange tái sử dụng adapter hiện có.

**Note**: `GoogleProvider.AuthURL`/state store scaffold không được dùng trong feature này; giữ adapter `Exchange` và config redirect allowlist. Ghi rõ trong tasks/docs.

## 6. Google link/unlink

**Decision**:
- Link: authenticated, exchange Google code, tạo `account_identities`; một Google identity chỉ thuộc một account; audit.
- Unlink: chỉ khi account có password local; yêu cầu OTP email; xóa identity; audit; Google-only bị 403/409.
- OTP unlink dùng cùng OTP rules; event `identity.google_unlink_otp.requested`.

**Rationale**: Tránh user Google-only mất đường đăng nhập; xác thực lại email trước thao tác nhạy cảm.

**Alternatives considered**:
- Unlink tự do: có thể lockout.
- Không unlink: không đáp ứng nhu cầu đổi phương thức đăng nhập.

## 7. Notification/email integration

**Decision**: Identity ghi outbox event trong transaction; Platform consume:

- `identity.registration_otp.requested` (`registrationId`, `otp`, `expiresAt`, `locale`)
- `identity.password_reset_otp.requested` (`accountId`, `otp`, `expiresAt`, `locale`)
- `identity.google_unlink_otp.requested` (`accountId`, `otp`, `expiresAt`, `locale`)
- `identity.account_invite.created` (`inviteId`, `token`, `expiresAt`, `locale`)

Platform lấy email qua gRPC `GetRegistrationContact`, `GetAccountContact`, `GetAccountInviteContact`. Event không chứa email/phone. Credential trong event có TTL ngắn, single-use; không log/audit.

**Rationale**: Giữ event-driven; tránh PII trong broker; secret cần thiết để gửi email.

**Alternatives considered**:
- gRPC command Identity → Platform: bớt credential trong event nhưng phụ thuộc đồng bộ, trái mô hình event.
- Event chỉ notificationId + Platform fetch secret: an toàn hơn nhưng thêm RPC/lookup; user chọn event mang OTP.

## 8. RBAC, direct grant và invite

**Decision**:
- Direct grant/revoke cho account đã tồn tại; target resolve bằng email.
- Invite cho account chưa tồn tại hoặc cấp qua email; chỉ STAFF/MANAGER.
- Admin grant mọi role; Manager chỉ STAFF tại branch active.
- Invite 72h; resend giữ token, gia hạn 72h; trạng thái PENDING/ACCEPTED/REVOKED; expired suy ra.
- Invite accept: email match; inviter còn quyền; branch active; account hiện có phải ACTIVE; không duplicate grant.
- New invited account cần displayName, password, phone.

**Rationale**: Đáp ứng cả nhu cầu cấp nhanh và cấp qua email; giữ hierarchy.

**Alternatives considered**:
- Invite-only: không grant/revoke nhanh.
- Direct-only: không cấp account mới.
- Admin invite mọi role: mở rộng ngoài nhu cầu.

## 9. Branch/account status

**Decision**:
- Branch giữ `status` ACTIVE/DISABLED + `disabled_at`; disable chặn grant/request branch-scoped; enable làm grant cũ hiệu lực lại; code bất biến; không xóa.
- Account giữ `status` ACTIVE/DISABLED; disable revoke session + bump version; enable không tự khôi phục session.
- Child giữ `status` ACTIVE; chưa có delete.
- Account invite giữ `status`; expired suy ra.

**Rationale**: User chọn giữ status cho branch/child/invite; dễ query/filter; timestamp cho audit.

**Alternatives considered**:
- Derive status hoàn toàn từ timestamp: gọn hơn nhưng query phức tạp.
- Xóa branch/child: không phù hợp audit/history.

## 10. ChildProfile và GuardianLink

**Decision**:
- Child: nickname, dateOfBirth, gender enum `MALE|FEMALE|OTHER|UNSPECIFIED`; DOB không tương lai; không giới hạn tuổi.
- GuardianLink: active/revoked qua `revoked_at`; mỗi cặp chỉ một active; nhiều Guardian.
- Guardian invite code: Redis TTL 48h, single-use; không DB.
- Admin không đọc ChildProfile; chỉ revoke GuardianLink theo linkId; Staff không đọc trực tiếp; Experience dùng read contract.
- Child orphan khi hết link: giữ profile; retention policy deferred.

**Rationale**: Đáp ứng DEC-021; giảm PII; eligibility thuộc Experience.

**Alternatives considered**:
- Age limit 18: trùng logic eligibility, có thể chặn biên.
- Gender free text: khó validate/thống kê.
- Lưu guardian invite DB: dữ liệu tạm, user chọn Redis.

## 11. API/status và error codes

**Decision**:
- Register trả `202`; thêm `GET /identity/auth/registrations/{registrationId}` status resource để có `Location`.
- Problem Details RFC 9457; success envelope `{message,data}`; client cursor page; admin offset page.
- Error code registry `IDENTITY_0001..`:
  - `0001` email đã đăng ký
  - `0002` role/branch không hợp lệ
  - `0003` Admin cuối cùng
  - `0004` branch disabled
  - `0005` grant trùng
  - `0006` GuardianLink trùng
  - `0007` invite invalid/expired
  - `0008` invite email mismatch
  - `0009` Google identity conflict
  - `0010` Google unlink cần password
  - `0011` OTP invalid/expired
  - `0012` invite resend không PENDING
  - `0013` phone required before child
  - `0014` reset token invalid/expired
- Auth/validation/rate-limit errors không gắn code.

**Rationale**: Theo convention hiện có; client rẽ nhánh được lỗi nghiệp vụ.

**Alternatives considered**:
- 200 cho register: không phù hợp async OTP.
- Không status endpoint: trái convention 202 + Location.
- Nhiều code hơn: không cần.

## 12. Seed Admin

**Decision**: CLI một lần `services/commerce/cmd/seed-admin` đọc env `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD`, `SEED_ADMIN_DISPLAY_NAME`, `SEED_ADMIN_PHONE`; hash Argon2id; tạo account `ACTIVE` + `ADMIN` grant + audit nếu chưa có active Admin; idempotent.

**Rationale**: Không seed password trong migration; không endpoint công khai; ops kiểm soát.

**Alternatives considered**:
- Migration seed: password hash khó, secret trong repo.
- Endpoint bootstrap: rủi ro bảo mật.
- First registered user Admin: không an toàn.

## 13. Testing strategy

**Decision**:
- Unit test use case/domain với fake repository/port.
- Integration test Postgres env-gated (`TEST_DATABASE_DSN`), chạy migration trên DB rỗng; skip nếu không có DB.
- API test `httptest`; contract lint; proto lint; generated drift.
- Security tests: OTP replay/expiry, refresh reuse, cross-branch, last Admin, invite email mismatch, Google unlink guard, PII/credential redaction in log/audit/event, email-event credential exception.
- Race test scoped per phase; full `make check` at close-out.
- Performance: staging load validation for p95 ≤ 300 ms and 100 concurrent; record evidence or BLOCKED reason.

**Rationale**: Không có testcontainers dependency; integration env-gated; CI unit/vet; race on push.

**Alternatives considered**:
- Testcontainers: thêm dependency/hạ tầng; không cần cho capstone.
- Chỉ unit: thiếu DB constraints/migration.

## 14. Open questions

Không còn điểm cần làm rõ trong spec. Các mục plan-level:

- Exact OpenAPI/AsyncAPI/proto schema, DTO names, pagination fields.
- Redis key naming/TTL constants, error code final IDs.
- Platform template HTML/copy and queue names.
- Decision-log updates for team-level decisions.
- `make` targets/build for seed-admin if needed.
