# Backend Integration Guide - Identity

- Feature/spec: `specs/duck-002-identity/spec.md`
- Requirement/workflow: `littlecafe-docs/workflows/account-and-guardian-child.md` (WF-001)
- Handoff status: **READY_FOR_BACKEND**
- Canonical contracts: `contracts/proto/identity/v1/identity.proto`, `contracts/asyncapi/asyncapi.yaml`
- Counts: new RPCs **8** · changed **0** · removed **0** · events **4** · messages **15** · enum values **13** · consumer queues **1**

## 1. Consumers and transport

| Producer | Consumer | Transport | Contract | Sync/async | Boundary |
|---|---|---|---|---|---|
| Commerce/Identity | Experience, AI, Platform | gRPC mTLS | `contracts/proto/identity/v1/identity.proto` | sync | service-to-service |
| Commerce/Identity | Platform/Notification | RabbitMQ event | `contracts/asyncapi/asyncapi.yaml` | async | service-to-service |
| Commerce/Identity | Commerce/Order, Wallet | in-process contract | `presentation/contract/*.go` | sync | module-to-module |

No internal HTTP is used between services.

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
- mTLS is mandatory in shared environments; each service presents its own `<service>-client.crt/.key` + `ca.crt` through `GRPC_CLIENT_TLS_CA_FILE`, `GRPC_CLIENT_TLS_CERT_FILE`, `GRPC_CLIENT_TLS_KEY_FILE`, `GRPC_CLIENT_TLS_SERVER_NAME`. Server credentials stay on `GRPC_TLS_*`. Local development may use plaintext when `GRPC_MTLS_REQUIRED=false` and `SERVER_ENV=development`; the client sends `x-littlecafe-service` and the server accepts it only in that mode.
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

## 4. Internal HTTP

N/A. Sibling Commerce modules use the in-process `contract.AccountReader` and `contract.BranchReader`; no HTTP call is added.

## 5. Compatibility and rollout

- Proto: all methods and messages are new; no field numbers changed or reserved.
- Events: new routing keys and one new queue; consumers can deploy before producers because the queue is empty until Identity emits.
- Rollout: deploy Commerce/Identity with the gRPC service and outbox producers, then Platform/Notification with the consumer. Email can stay disabled (`EMAIL_ENABLED=false`) and notifications become `SKIPPED`.
- Fallback: if Platform contact lookup fails, the notification row stays retryable; no email is silently dropped.

## 6. Test evidence

- `go test ./services/commerce/internal/modules/identity/presentation/grpc/...`: pass.
- `go test ./services/platform/internal/modules/notification/...`: pass.
- Integration tests with `TEST_DATABASE_DSN`: identity persistence + gRPC child read, Platform notification repos, all pass.
- `make check` with `TEST_DATABASE_DSN`: pass, coverage 80.3%.

## 7. Sync checklist

- [x] Every RPC in the canonical proto appears above (count: 8)
- [x] Every message field and enum value compared with the canonical proto (count: 15 messages, 13 enum values)
- [x] Every error status/deadline compared with implementation (count: 6 status classes, 2 deadline configs)
- [x] Every event/routing key/queue/producer-consumer pair compared (count: 4 events, 1 queue)
- [x] Every claimed test evidence was run and recorded (count: 4 commands)
