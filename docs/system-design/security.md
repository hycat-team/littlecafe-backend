# Bảo mật

Tài liệu này mô tả các cơ chế bảo mật đang có trong code và các quy tắc đã chốt. Quy tắc bắt buộc nằm trong constitution mục V; khi code chưa đủ, ghi rõ "chưa triển khai".

## 1. Xác thực người dùng

### 1.1 Email/password

- Hash bằng **Argon2id** (`services/commerce/internal/modules/identity/infrastructure/security/passwordutils/argon2id.go`): salt 16 byte ngẫu nhiên, `time=3`, `memory=64 MiB`, `parallelism=2`, key 32 byte; verify bằng so sánh constant-time.
- Password rỗng bị từ chối ngay từ `Hash`.

### 1.2 Google OAuth/OIDC

- Adapter: `services/commerce/internal/modules/identity/infrastructure/oauth/google_provider.go`, cấu hình `google.*` trong `configs/commerce.yaml`.
- Redirect URI chuẩn: `https://api.littlecafe.kids/api/v1/identity/oauth/google/callback`; state TTL mặc định 10 phút.
- Sau callback, backend đổi code lấy identity; frontend redirect/state do BFF quản lý, backend chỉ exchange code và kiểm tra redirect URI allowlist.

### 1.3 Access token ES256

- Ký ES256 ở Commerce (module Identity) (`services/commerce/internal/modules/identity/infrastructure/security/token_service.go`), verify ở `shared/pkg/utils/jwtutils` (`LoadECDSAPublicKey`, `ValidateTokenES256`). **Chỉ Commerce giữ private key** (`signing.private_key_file` trong `configs/commerce.yaml`, bắt buộc ở production theo `Config.Validate`); service khác chỉ nạp public key (`jwt.public_key_file`, bắt buộc ở production theo `validateConfig`).
- Claims: `sub` (user UUID), `email`, `roles` (array `{role, branchId?}`), `ver`, `type`, `iss`, `aud`, `exp`, `iat`, `jti`.
- Branch là request-scoped, không phải claim toàn cục: `BranchAuthorize` đọc branch từ route/query/body, kiểm tra active grant rồi set `CtxBranchId`. Một account có thể có nhiều branch grant.
- `ValidateTokenES256` chặn sai thuật toán (phải đúng `ES256`) và sai token type; lỗi trả `apperror.ErrInvalidAccessToken`/`ErrUnexpectedSigningToken`.

### 1.4 Refresh token

- Sinh 32 byte ngẫu nhiên, encode Base64URL; **chỉ lưu SHA-256 digest** (`services/commerce/internal/modules/identity/infrastructure/security/tokenutils/refresh.go`).
- Rotation: mỗi lần refresh tạo digest mới và đánh dấu `rotated_at`; dùng lại token đã rotate sẽ thu hồi cả family; logout set `revoked_at` trên `identity.refresh_sessions`.
- Logout current chỉ thu hồi refresh family; access token hiện tại vẫn dùng được tới hết hạn tự nhiên (tối đa 15 phút). Logout-all, admin revoke sessions, disable/enable, role grant/revoke và password change với `logoutAllDevices=true` bump `token_version`, nên access token cũ bị từ chối.
- Không dùng per-token blacklist. Auth-state cache được invalidation bằng transactional outbox: mutation ghi outbox record `internal.identity.auth_state.invalidate` trong cùng DB transaction; worker DEL `identity:auth_state:<id>` với retry. Gateway/checker đọc lại DB khi cache miss.

## 2. Service-to-service (gRPC)

- **mTLS** qua `contracts/grpcx/mtls.go`: TLS tối thiểu 1.3; client verify CA + gửi client cert; server `RequireAndVerifyClientCert`.
- Env: `GRPC_TLS_CA_FILE`, `GRPC_TLS_CERT_FILE`, `GRPC_TLS_KEY_FILE`; `GRPC_MTLS_REQUIRED=true` bắt buộc có đủ 3 path, thiếu → fail ngay khi khởi động (fail closed).
- Certificate do private CA cấp, nằm ngoài Git, mount read-only tại `/run/littlecafe/certs`. `deployments/scripts/ensure-certs.sh` tự cấp/renew leaf từ CA ổn định; `certs-check.sh` preflight; `rotate-mtls-certs.sh` chỉ dùng cho full CA rotation. Leaf 90 ngày, CA 10 năm (`LITTLECAFE_CERT_DAYS`, `LITTLECAFE_CA_DAYS`). Chi tiết vận hành: `docs/operations/certificates.md`.
- Mỗi service có client cert `<service>-client` dùng cho mọi target; gRPC lấy TLS server name từ dial authority (DNS service), không có env server name. Cert chỉ xác thực service identity; `RequireService` quyết định RPC nào được gọi. Checklist onboarding: [`architecture.md`](architecture.md) §7.
- **User JWT đi kèm khi service hành động thay người dùng**: `contracts/grpcx/metadata.go` truyền metadata `x-littlecafe-jwt`; mTLS xác thực service, metadata xác thực người dùng.
- Lỗi gRPC được bridge giữ nguyên status, message client-facing và `code` (qua `google.rpc.ErrorInfo.Reason`); locale lan qua metadata `x-littlecafe-locale` và `ErrorInfo.Metadata` (`messageKey`, `locale`); field errors dự trữ cho `google.rpc.BadRequest.FieldViolations`. Details là additive, client bỏ qua loại không biết.

## 3. Phân quyền (RBAC)

- Bốn role chính thức: `GUARDIAN`, `STAFF`, `MANAGER`, `ADMIN`; `GUEST` unauthenticated (DEC-013). `USER` trong scaffold hiện tại là legacy, phải migrate; không mở rộng model cũ.
- Một account có thể multi-role và multi-branch active grant; `STAFF`/`MANAGER` bắt buộc `branchId`; grant/revoke giữ lịch sử trong `account_role_grants`.
- JWT chứa `roles` array với `branchId` cho role branch-scoped; thay đổi grant bump token version/revoke refresh token.
- Kết hợp **role + branch**, **ownership**, **Guardian-Child** (mọi dữ liệu trẻ em phải qua `GuardianLink`) và **assignment** cho vận hành; cross-branch trả `403`.
- Chi tiết actor/quyền theo `littlecafe-docs/business/actors-and-permissions.md` và workflow tương ứng.
- Helper context: `contextutils.GetUserId`, `GetRoleSlug` (legacy), `GetAccessToken`; sau migration cần helper đọc role set/branch. Trả `ErrUnauthorized` khi thiếu.

## 4. Dữ liệu nhạy cảm

- **AES-GCM** (`shared/pkg/utils/cryptoutils/aesgcm.go`): nonce ngẫu nhiên, hỗ trợ associated data. Dùng cho encrypted snapshot của withdrawal với withdrawal ID làm associated data.
- Không lưu bank profile tái sử dụng; mỗi withdrawal lưu snapshot mã hoá (theo `littlecafe-docs/integrations/payos.md`).
- PII không xuất hiện trong log, event hoặc fixture ngoài mức tối thiểu.
- Secret và certificate nằm ngoài Git dưới dạng plaintext; env deployment staging/production được commit dưới dạng ciphertext SOPS (age). Local `.env` per-dev không commit. Xem [`../development/sops-keys.md`](../development/sops-keys.md).

## 5. API surface

- Lỗi trả `application/problem+json` theo RFC 9457 kèm `code` (khi có), `traceId`, `errors` — xem `design-pattern.md` §1.
- `traceId` lấy từ `X-Trace-ID` do Nginx sinh (`$request_id`). Gọi trực tiếp service không qua Nginx thì header trống và `traceId` rỗng.
- Access token ưu tiên `Authorization: Bearer`; fallback cookie `access_token`. Refresh token dùng cookie `refresh_token`; cả hai `HttpOnly`, `Secure`, `SameSite=Lax`.
- Access-token 401: missing credentials return `WWW-Authenticate: Bearer`; invalid, expired or revoked tokens return `WWW-Authenticate: Bearer error="invalid_token"`. The client refreshes once, retries once, and logs out if refresh fails. It must not refresh on plain `Bearer` or `403`.
- HTTP authentication xảy ra duy nhất ở OpenResty Gateway: verify JWT + Redis `identity:auth_state:<id>`; cache miss gọi `GET /api/v1/internal/identity/auth-state/{accountId}` của Commerce (DB primary + singleflight + validate-after-set). Gateway set `X-User-Id`, `X-User-Roles` (base64 JSON), `X-User-Token`, `X-Gateway-Auth`; service dùng `GatewayIdentityMiddleware`, không verify JWT/Redis.
- gRPC service-to-service vẫn verify JWT riêng bằng public key; đây là boundary khác, không dùng HTTP middleware.
- Redis auth-state TTL = refresh token TTL; login/refresh không ghi cache; chỉ ghi khi bump hoặc cache miss. Redis và DB cùng lỗi trả `503` fail closed.
- CORS do OpenResty gateway xử lý duy nhất (service Go không set CORS); gateway strip CORS header từ upstream để tránh trùng. Allowlist theo `FRONTEND_ORIGINS`, `Access-Control-Allow-Credentials: true`; production không dùng wildcard. Expose `Content-Language`, `X-Trace-ID`, `WWW-Authenticate`, `RateLimit-*`, `Retry-After`, `Deprecation`, `Sunset`, `Location`.
- Mutation quan trọng yêu cầu `Idempotency-Key` (xem `littlecafe-docs/api/conventions.md` và `design-pattern.md` §17). Thiếu key → `400`; đang xử lý/payload khác → `409`; Redis lỗi → `503` fail closed.
- Rate limit: shield theo IP dùng Redis token bucket (`RateLimitMiddleware`), quota nghiệp vụ và login/OTP dùng Redis fixed-window (`IRateLimiter`); cả hai fail-open khi Redis lỗi, Nginx `limit_req` là shield ở biên. Response trả `X-RateLimit-Limit/Remaining/Reset`; `429` trả `Retry-After` (giây).
