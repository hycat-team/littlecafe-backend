# Frontend Integration Guide - Identity

> DRAFT seed for Phase 3 (US1). T116/T117 complete the route/DTO/enum counts
> and move the status to `READY_FOR_FRONTEND`.

## 1. Summary

- Feature/spec: `specs/duck-002-identity/spec.md`
- Requirement/workflow: `littlecafe-docs` WF-001 / BR-001..009 / DEC-013, DEC-014, DEC-021, DEC-025
- Handoff status: `DRAFT`
- Canonical contracts: `contracts/openapi/components.yaml` + `generated.gen.go`; `contracts/asyncapi/asyncapi.yaml`; `contracts/proto/identity/v1/identity.proto`
- Counts: new endpoints TBD; changed TBD; removed 0; events 4; DTOs TBD

## 2. Authentication and behavior

- Access token: `Authorization: Bearer <accessToken>` preferred; cookie fallback `access_token`.
- Refresh token: opaque, `HttpOnly` cookie `refresh_token` or request field; BFF keeps it server-side.
- Missing token: `401` + `WWW-Authenticate: Bearer`.
- Invalid/expired/revoked access token: `401` + `WWW-Authenticate: Bearer error="invalid_token"`.
- Refresh flow:
  1. On `401` with `error="invalid_token"`, call `POST /api/v1/identity/auth/refresh` once.
  2. If refresh succeeds, retry the original request once.
  3. If refresh fails, clear the session and send the user to login.
  4. Do not refresh on plain `Bearer` (missing token) or on `403`.
- If the browser calls the API directly, `WWW-Authenticate` must be exposed by
  CORS (`Access-Control-Expose-Headers`); the BFF can read it server-side.
- Idempotency: required on the mutations listed in `contracts/http.md` §8.
- Pagination: cursor for client lists; admin offset pages.

## 3. Endpoints

| Method | Path | Status | Notes |
|---|---|---|---|
| POST | `/api/v1/identity/auth/register` | new | `202` + `Location`; 409 if email exists; 429 cooldown |
| GET | `/api/v1/identity/auth/registrations/{registrationId}` | new | `200` pending/expired status; 404 unknown |
| POST | `/api/v1/identity/auth/register/confirm-otp` | new | `200` token response; auto-login |
| POST | `/api/v1/identity/auth/register/resend-otp` | new | `202`; 429 cooldown |
| POST | `/api/v1/identity/auth/login` | new | `200` token response; generic 401 |
| POST | `/api/v1/identity/auth/google/exchange` | new | `200` token response; 409 password-account conflict |
| POST | `/api/v1/identity/auth/google/link` | new | bearer; `200` profile; 409 conflict |
| POST | `/api/v1/identity/auth/google/unlink/request` | new | bearer; `202`; 409 if no local password |
| POST | `/api/v1/identity/auth/google/unlink/confirm` | new | bearer; `200` after OTP |
| GET | `/api/v1/identity/accounts/me` | new | bearer; `200` profile |
| PATCH | `/api/v1/identity/accounts/me` | new | bearer; `200` profile; see phone rules |

## 4. Events

| Topic / routing key | Payload summary | Status |
|---|---|---|
| `identity.registration_otp.requested` | `{registrationId, otp, expiresAt}` | new |
| `identity.password_reset_otp.requested` | `{accountId, otp, expiresAt}` | new |
| `identity.google_unlink_otp.requested` | `{accountId, otp, expiresAt}` | new |
| `identity.account_invite.created` | `{inviteId, token, expiresAt}` | new |

The frontend does not consume these events; Platform/Notification sends the
emails. OTP/token values must never be logged or displayed.

## 5. Client-facing DTOs

| DTO | Fields | Status |
|---|---|---|
| `RegisterRequest` | `email, password, displayName, phone` | new |
| `RegisterAccepted` | `registrationId, maskedEmail, otpExpiresInSeconds, resendAvailableInSeconds` | new |
| `TokenResponse` | `accessToken, refreshToken, tokenType, accessTokenExpiresInSeconds, refreshTokenExpiresInSeconds, account` | new |
| `TokenAccount` | `id, email, displayName, phone, roles[]` | new |
| `AccountProfile` | `id, email, displayName, phone, status, roles[], createdAt, updatedAt` | new |
| `UpdateProfileRequest` | `displayName?, phone?` | new |
| `GoogleExchangeRequest` | `code, redirectUri` | new |
| `GoogleUnlinkConfirmRequest` | `otpCode` | new |

### PATCH `/api/v1/identity/accounts/me`

| Request | Behavior |
|---|---|
| `{}` or both fields absent/null | `400`; no effective change |
| `{"displayName": "New name"}` | update name; keep phone |
| `{"phone": "0901234567"}` | validate and replace phone |
| `{"phone": ""}` | clear phone |
| `{"phone": null}` | keep phone; null is not a clear signal |

`email` is immutable. `displayName` is 2-100 characters after trim and cannot be
empty. `phone` is optional `+` plus 9-15 digits.

## 6. Enums

| Enum | Values |
|---|---|
| Role | `GUARDIAN`, `STAFF`, `MANAGER`, `ADMIN` |
| Account status | `ACTIVE`, `DISABLED` |
| Registration status | `PENDING`, `EXPIRED` |

## 7. Errors and compatibility

- Problem Details: `application/problem+json`, `type=about:blank`, optional `code`, `traceId`, `errors[]`.
- Business codes are declared in OpenAPI `x-error-codes`; auth/validation/rate-limit errors are code-less.
- `401` refresh behavior is described in §2.
- PATCH empty-string clear is a client-visible convention; do not send `null` to clear.
- Compatibility: additive fields only in this feature; no removed endpoint.

## 8. Sync checklist (T116/T117)

- [ ] Every JSON field the feature's DTOs emit appears above (count: TBD)
- [ ] Every enum value compared against its Go constant block (count: TBD)
- [ ] Every route compared after normalizing path params (count: TBD)
- [ ] Every HTTP status claimed above is one the handler can return (count: TBD)

The guide stays `DRAFT` until the counts and evidence are complete.
