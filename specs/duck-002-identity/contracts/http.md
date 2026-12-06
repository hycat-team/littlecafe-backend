# HTTP Contract: Identity

**Feature**: `duck-002-identity`
**Base path**: `/api/v1/identity`
**Status**: Draft; canonical OpenAPI updated during implementation.

## 1. Security

- `bearerAuth`: access JWT ES256.
- `accessTokenCookie`: `access_token`, HttpOnly/Secure/SameSite=Lax.
- `refreshTokenCookie`: `refresh_token`, HttpOnly/Secure/SameSite=Lax, Path `/api/v1/identity/auth`.
- BFF: login/refresh/logout/Google exchange trả token trong body; BFF giữ server-side, browser/app không thấy.
- Public: register/status/confirm/resend/login/Google exchange/forgot/reset/invite accept.
- Protected: account/role/branch/child/invite management.
- Access-token 401 challenge:
  - Missing credentials: `WWW-Authenticate: Bearer`.
  - Invalid, expired or revoked access token: `WWW-Authenticate: Bearer error="invalid_token"`.
  - The client refreshes once on `invalid_token`, retries the original request once, and logs out if refresh also fails. It must not refresh on plain `Bearer` or on `403`.

## 2. Common schemas

### Success envelope

```json
{ "message": "Thành công", "data": {} }
```

### TokenResponse

```json
{
  "accessToken": "eyJ...",
  "refreshToken": "opaque",
  "tokenType": "Bearer",
  "accessTokenExpiresInSeconds": 900,
  "refreshTokenExpiresInSeconds": 2592000,
  "account": {
    "id": "uuid",
    "email": "parent@example.com",
    "displayName": "Nguyễn Văn A",
    "phone": "0901234567",
    "roles": [{ "role": "GUARDIAN" }]
  }
}
```

### RegisterAccepted (202)

```json
{
  "registrationId": "uuid",
  "maskedEmail": "n***@gmail.com",
  "otpExpiresInSeconds": 900,
  "resendAvailableInSeconds": 60
}
```

`Location: /api/v1/identity/auth/registrations/{registrationId}`.

### ProblemDetails

Theo `contracts/openapi/components.yaml`: `type`, `title`, `status`, `detail?`, `instance?`, `code?`, `traceId?`, `errors[]?`.

## 3. Auth operations

| Method | Path | Auth | Request | Success | Errors |
|---|---|---|---|---|---|
| POST | `/auth/register` | Public | `RegisterRequest` | `202 RegisterAccepted` + Location | 400, 409, 429 |
| GET | `/auth/registrations/{registrationId}` | Public | – | `200 RegistrationStatus` | 404 |
| POST | `/auth/register/confirm-otp` | Public | `ConfirmRegistrationOtpRequest` | `200 TokenResponse` | 400, 409, 410, 429 |
| POST | `/auth/register/resend-otp` | Public | `ResendRegistrationOtpRequest` | `202 RegisterAccepted` | 400, 404, 410, 429 |
| POST | `/auth/login` | Public | `LoginRequest` | `200 TokenResponse` | 401, 403, 429 |
| POST | `/auth/google/exchange` | Public (BFF) | `GoogleExchangeRequest` | `200 TokenResponse` | 400, 401, 409, 503 |
| POST | `/auth/google/link` | Bearer | `GoogleExchangeRequest` | `200 AccountProfile` | 401, 403, 409, 503 |
| POST | `/auth/google/unlink/request` | Bearer | – | `202` | 401, 403, 409, 429 |
| POST | `/auth/google/unlink/confirm` | Bearer | `{otpCode}` | `200` | 400, 401, 403, 410 |
| POST | `/auth/refresh` | Refresh token body/cookie | `RefreshRequest` | `200 TokenResponse` | 401, 403 |
| POST | `/auth/logout` | Bearer | `LogoutRequest` | `204` | 401 |
| POST | `/auth/logout-all` | Bearer | – | `204` | 401 |
| POST | `/auth/forgot-password` | Public | `{email}` | `202` | 429 |
| POST | `/auth/forgot-password/confirm-otp` | Public | `{email,otpCode}` | `200 ResetTokenResponse` | 400, 410, 429 |
| POST | `/auth/forgot-password/resend-otp` | Public | `{email}` | `202` | 400, 429 |
| POST | `/auth/reset-password` | Reset token body | `ResetPasswordRequest` | `200` | 400, 410 |
| POST | `/auth/change-password` | Bearer | `ChangePasswordRequest` | `200` | 400, 401, 403 |

### Request fields

- `RegisterRequest`: `email`, `password`, `displayName`, `phone`.
- `ConfirmRegistrationOtpRequest`: `registrationId?`, `email?`, `otpCode`; at least one identifier; prefer `registrationId`.
- `ResendRegistrationOtpRequest`: `registrationId?`, `email?`; prefer `registrationId`, fallback email.
- `LoginRequest`: `email`, `password`.
- `GoogleExchangeRequest`: `code`, `redirectUri`.
- `RefreshRequest`: `refreshToken?` (fallback cookie).
- `LogoutRequest`: `refreshToken?`.
- `ResetPasswordRequest`: `resetToken`, `newPassword`, `logoutAllDevices` (default false).
- `ChangePasswordRequest`: `currentPassword?`, `newPassword`, `logoutAllDevices` (default false).
- `RegistrationStatus`: `registrationId`, `status` (`PENDING|EXPIRED`), `maskedEmail`, `otpExpiresInSeconds`, `resendAvailableInSeconds`.
- `ResetTokenResponse`: `resetToken`, `expiresInSeconds` (900).

`202` for register has a status resource and `Location`. Forgot-password, resend-otp, Google unlink request are `202` actions without a status resource; they intentionally omit `Location` (documented convention exception). `Location` is returned only when the created resource has a GET-by-id route; `POST /role-grants` and `POST /account-invites` return the created resource in the body without `Location`.

### Google BFF note

BFF owns OAuth state/PKCE and redirect. Backend requires `codeVerifier` (43-128 chars) on `google/exchange` and `google/link`, validates `redirectUri` against the exact allowlist, and uses that URI for the token exchange. Backend does not expose a redirect/callback route in this feature.

### Unlink note

- Only account with local password can unlink.
- OTP purpose `GOOGLE_UNLINK`; TTL 15m, resend 60s, max 5.
- Unlink removes Google identity; password remains; audit.

## 4. Account operations

| Method | Path | Auth | Request | Success | Errors |
|---|---|---|---|---|---|
| GET | `/accounts/me` | Bearer | – | `200 AccountProfile` | 401 |
| PATCH | `/accounts/me` | Bearer | `UpdateProfileRequest` | `200 AccountProfile` | 400, 401 |
| GET | `/accounts` | Admin | filters `email,status,role,branchId,page,limit` | `200 AdminPage<AccountSummary>` | 401, 403 |
| GET | `/accounts/{accountId}` | Admin | – | `200 AccountDetail` | 401, 403, 404 |
| POST | `/accounts/{accountId}/disable` | Admin | – | `200 AccountDetail` | 401, 403, 404, 409 |
| POST | `/accounts/{accountId}/enable` | Admin | – | `200 AccountDetail` | 401, 403, 404 |
| POST | `/accounts/{accountId}/revoke-sessions` | Admin | – | `204` | 401, 403, 404 |
| GET | `/accounts/{accountId}/role-grants` | Self/Admin | `page,limit` | `200 AdminPage<RoleGrant>` | 401, 403, 404 |

- `UpdateProfileRequest`: `displayName?`, `phone?`; email immutable.
- PATCH `phone` semantics:
  | Request | Behavior |
  |---|---|
  | field omitted | keep current phone |
  | `"phone": null` | keep current phone |
  | `"phone": ""` | clear phone |
  | `"phone": "0901234567"` | validate and replace |
- PATCH `displayName`: omitted/null keeps the current value; an empty or whitespace-only value is `400`.
- A PATCH with no effective field change (both fields absent/null) is `400`.
- `AccountProfile`: `id,email,displayName,phone,status,roles[],createdAt,updatedAt`.
- `AccountSummary`: `id,email,displayName,phone,status,roles[],createdAt`.
- `AccountDetail`: profile + `googleLinked`, `roleGrants[]` summary, `createdAt,updatedAt`.
- Admin has no ChildProfile read endpoint; Admin may only revoke a GuardianLink by `linkId`. Staff has no ChildProfile read endpoint.

## 5. Role and branch operations

| Method | Path | Auth | Request | Success | Errors |
|---|---|---|---|---|---|
| GET | `/role-grants` | Admin/Manager | `branchId?,role?,accountId?,page,limit` | `200 AdminPage<RoleGrant>` | 401, 403 |
| POST | `/role-grants` | Admin/Manager | `GrantRoleRequest` | `201 RoleGrant` | 400, 401, 403, 404, 409 |
| POST | `/role-grants/{grantId}/revoke` | Admin/Manager | `{reason?}` | `200 RoleGrant` | 401, 403, 404, 409 |
| GET | `/branches` | Public/Admin | `includeDisabled?,cursor,limit` | `200 CursorPage<Branch>` | 400, 403 |
| GET | `/branches/{branchId}` | Public/Manager/Admin | – | `200 Branch` | 404 |
| POST | `/branches` | Admin | `CreateBranchRequest` | `201 Branch` + Location | 400, 401, 403, 409 |
| PATCH | `/branches/{branchId}` | Admin | `UpdateBranchRequest` | `200 Branch` | 400, 401, 403, 404 |
| POST | `/branches/{branchId}/disable` | Admin | `{reason?}` | `200 Branch` | 401, 403, 404, 409 |
| POST | `/branches/{branchId}/enable` | Admin | – | `200 Branch` | 401, 403, 404 |

- `GrantRoleRequest`: `email`, `role`, `branchId?`, `reason?`.
- Manager only `STAFF` at an active branch where they hold `MANAGER`; Admin any role. Manager cannot grant/revoke `MANAGER`/`ADMIN`.
- `RoleGrant`: `id,accountId,accountEmail,role,branchId?,branchName?,grantedBy,createdAt,revokedAt?,revokedBy?,reason?`.
- `Branch`: `id,code,name,address?,phone?,status,createdAt,updatedAt,disabledAt?`.
- `CreateBranchRequest`: `code`, `name`, `address?`, `phone?`; code immutable.
- `UpdateBranchRequest`: `name?`, `address?`, `phone?`.
- `includeDisabled=true` requires Admin; public list returns active only.
- Manager branch list: `GET /branches/{branchId}` only for active grant; no all-branch list.

## 6. Child and GuardianLink operations

| Method | Path | Auth | Request | Success | Errors |
|---|---|---|---|---|---|
| GET | `/children` | Guardian | `cursor,limit` | `200 CursorPage<ChildSummary>` | 401, 403 |
| POST | `/children` | Guardian | `CreateChildRequest` | `201 ChildDetail` + Location | 400, 401, 403, 409 |
| GET | `/children/{childId}` | Guardian with link | – | `200 ChildDetail` | 401, 403, 404 |
| PATCH | `/children/{childId}` | Guardian with link | `UpdateChildRequest` | `200 ChildDetail` | 400, 401, 403, 404 |
| POST | `/children/{childId}/guardian-invites` | Guardian with link | – | `201 GuardianInvite` | 401, 403, 404, 429 |
| POST | `/guardian-invites/accept` | Guardian | `{code}` | `200 GuardianLink` | 400, 401, 403, 404, 409, 429 |
| DELETE | `/children/{childId}/guardian-links/{linkId}` | Guardian/Admin | – | `204` | 401, 403, 404 |

- `CreateChildRequest`: `nickname`, `dateOfBirth` (`YYYY-MM-DD`), `gender` (`MALE|FEMALE|OTHER|UNSPECIFIED`).
- `UpdateChildRequest`: `nickname?`, `dateOfBirth?`, `gender?`.
- `ChildSummary`: `id,nickname,dateOfBirth,gender,status,createdAt`.
- `ChildDetail`: summary + `guardianLinks[]` (linkId, guardianId, status, createdAt, revokedAt?).
- `GuardianInvite`: `code`, `expiresAt` (48h).
- `GuardianLink`: `id,childId,guardianId,createdAt`.
- Admin has no child read endpoint; only `DELETE /children/{childId}/guardian-links/{linkId}` by linkId.
- Staff has no child endpoint; Experience uses gRPC after assignment.

## 7. Account invite operations

| Method | Path | Auth | Request | Success | Errors |
|---|---|---|---|---|---|
| POST | `/account-invites` | Admin/Manager | `CreateAccountInviteRequest` | `201 AccountInvite` | 400, 401, 403, 404, 409 |
| GET | `/account-invites` | Admin/Manager | `status?,branchId?,email?,page,limit` | `200 AdminPage<AccountInvite>` | 401, 403 |
| POST | `/account-invites/{inviteId}/revoke` | Admin/Manager | – | `200 AccountInvite` | 401, 403, 404, 409 |
| POST | `/account-invites/{inviteId}/resend` | Admin/Manager | – | `200 AccountInvite` | 401, 403, 404, 409, 429 |
| POST | `/account-invites/accept` | Optional bearer | `AcceptAccountInviteRequest` | `200 AccountInviteAcceptance` | 400, 401, 403, 404, 409 |

- `CreateAccountInviteRequest`: `email`, `role` (`STAFF|MANAGER`), `branchId`.
- Manager only invites `STAFF` at an active branch where they hold `MANAGER`; Admin may invite `STAFF` or `MANAGER`.
- `AccountInvite`: `id,email,role,branchId,invitedBy,status,expiresAt,acceptedAt?,createdAt`.
- `AcceptAccountInviteRequest`: `token`, `displayName?`, `password?`, `phone?`.
  - Without bearer: new account; require displayName, password, phone.
  - With bearer: existing account; email must match; body only token.
- `AccountInviteAcceptance`: `inviteId,accountId,accountCreated,role,branchId`.
- Accept does not auto-login; client logs in with the new/existing account.
- Resend only `PENDING` not expired; extends `expiresAt` by 72h; rate limit 60s.

## 8. Idempotency

Required `Idempotency-Key`:

- `POST /role-grants`, `POST /role-grants/{grantId}/revoke`
- `POST /branches`, `PATCH /branches/{branchId}`, disable/enable
- `POST /children`, `PATCH /children/{childId}`
- `DELETE /children/{childId}/guardian-links/{linkId}`
- `POST /account-invites`, revoke/resend
- `POST /accounts/{accountId}/disable`, enable, revoke-sessions

Auth endpoints use OTP cooldown/one-time tokens instead of idempotency keys. Missing key → 400; same key different payload → 409; Redis unavailable → 503.

## 9. Pagination

- `GET /children`, `GET /branches`: cursor (`limit` default 20, max 100; `cursor` opaque; `items`, `nextCursor?`, `hasMore`).
- `GET /accounts`, `GET /accounts/{accountId}/role-grants`, `GET /role-grants`, `GET /account-invites`: AdminPage (`page` default 1, `limit` default 20, `items`, `totalItems`).
- Filter/sort unknown field → 400.

## 10. Error code mapping

| Code | HTTP | Meaning |
|---|---|---|
| `IDENTITY_0001` | 409 | Email đã đăng ký |
| `IDENTITY_0002` | 400 | Role/branch không hợp lệ |
| `IDENTITY_0003` | 409 | Không thể revoke/disable Admin cuối cùng |
| `IDENTITY_0004` | 409 | Branch đang disabled |
| `IDENTITY_0005` | 409 | Grant active trùng |
| `IDENTITY_0006` | 409 | GuardianLink active trùng |
| `IDENTITY_0007` | 400 | Invite không hợp lệ/hết hạn/không PENDING |
| `IDENTITY_0008` | 403 | Email invite không khớp account |
| `IDENTITY_0009` | 409 | Google identity conflict |
| `IDENTITY_0010` | 409 | Unlink Google cần password local |
| `IDENTITY_0011` | 400 | OTP không hợp lệ/hết hạn/hết lượt |
| `IDENTITY_0012` | 409 | Invite không thể resend |
| `IDENTITY_0013` | 409 | Phone bắt buộc trước khi tạo Child |
| `IDENTITY_0014` | 400 | Reset token không hợp lệ/hết hạn |

OpenAPI `x-error-codes` is the canonical registry; this table is the feature mapping.

Auth 401, generic 403, validation 400, rate limit 429, internal 500, dependency 503 không gắn code.

## 11. Rate limit

- OTP gửi/resend: 1 lần/60 giây cho mỗi email + purpose; max 5 lần nhập sai; OTP TTL 15 phút.
- Invite resend: 1 lần/60 giây.
- Không login lockout window.
- Nginx/IP shield và global rate limit theo hạ tầng; `429` có `Retry-After`.
