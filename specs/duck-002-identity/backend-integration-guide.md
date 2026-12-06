# Backend Integration Guide - Identity

- Feature/spec: `specs/duck-002-identity/spec.md`
- Requirement/workflow: `littlecafe-docs/workflows/account-and-guardian-child.md` (WF-001)
- Handoff status: **READY_FOR_BACKEND**
- Canonical contracts: `contracts/proto/identity/v1/identity.proto`, `contracts/asyncapi/asyncapi.yaml`
- Counts: new RPCs **8** · changed **0** · removed **0** · events **4** · messages **15** · enum values **13** · consumer queues **1** · internal HTTP endpoints **1** · gateway headers **3**

## 1. Consumers and transport

| Producer | Consumer | Transport | Contract | Sync/async | Boundary |
|---|---|---|---|---|---|
| Client/BFF | OpenResty Gateway | HTTPS | public OpenAPI | sync | edge |
| OpenResty Gateway | Commerce/Identity | HTTP internal + service trust | `GET /api/v1/internal/identity/auth-state/{accountId}` | sync | edge auth cache-miss |
| Commerce/Identity | Experience, AI, Platform | gRPC mTLS | `contracts/proto/identity/v1/identity.proto` | sync | service-to-service |
| Commerce/Identity | Platform/Notification | RabbitMQ event | `contracts/asyncapi/asyncapi.yaml` | async | service-to-service |
| Commerce/Identity | Commerce/Order, Wallet | in-process contract | `presentation/contract/*.go` | sync | module-to-module |

Service-to-service reads use gRPC only. The only internal HTTP call is the edge auth-state lookup from OpenResty Gateway to Commerce/Identity (`GET /api/v1/internal/identity/auth-state/{accountId}`) on a Redis cache miss. It is internal-only, protected by the gateway trust policy, and MUST NOT be used by sibling services.

## 2. gRPC

### 2.1 Method matrix (8)

| Method | Request → Response | Status | Caller → Callee |
|---|---|---|---|
| `GetAccount` | `GetAccountRequest` → `AccountSummary` | new | any → Identity |
| `GetBranch` | `GetBranchRequest` → `BranchSummary` | new | any → Identity |
| `CheckGuardianLink` | `CheckGuardianLinkRequest` → `CheckGuardianLinkResponse` | new | any → Identity |
| `GetChildProfile` | `GetChildProfileRequest` → `ChildSnapshot` | new | Experience/Platform → Identity |
| `GetAccountContact` | `GetAccountContactRequest` → `AccountContact` | new | Platform → Identity |
| `GetAccountInviteContact` | `GetAccountInviteContactRequest` → `AccountInviteContact` | new | Platform → Identity |
| `GetRegistrationContact` | `GetRegistrationContactRequest` → `RegistrationContact` | new | Platform → Identity |
| `GetAccountAuthState` | `GetAccountAuthStateRequest` → `AccountAuthState` | new | any → Identity |

### 2.2 Call behavior

- Address: Commerce gRPC port (`GRPC_PORT`, default `9090`); Platform uses `notification.identity_grpc_address` (`commerce:9090` in Compose).
- mTLS is mandatory in shared environments; each service presents its own `<service>-client.crt/.key` + `ca.crt` through `GRPC_CLIENT_TLS_CA_FILE`, `GRPC_CLIENT_TLS_CERT_FILE`, `GRPC_CLIENT_TLS_KEY_FILE`. The TLS server name is derived from the dial authority; there is no server-name env. Server credentials stay on `GRPC_TLS_*`. Local development may use plaintext when `GRPC_MTLS_REQUIRED=false` and `SERVER_ENV=development`; the client sends `x-littlecafe-service` and the server accepts it only in that mode.
- Contact RPCs (`GetAccountContact`, `GetAccountInviteContact`, `GetRegistrationContact`) are authorized only for caller `platform`. Other read RPCs accept the four registered services.
- User-scoped `GetChildProfile` forwards the end-user access token in metadata `x-littlecafe-jwt`; the server validates ES256 `iss/aud` and requires an active GuardianLink for the JWT subject. Admin has no child read path.
- Locale: `x-littlecafe-locale` is propagated by `grpcx` interceptors.
- Deadline: Platform sets `notification.identity_grpc_timeout_seconds` (default 5s).
- Retry: Platform contact lookup failures are retryable at the event layer.

### 2.3 Errors and metadata

| Condition | gRPC status | Caller behavior |
|---|---|---|
| Missing/invalid user JWT | `PERMISSION_DENIED` | do not retry; fix caller identity |
| No active GuardianLink | `PERMISSION_DENIED` | do not retry |
| Unknown account/branch/child/invite/registration | `NOT_FOUND` | permanent event error / no retry |
| Invalid UUID | `INVALID_ARGUMENT` | permanent |
| Database/internal failure | `INTERNAL` | retryable |
| Contact service unavailable | `UNAVAILABLE`/timeout | retryable |

Business codes use `google.rpc.ErrorInfo.Reason` via `contracts/grpcx/errors.go`.

## 3. Events (4)

| Exchange | Routing key | Queue | Event | Producer | Consumer |
|---|---|---|---|---|---|
| `littlecafe.events` | `identity.registration_otp.requested` | `platform.notification.identity` | registration OTP | Commerce/Identity | Platform/Notification |
| `littlecafe.events` | `identity.password_reset_otp.requested` | same | password reset OTP | Commerce/Identity | Platform/Notification |
| `littlecafe.events` | `identity.google_unlink_otp.requested` | same | Google unlink OTP | Commerce/Identity | Platform/Notification |
| `littlecafe.events` | `identity.account_invite.created` | same | Staff/Manager invite | Commerce/Identity | Platform/Notification |

- Payloads: AsyncAPI `Identity*Payload` schemas. Registration carries `registrationId/otp/expiresAt`; reset and unlink carry `accountId/otp/expiresAt`; invite carries `inviteId/token/expiresAt/role/branchId/invitedBy`. Platform resolves the recipient through `GetRegistrationContact`, `GetAccountContact`, or `GetAccountInviteContact`, and resolves branch name/inviter display name through `GetBranch`/`GetAccount` (fallback generic if lookup fails).
- Events never contain email or phone. Platform resolves the recipient through `GetRegistrationContact`, `GetAccountContact`, or `GetAccountInviteContact`.
- OTP/token are short-lived credentials: never log or audit them.
- Outbox: producer writes the event in the same transaction as the business mutation. Consumer claims `inbox_messages` and creates the notification in the same shared `IUnitOfWork.Execute`, sends email outside the transaction, then records the delivery outcome and `processed_at` in a second unit of work.
- Retry: transient failures are requeued; permanent errors and exhausted delivery limits go to `platform.notification.identity.dlq`.
- Compatibility: all four events are new; additive schema, no removed fields.

## 4. Gateway identity propagation (HTTP)

OpenResty Gateway is the only HTTP authentication boundary. It verifies the access token, reads the auth state, and forwards identity headers. Services MUST NOT verify JWT or read the Redis auth state.

| Header | Value | Notes |
|---|---|---|
| `X-User-Id` | account UUID | required on authenticated requests |
| `X-User-Roles` | standard base64 JSON array | full roles array; `branchId` is present for STAFF/MANAGER |
| `X-User-Token` | raw ES256 access token | only for logout and `x-littlecafe-jwt` forwarding; never log |
| `X-Gateway-Auth` | gateway internal token | shared secret; reject identity headers without it |

Router usage:

```go
protected := api.Group("")
protected.Use(auth.Handle())

optional := api.Group("")
optional.Use(auth.OptionalHandle())
```

Handler usage:

```go
func (h *Handler) GetChild(c *gin.Context) error {
    guardianID, err := contextutils.GetUserId(c)
    if err != nil {
        return err
    }

    roles, err := contextutils.GetRoles(c)
    if err != nil {
        return err
    }
    if !contextutils.HasRole(roles, roleslug.Guardian) {
        return apperror.ErrForbidden()
    }

    // Branch is request-scoped, set by BranchAuthorize/SetBranchScope.
    branchID, ok := contextutils.GetBranchId(c)
    _ = branchID
    _ = ok

    // Only when calling Identity gRPC on behalf of the user.
    token, err := contextutils.GetAccessToken(c)
    if err != nil {
        return err
    }
    ctx := grpcx.ContextWithAppJWT(c.Request.Context(), token)
    _ = ctx
    return nil
}
```

Rules:

- Do not read `X-User-*` headers directly in handlers; always use `contextutils`.
- Do not add HTTP JWT verification; only the Commerce gRPC server validates JWTs.
- Do not forward `X-User-*` as gRPC metadata; forward only the user JWT via `grpcx.ContextWithAppJWT`.
- `CtxEmail` is empty in HTTP requests; resolve contact data through Identity gRPC.
- Public routes must not act on identity headers; the gateway strips all client-supplied `X-User-*` headers.
- Optional routes: an absent token is anonymous; the gateway rejects an invalid token with 401 before the request reaches the service.
- Missing/invalid trusted headers at the service return 401 as defense-in-depth.
- Local development runs the same gateway topology through `make docker-dev-up`; there is no service-side JWT fallback.

## 5. Internal HTTP

The only internal HTTP endpoint is the gateway auth-state lookup:

- `GET /api/v1/internal/identity/auth-state/{accountId}`
- Caller: OpenResty Gateway only.
- Response: `{"accountId":"...","ver":5,"version":5,"status":"ACTIVE"}`; `404` when the account is gone, `503` when the DB is unavailable.
- It is an edge cache-miss path, not a service-to-service contract. Sibling Commerce modules still use the in-process `contract.AccountReader` and `contract.BranchReader`.

## 6. Compatibility and rollout

- Proto: all methods and messages are new; no field numbers changed or reserved.
- Events: new routing keys and one new queue; consumers can deploy before producers because the queue is empty until Identity emits.
- Rollout: deploy Commerce/Identity with the gRPC service and outbox producers, then Platform/Notification with the consumer. Email can stay disabled (`EMAIL_ENABLED=false`) and notifications become `SKIPPED`.
- Fallback: if Platform contact lookup fails, the notification row stays retryable; no email is silently dropped.

## 7. Test evidence

- `go test ./services/commerce/internal/modules/identity/presentation/grpc/...`: pass.
- `go test ./services/platform/internal/modules/notification/...`: pass.
- Integration tests with `TEST_DATABASE_DSN`: identity persistence + gRPC child read, Platform notification repos, all pass.
- `make check` with `TEST_DATABASE_DSN`: pass, coverage 80.3%.

## 8. Sync checklist

- [x] Every RPC in the canonical proto appears above (count: 8)
- [x] Every message field and enum value compared with the canonical proto (count: 15 messages, 13 enum values)
- [x] Every error status/deadline compared with implementation (count: 6 status classes, 2 deadline configs)
- [x] Every event/routing key/queue/producer-consumer pair compared (count: 4 events, 1 queue)
- [x] Gateway identity headers + middleware usage documented (count: 4 headers)
- [x] Internal auth-state endpoint documented as edge-only (count: 1 endpoint)
- [x] No service-to-service HTTP introduced
- [x] Every claimed test evidence was run and recorded (count: 4 commands)
