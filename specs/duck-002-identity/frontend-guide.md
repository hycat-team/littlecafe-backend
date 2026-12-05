# Frontend Integration Guide - Identity

- Feature/spec: `specs/duck-002-identity/spec.md`
- Requirement/workflow: `littlecafe-docs/workflows/account-and-guardian-child.md` (WF-001)
- Handoff status: **READY_FOR_FRONTEND**
- Canonical contract: `contracts/openapi/components.yaml` (+ `contracts/openapi/generated.gen.go`)
- Counts: new endpoints **46** · changed **0** · removed **0** · client-facing schemas **61** · enums **9**

## 1. Authentication and behavior

- Access token: ES256, 15 minutes, sent as `Authorization: Bearer` or the `access_token` HttpOnly cookie.
- Refresh token: opaque, 30 days, rotated on every refresh; `refresh_token` cookie path is `/api/v1/identity/auth`.
- Login sai email/password trả `401` generic `Email hoặc mật khẩu không chính xác`; không phân biệt email không tồn tại với password sai.
- Google `exchange`/`link` yêu cầu PKCE: gửi `codeVerifier` (43–128 ký tự) cùng `code` và `redirectUri`; `redirectUri` phải khớp exact allowlist và được dùng cho token exchange.
- Đổi/reset mật khẩu với `logoutAllDevices=false`: access token cũ vẫn valid, refresh session vẫn valid; với `true`: bump token_version và revoke toàn bộ refresh session.
- Khi refresh token bị reuse: revoke toàn bộ refresh family; access token cũ vẫn valid đến hết hạn 15 phút (nếu cần revoke ngay, dùng logout-all).
- Change-password sai current password trả `400` kèm lỗi field cụ thể.
- BFF must keep both tokens server-side. The browser/app receives only HttpOnly cookies.
- Logout revokes the current refresh family only. The current access token remains valid until its natural expiry (up to 15 minutes); there is no per-token blacklist.
- Logout-all bumps `token_version`, revokes every refresh session and invalidates every access token.
- Role/account changes bump `token_version`; clients must refresh once on a 401 `WWW-Authenticate: Bearer error="invalid_token"`.
- Idempotency-Key is required by the contract for mutations that declare it; reuse with a different payload is `409`.
- Pagination: cursor (`cursor`, `limit`) for branches/children; offset (`page`, `limit`) for admin tables.
- No SSE surface for Identity.

## 2. Endpoints (46)

### Auth (17)

| Method | Path | Status |
|---|---|---|
| POST | `/identity/auth/register` | new |
| GET | `/identity/auth/registrations/{registrationId}` | new |
| POST | `/identity/auth/register/confirm-otp` | new |
| POST | `/identity/auth/register/resend-otp` | new |
| POST | `/identity/auth/login` | new |
| POST | `/identity/auth/google/exchange` | new |
| POST | `/identity/auth/google/link` | new |
| POST | `/identity/auth/google/unlink/request` | new |
| POST | `/identity/auth/google/unlink/confirm` | new |
| POST | `/identity/auth/refresh` | new |
| POST | `/identity/auth/logout` | new |
| POST | `/identity/auth/logout-all` | new |
| POST | `/identity/auth/forgot-password` | new |
| POST | `/identity/auth/forgot-password/confirm-otp` | new |
| POST | `/identity/auth/forgot-password/resend-otp` | new |
| POST | `/identity/auth/reset-password` | new |
| POST | `/identity/auth/change-password` | new |

### Accounts (8)

| Method | Path | Status |
|---|---|---|
| GET | `/identity/accounts/me` | new |
| PATCH | `/identity/accounts/me` | new |
| GET | `/identity/accounts` | new |
| GET | `/identity/accounts/{accountId}` | new |
| POST | `/identity/accounts/{accountId}/disable` | new |
| POST | `/identity/accounts/{accountId}/enable` | new |
| POST | `/identity/accounts/{accountId}/revoke-sessions` | new |
| GET | `/identity/accounts/{accountId}/role-grants` | new |

### Role grants (3)

| Method | Path | Status |
|---|---|---|
| GET | `/identity/role-grants` | new |
| POST | `/identity/role-grants` | new |
| POST | `/identity/role-grants/{grantId}/revoke` | new |

### Branches (6)

| Method | Path | Status |
|---|---|---|
| GET | `/identity/branches` | new |
| POST | `/identity/branches` | new |
| GET | `/identity/branches/{branchId}` | new |
| PATCH | `/identity/branches/{branchId}` | new |
| POST | `/identity/branches/{branchId}/disable` | new |
| POST | `/identity/branches/{branchId}/enable` | new |

### Children and GuardianLink (7)

| Method | Path | Status |
|---|---|---|
| GET | `/identity/children` | new |
| POST | `/identity/children` | new |
| GET | `/identity/children/{childId}` | new |
| PATCH | `/identity/children/{childId}` | new |
| POST | `/identity/children/{childId}/guardian-invites` | new |
| POST | `/identity/guardian-invites/accept` | new |
| DELETE | `/identity/children/{childId}/guardian-links/{linkId}` | new |

### Account invites (5)

| Method | Path | Status |
|---|---|---|
| GET | `/identity/account-invites` | new |
| POST | `/identity/account-invites` | new |
| POST | `/identity/account-invites/{inviteId}/revoke` | new |
| POST | `/identity/account-invites/{inviteId}/resend` | new |
| POST | `/identity/account-invites/accept` | new |

Request/response bodies, statuses and error codes are canonical in `contracts/openapi/components.yaml`; do not duplicate them here.

## 3. Events

N/A to frontend clients. Identity notification events are internal service-to-service AsyncAPI messages; the frontend never consumes them.

## 4. Client-facing schemas (61)

All 61 client-facing schemas in `components.yaml` were compared with the generated Go types. The changed/new identity group is:

`RegisterRequest`, `RegisterAccepted`, `RegistrationStatus`, `ConfirmRegistrationOtpRequest`, `ResendRegistrationOtpRequest`, `LoginRequest`, `TokenResponse`, `TokenAccount`, `AccountRole`, `GoogleExchangeRequest`, `GoogleUnlinkConfirmRequest`, `RefreshRequest`, `LogoutRequest`, `ForgotPasswordRequest`, `ConfirmForgotPasswordOtpRequest`, `ResendForgotPasswordOtpRequest`, `ResetPasswordRequest`, `ChangePasswordRequest`, `ResetTokenResponse`, `AccountProfile`, `UpdateProfileRequest`, `AccountSummary`, `AccountDetail`, `AccountPage`, `GrantRoleRequest`, `RevokeRoleGrantRequest`, `RoleGrant`, `RoleGrantPage`, `CreateBranchRequest`, `UpdateBranchRequest`, `DisableBranchRequest`, `Branch`, `BranchPage`, `CreateChildRequest`, `UpdateChildRequest`, `ChildSummary`, `ChildDetail`, `ChildPage`, `GuardianLinkSummary`, `GuardianInvite`, `AcceptGuardianInviteRequest`, `GuardianLink`, `CreateAccountInviteRequest`, `AcceptAccountInviteRequest`, `AccountInvite`, `AccountInvitePage`, `AccountInviteAcceptance`, `SuccessResponse`, `ProblemDetails`.

Fields follow camelCase and nullable/omitempty exactly as generated. The contract is the only source of truth; this list is a review index, not a second schema.

## 5. Enums (9)

| Enum | Values |
|---|---|
| `Role` | `GUARDIAN`, `STAFF`, `MANAGER`, `ADMIN` |
| `StaffRole` | `STAFF`, `MANAGER` |
| `AccountStatus` | `ACTIVE`, `DISABLED` |
| `BranchStatus` | `ACTIVE`, `DISABLED` |
| `ChildStatus` | `ACTIVE`, `DELETED` |
| `Gender` | `MALE`, `FEMALE`, `OTHER`, `UNSPECIFIED` |
| `GuardianLinkStatus` | `ACTIVE`, `REVOKED` |
| `RegistrationState` | `PENDING`, `EXPIRED` |
| `AccountInviteStatus` | `PENDING`, `ACCEPTED`, `REVOKED`, `EXPIRED` |

## 6. Errors and compatibility

- Problem Details with `code`, `traceId` and field errors.
- Identity business codes: `IDENTITY_0001..0014`; shared `401/403/404/409/429` otherwise.
- `IDENTITY_0011`: OTP invalid/expired/out of attempts.
- `IDENTITY_0014`: reset token invalid/used/expired.
- `IDENTITY_0003`: last active Admin cannot be disabled/revoked.
- `IDENTITY_0005`/`IDENTITY_0006`: duplicate grant/link.
- `IDENTITY_0007`/`IDENTITY_0008`: invalid invite / invite email mismatch.
- `IDENTITY_0002`/`IDENTITY_0004`: invalid role-branch pair / branch disabled.
- `IDENTITY_0013`: Guardian phone required before creating a child.
- No breaking migration: the whole surface is additive.

## 7. Test evidence

- `go test ./services/commerce/internal/modules/identity/...`: pass.
- Router contract test (`auth_router_test.go`) parses `contracts/openapi/components.yaml` and every mounted Identity route must exist in the spec.
- Handler tests cover register/login/session/password/role/branch/child/invite/admin account routes.
- `make check` (with `TEST_DATABASE_DSN`): pass, coverage 80.3%.

## 8. Sync checklist

- [x] Every client-facing schema compared (count: 61)
- [x] Every enum value compared in both directions (count: 9)
- [x] Every route compared after normalizing path params (count: 46)
- [x] Every claimed HTTP status checked against handler behavior (count: 46 routes; shared 200/201/202/204/400/401/403/404/409/410/429)
