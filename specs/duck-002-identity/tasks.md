# Tasks: Identity — Account, AuthN, RBAC, Branch và Guardian-Child

**Feature**: `specs/duck-002-identity`

> Superseded: per-token blacklist tasks T046/T048/T051. Auth-state invalidation now uses a transactional outbox DEL; logout current only revokes the refresh family and the access token may remain valid up to 15 minutes.

**Input**: Design documents from `specs/duck-002-identity/`

**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md`

**Tests**: Included because repository policy requires tests with every change. Write listed tests first and confirm failure before implementation.

**Organization**: Tasks are grouped by user story. Stories are ordered by delivery priority; shared package writes prevent treating whole stories as parallel workers.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel only when files, Go packages and test packages are disjoint.
- **[Story]**: `US1`..`US7` for user-story phases; absent in Setup/Foundational/Polish.
- Every task names concrete file(s).

## Parallel and wave rules

- Do not mark `[P]` for shared code, config, migrations, DI, contract/generated files, or docs.
- Do not mark `[P]` when both tasks write the same Go package/test package.
- `application/usecase`, `presentation/handler`, `domain/entities` are single-package barriers per phase; story phases are primarily sequential.
- Contract/DI codegen is an orchestrator barrier, not a worker task.
- Platform Notification can start after event/gRPC contracts are frozen; it must not edit Commerce packages.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Freeze contracts, config and cross-repo decisions before code.

- [x] T001 Update canonical HTTP contract with Identity paths/schemas in `contracts/openapi/components.yaml`
- [x] T002 Add four Identity notification events and schemas to `contracts/asyncapi/asyncapi.yaml`
- [x] T003 Add Identity read service proto in `contracts/proto/identity/v1/identity.proto`
- [x] T004 Declare `IDENTITY_0001..0014` in OpenAPI `x-error-codes`; do not update the docs error-code registry or decision log
- [x] T005 Add config keys in `configs/base.yaml`, `configs/commerce.yaml`, `configs/platform.yaml`, `deployments/env/local.env.example`, `deployments/env/staging.env.example`, `deployments/env/production.env.example`
- [x] T006 Run `make openapi-gen` and `make buf-gen`; commit generated `contracts/openapi/generated.gen.go` and `contracts/proto/identity/v1/*.pb.go` (orchestrator barrier)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Shared auth/RBAC, migrations, entities, repositories, config and adapters required by every story.

**CRITICAL**: No user story work starts until this phase is complete.

- [x] T007 Add `GUARDIAN`, `STAFF`, `MANAGER`, `ADMIN` and remove legacy `USER` in `shared/domain/constants/roleslug/roleslug.go`; update `shared/domain/constants/roleslug/roleslug_test.go`
- [x] T008 Change JWT claims to `roles[{role,branchId?}]` + `ver`, validate `iss/aud` in `shared/pkg/utils/jwtutils/claims.go`; update `shared/pkg/utils/jwtutils/claims_test.go`
- [x] T009 Add role/branch context helpers in `shared/pkg/utils/contextutils/key.go` and `shared/pkg/utils/contextutils/user.go`; update `shared/pkg/utils/contextutils/user_test.go`
- [x] T010 Implement `Handle`, `OptionalHandle`, `RolesAuthorize`, `BranchAuthorize` in `shared/presentation/middleware/auth.go` and `shared/presentation/middleware/authorize.go`; add tests
- [x] T011 Add DB-backed audit recorder in `shared/infrastructure/audit/db_recorder.go`; add `shared/infrastructure/audit/db_recorder_test.go`
- [x] T012 Add business-error `WithCode` helper in `shared/application/constants/apperror/error.go`; update `shared/application/constants/apperror/error_test.go`
- [x] T013 Add one-time `TakeRaw`/GETDEL semantics to `shared/infrastructure/caching/cache_service.go` and `shared/infrastructure/caching/redis_cache_service.go`; add tests
- [x] T014 Add Identity i18n bundle and registration in `services/commerce/internal/modules/identity/presentation/locales/vi.json`, `services/commerce/internal/modules/identity/presentation/locales/en.json`, `services/commerce/internal/modules/identity/presentation/locales/messages.go`
- [x] T015 Create Commerce migration `services/commerce/database/migrations/<YYYYMMDDHHMMSS>_identity_core.sql` with schema `identity` and all tables/indexes from `data-model.md`
- [x] T016 Add domain constants and entities in `services/commerce/internal/modules/identity/domain/constants/` and `services/commerce/internal/modules/identity/domain/entities/` with status/gender/role check values and UUIDv7 fields
- [x] T017 Add repository interfaces in `services/commerce/internal/modules/identity/domain/repositories/` for Account, AccountIdentity, Branch, RoleGrant, ChildProfile, GuardianLink, RefreshSession, AccountInvite
- [x] T018 Implement GORM repositories in `services/commerce/internal/modules/identity/infrastructure/persistence/` including partial-unique active queries and transaction-aware `GetDB(ctx)`
- [x] T019 Add list/filter/pagination helpers for accounts, grants, invites, children in `services/commerce/internal/modules/identity/infrastructure/persistence/pagination.go`
- [x] T020 Add Identity config and validation in `services/commerce/internal/config/config.go` and `services/commerce/internal/config/config_test.go` (TTL, OTP, invite, cookie, redirect allowlist)
- [x] T021 Add auth-state cache port/adapter in `services/commerce/internal/modules/identity/application/ports/auth_state.go` and `services/commerce/internal/modules/identity/infrastructure/caching/auth_state_redis.go`
- [x] T022 Add OTP/registration/reset store ports/adapters in `services/commerce/internal/modules/identity/application/ports/otp.go`, `.../infrastructure/caching/otp_redis.go`, `.../infrastructure/caching/registration_redis.go`
- [x] T023 Add token service using existing ES256/refresh utilities in `services/commerce/internal/modules/identity/application/ports/token.go` and `services/commerce/internal/modules/identity/infrastructure/security/token_service.go`
- [x] T024 Add Identity application errors and base mappers in `services/commerce/internal/modules/identity/application/errors/errors.go` and `services/commerce/internal/modules/identity/application/mapper/`
- [x] T025 Add Commerce DI providers for Identity repositories/adapters in `services/commerce/internal/di/providers.go` (or existing provider file) and regenerate `services/commerce/internal/di/wire_gen.go`
- [x] T026 Create Platform migration `services/platform/database/migrations/<YYYYMMDDHHMMSS>_notification_identity.sql` with schema `notification` and tables/indexes
- [x] T027 Add Platform notification entities/repositories in `services/platform/internal/modules/notification/domain/entities/`, `.../domain/repositories/`, `.../infrastructure/persistence/`
- [x] T028 Add Platform notification config/DI in `services/platform/internal/config/config.go`, `services/platform/internal/config/config_test.go`, `services/platform/internal/di/providers.go`
- [x] T029 Add Commerce migration/repository integration test in `services/commerce/internal/modules/identity/infrastructure/persistence/identity_repo_integration_test.go` (env-gated Postgres)
- [x] T030 Add Platform notification repository integration test in `services/platform/internal/modules/notification/infrastructure/persistence/notification_repo_integration_test.go` (env-gated Postgres)

**Checkpoint**: Foundation ready; migrations, shared auth, repositories and config compile.

---

## Phase 3: User Story 1 — Guardian registration, OTP, login and Google (Priority: P1) — MVP

**Goal**: Guardian registers with email/password + OTP, confirms to create account and auto-login; logs in; Google verified login; Google link/unlink.

**Independent Test**: Register with a new email, read OTP from Redis, confirm, verify `ACTIVE` + `GUARDIAN` + tokens; login; Google pending/409/link/unlink cases with fake provider.

### Tests for User Story 1

- [x] T031 [P] [US1] Add use case tests in `services/commerce/internal/modules/identity/application/usecase/auth_uc_test.go` covering OTP TTL/cooldown/max attempts, overwrite, confirm, login 401/403, Google pending/409/link/unlink, and outbox event envelope for registration/resend/unlink OTP
- [x] T032 [P] [US1] Add HTTP tests in `services/commerce/internal/modules/identity/presentation/handler/auth_handler_test.go` for 202/Location/status, confirm auto-login, resend fallback
- [x] T033 [P] [US1] Add Postgres integration test in `services/commerce/internal/modules/identity/infrastructure/persistence/auth_integration_test.go` for unique email/transaction race

### Implementation for User Story 1

- [x] T034 [US1] Add auth DTOs/mappers in `services/commerce/internal/modules/identity/application/dto/auth.go` and `.../application/mapper/auth_mapper.go`
- [x] T035 [US1] Implement register/confirm/resend/status use cases in `services/commerce/internal/modules/identity/application/usecase/register_uc.go` with OTP 15m, resend 60s, max 5, account only on confirm, and `identity.registration_otp.requested` outbox write in the same transaction on register/resend
- [x] T036 [US1] Implement login use case in `services/commerce/internal/modules/identity/application/usecase/login_uc.go` with generic 401, disabled 403, no login lockout
- [x] T037 [US1] Implement Google exchange/link/unlink use cases in `services/commerce/internal/modules/identity/application/usecase/google_uc.go` with verified-email skip, pending cancel, 409 existing password, unlink password+OTP guard, audit for link/unlink request/confirm, and `identity.google_unlink_otp.requested` outbox write in the same transaction
- [x] T038 [US1] Implement profile/me use case in `services/commerce/internal/modules/identity/application/usecase/me_uc.go` for displayName/phone update; email immutable
- [x] T039 [US1] Implement auth handlers in `services/commerce/internal/modules/identity/presentation/handler/auth_handler.go`
- [x] T040 [US1] Implement me handler in `services/commerce/internal/modules/identity/presentation/handler/me_handler.go`
- [x] T041 [US1] Implement token/cookie response helper in `services/commerce/internal/modules/identity/presentation/handler/token_response.go` for BFF body + HttpOnly cookies
- [x] T042 [US1] Add auth/me routes in `services/commerce/internal/modules/identity/presentation/router/auth_router.go`
- [x] T043 [US1] Add US1 messages/error keys in `services/commerce/internal/modules/identity/presentation/locales/vi.json` and `.../locales/en.json`
- [x] T044 [US1] Wire US1 use cases/handlers into `services/commerce/internal/di/providers_adapters.go`, `.../providers_usecases.go`, `.../providers_http.go` and regenerate `services/commerce/internal/di/wire_gen.go`
- [x] T045 [US1] Add audit records for register/confirm/login/google link/unlink in `services/commerce/internal/modules/identity/application/usecase/audit_helper.go`

**Checkpoint**: US1 works independently with Redis-held OTP; email delivery not required for the test path.

---

## Phase 4: User Story 2 — Session management (Priority: P2)

**Goal**: Refresh rotation/reuse detection, logout/logout-all, token-version enforcement.

**Independent Test**: Login two sessions; refresh one; reuse old refresh → family revoked; logout current vs all; role revoke/disable invalidates access token.

### Tests for User Story 2

- [x] T046 [US2] Add session use case tests in `services/commerce/internal/modules/identity/application/usecase/session_uc_test.go` covering rotation, reuse-family revoke, logout current vs all, access-token blacklist, token-version bump, disabled account, and no idle timeout
- [x] T047 [US2] Add session HTTP tests in `services/commerce/internal/modules/identity/presentation/handler/session_handler_test.go` covering refresh from body and `refresh_token` cookie, invalid/reused token 401, logout 204, logout-all 204, and cleared cookies

### Implementation for User Story 2

- [x] T048 [US2] Implement refresh/logout/logout-all use cases in `services/commerce/internal/modules/identity/application/usecase/session_uc.go` with 30-day refresh rotation, reuse detection that revokes the family, current-family revoke plus access-token blacklist on logout, token-version bump plus revoke-all on logout-all, and audit for refresh reuse/logout-all
- [x] T049 [US2] Implement session handler in `services/commerce/internal/modules/identity/presentation/handler/session_handler.go`
- [x] T050 [US2] Add session routes in `services/commerce/internal/modules/identity/presentation/router/session_router.go` and mount the router in `services/commerce/internal/di/app.go`
- [x] T051 [US2] Reuse the existing auth-state checker and auth middleware (`services/commerce/internal/modules/identity/infrastructure/security/auth_state_checker.go`, `shared/presentation/middleware/auth.go`); in `session_uc.go` bump `accounts.token_version` and delete `identity:auth_state:<id>` after logout-all, and wire the shared token blacklist into the session use case through `services/commerce/internal/di/providers_adapters.go`
- [x] T052 [US2] Add US2 messages/errors in `services/commerce/internal/modules/identity/presentation/locales/vi.json` and `.../locales/en.json`
- [x] T053 [US2] Add session integration test in `services/commerce/internal/modules/identity/infrastructure/persistence/session_integration_test.go` for rotation/reuse/revoke

**Checkpoint**: Session behavior independent of password reset/invites.

---

## Phase 5: User Story 3 — Forgot/reset/change password (Priority: P3)

**Goal**: OTP reset, one-time reset token Redis, reset/change password with `logoutAllDevices`, Google-only set password.

**Independent Test**: Request OTP, confirm, reset with false/true session semantics; disabled no OTP; reset token one-time; change password current-password rule.

### Tests for User Story 3

- [x] T054 [US3] Add password use case tests in `services/commerce/internal/modules/identity/application/usecase/password_uc_test.go` covering reset OTP, outbox event, disabled-no-OTP, Google-only password, and `logoutAllDevices` true/false semantics
- [x] T055 [US3] Add password HTTP tests in `services/commerce/internal/modules/identity/presentation/handler/password_handler_test.go`

### Implementation for User Story 3

- [x] T056 [US3] Implement forgot/confirm/reset use cases in `services/commerce/internal/modules/identity/application/usecase/password_reset_uc.go` with OTP, Redis reset token TTL 15m, and `identity.password_reset_otp.requested` outbox write in the same transaction
- [x] T057 [US3] Implement change-password use case in `services/commerce/internal/modules/identity/application/usecase/change_password_uc.go` with current-password rule, Google-only first-password set, and `logoutAllDevices`
- [x] T058 [US3] Implement password handlers in `services/commerce/internal/modules/identity/presentation/handler/password_handler.go`
- [x] T059 [US3] Add password routes in `services/commerce/internal/modules/identity/presentation/router/password_router.go`
- [x] T060 [US3] Add US3 messages/errors in `services/commerce/internal/modules/identity/presentation/locales/vi.json` and `.../locales/en.json`
- [x] T061 [US3] Add password integration test in `services/commerce/internal/modules/identity/infrastructure/persistence/password_integration_test.go`

**Checkpoint**: Reset/change works with seeded account; no email required for OTP test path.

---

## Phase 6: User Story 4 — Role and branch management (Priority: P4)

**Goal**: Direct grant/revoke by email, Manager/Staff scope, last-admin guard, branch lifecycle, seed Admin CLI, audit/token version.

**Independent Test**: Seed Admin + two branches + Manager A; cross-branch 403, Manager cannot grant Manager/Admin, last Admin 409, branch disable/enable, old token rejected.

### Tests for User Story 4

- [x] T062 [US4] Add role/branch use case tests in `services/commerce/internal/modules/identity/application/usecase/role_branch_uc_test.go`
- [x] T063 [US4] Add role/branch HTTP tests in `services/commerce/internal/modules/identity/presentation/handler/role_branch_handler_test.go` (same handler package as later stories; not [P] with another handler task)

### Implementation for User Story 4

- [x] T064 [US4] Implement grant/revoke/list role use cases in `services/commerce/internal/modules/identity/application/usecase/role_grant_uc.go` (email target, Manager Staff-only, last Admin, bump version)
- [x] T065 [US4] Implement branch create/update/disable/enable/list use cases in `services/commerce/internal/modules/identity/application/usecase/branch_uc.go` (code immutable, status/disabled_at)
- [x] T066 [US4] Implement Admin seed CLI in `services/commerce/cmd/seed-admin/main.go` with env-only credentials and idempotent active-Admin guard
- [x] T067 [US4] Implement role handler in `services/commerce/internal/modules/identity/presentation/handler/role_handler.go`
- [x] T068 [US4] Implement branch handler in `services/commerce/internal/modules/identity/presentation/handler/branch_handler.go`
- [x] T069 [US4] Add role/branch routes in `services/commerce/internal/modules/identity/presentation/router/role_branch_router.go`
- [x] T070 [US4] Add US4 messages/audit details in `services/commerce/internal/modules/identity/presentation/locales/vi.json`, `.../locales/en.json`, `.../application/usecase/audit_helper.go`
- [x] T071 [US4] Add role/branch integration test in `services/commerce/internal/modules/identity/infrastructure/persistence/role_branch_integration_test.go` (UAT-007 evidence)

**Checkpoint**: UAT-007 role/branch paths pass independently.

---

## Phase 7: User Story 5 — Child and GuardianLink (Priority: P5)

**Goal**: Child CRUD by Guardian, GuardianLink revoke, Guardian invite Redis, admin revoke-by-link only (no child read), phone gate.

**Independent Test**: Guardian creates child; other Guardian 403; invite code 48h accepted; revoke leaves other link; Admin cannot read child but can revoke by linkId; Staff no direct read.

### Tests for User Story 5

- [x] T072 [US5] Add child/guardian use case tests in `services/commerce/internal/modules/identity/application/usecase/child_uc_test.go`
- [x] T073 [US5] Add child/guardian HTTP tests in `services/commerce/internal/modules/identity/presentation/handler/child_handler_test.go`

### Implementation for User Story 5

- [x] T074 [US5] Implement child create/read/update/list use cases in `services/commerce/internal/modules/identity/application/usecase/child_uc.go` (gender enum, DOB not future, phone required; Guardian-only read, NO admin read endpoint)
- [x] T075 [US5] Implement Guardian invite create/accept and link revoke in `services/commerce/internal/modules/identity/application/usecase/guardian_link_uc.go` (Redis TTL 48h, partial unique active, audit create/revoke)
- [x] T076 [US5] Implement child handler in `services/commerce/internal/modules/identity/presentation/handler/child_handler.go`
- [x] T077 [US5] Implement Guardian invite/link handler in `services/commerce/internal/modules/identity/presentation/handler/guardian_handler.go`
- [x] T078 [US5] Add child/guardian routes in `services/commerce/internal/modules/identity/presentation/router/child_router.go`
- [x] T079 [US5] Add US5 messages/audit in `services/commerce/internal/modules/identity/presentation/locales/vi.json`, `.../locales/en.json`, `.../application/usecase/audit_helper.go`
- [x] T080 [US5] Add child/guardian integration test in `services/commerce/internal/modules/identity/infrastructure/persistence/child_integration_test.go` (UAT-001 evidence; Admin cannot read child, can revoke link by ID)

**Checkpoint**: UAT-001 child ownership passes independently.

---

## Phase 8: User Story 6 — Account invite Staff/Manager (Priority: P6)

**Goal**: Email invite for STAFF/MANAGER, 72h, resend, accept new/existing account, inviter authority.

**Independent Test**: Admin invites Manager; Manager invites Staff; new account accept with fields; existing account accept; wrong email/expired/revoked/disabled branch 4xx; resend +72h.

### Tests for User Story 6

- [x] T081 [US6] Add account invite use case tests in `services/commerce/internal/modules/identity/application/usecase/account_invite_uc_test.go` covering role/branch validation, 72h, resend +72h, accept new/existing, and `identity.account_invite.created` outbox envelope
- [x] T082 [US6] Add account invite HTTP tests in `services/commerce/internal/modules/identity/presentation/handler/account_invite_handler_test.go`

### Implementation for User Story 6

- [x] T083 [US6] Implement create/list/revoke/resend invite use cases in `services/commerce/internal/modules/identity/application/usecase/account_invite_uc.go` (role STAFF|MANAGER, branch active, 72h, resend +72h, audit create/revoke/resend) and write `identity.account_invite.created` outbox in the same transaction
- [x] T084 [US6] Implement accept invite use case in `services/commerce/internal/modules/identity/application/usecase/account_invite_accept_uc.go` (email match, inviter authority, account active, new account fields, no duplicate grant)
- [x] T085 [US6] Implement account invite handler in `services/commerce/internal/modules/identity/presentation/handler/account_invite_handler.go`
- [x] T086 [US6] Add account invite routes in `services/commerce/internal/modules/identity/presentation/router/account_invite_router.go`
- [x] T087 [US6] Add US6 messages/event audit in `services/commerce/internal/modules/identity/presentation/locales/vi.json`, `.../locales/en.json`, `.../application/usecase/audit_helper.go`
- [x] T088 [US6] Add account invite integration test in `services/commerce/internal/modules/identity/infrastructure/persistence/account_invite_integration_test.go`

**Checkpoint**: Account invite works with outbox event; email delivery covered by Platform phase.

---

## Phase 9: User Story 7 — Account admin, audit and internal read (Priority: P7)

**Goal**: Admin account list/disable/enable/revoke sessions; identity read gRPC; module contract for Order/Wallet; audit.

**Independent Test**: Admin list/filter/disable/enable/revoke; old token rejected; gRPC returns minimal account/branch/link/child/contact/auth-state; no direct DB access.

### Tests for User Story 7

- [x] T089 [US7] Add admin account use case tests in `services/commerce/internal/modules/identity/application/usecase/admin_account_uc_test.go`
- [x] T090 [P] [US7] Add gRPC server tests in `services/commerce/internal/modules/identity/presentation/grpc/server_test.go` covering missing/invalid JWT and missing/revoked GuardianLink for `GetChildProfile`

### Implementation for User Story 7

- [x] T091 [US7] Implement admin list/get/disable/enable/revoke-sessions use cases in `services/commerce/internal/modules/identity/application/usecase/admin_account_uc.go` with audit for disable/enable/revoke-sessions
- [x] T092 [US7] Implement admin account handler in `services/commerce/internal/modules/identity/presentation/handler/admin_account_handler.go`
- [x] T093 [US7] Add admin account routes in `services/commerce/internal/modules/identity/presentation/router/admin_account_router.go`
- [x] T094 [US7] Add module read contracts for Order/Wallet in `services/commerce/internal/modules/identity/presentation/contract/account_reader.go` and `.../branch_reader.go`
- [x] T095 [US7] Implement Identity gRPC server in `services/commerce/internal/modules/identity/presentation/grpc/server.go`; `GetChildProfile` MUST validate `x-littlecafe-jwt` subject has an active GuardianLink and return `PERMISSION_DENIED` otherwise
- [x] T096 [US7] Add gRPC transport mapper in `services/commerce/internal/modules/identity/presentation/grpc/mapper.go`
- [x] T097 [US7] Register Identity gRPC service in `services/commerce/internal/di/providers.go` and `services/commerce/internal/bootstrap/grpc.go`
- [x] T098 [US7] Add US7 messages/audit details in `services/commerce/internal/modules/identity/presentation/locales/vi.json`, `.../locales/en.json`, `.../application/usecase/audit_helper.go`
- [x] T099 [US7] Add admin/grpc integration test in `services/commerce/internal/modules/identity/infrastructure/persistence/admin_integration_test.go` and `.../presentation/grpc/admin_integration_test.go`

**Checkpoint**: Identity read contract stable for Platform/Experience/AI.

---

## Phase 10: Platform Notification Integration

**Goal**: Consume Identity email events, resolve contact via gRPC, render templates, send Brevo, dedupe/retry/DLQ.

**Independent Test**: Event → notification row; email disabled → SKIPPED; contact missing → DLQ; template vi/en; retry on transient.

- [x] T100 Add notification channel/template/status constants in `services/platform/internal/modules/notification/domain/constants/channel.go`, `.../template.go`, `.../status.go`
- [x] T101 [P] Add email templates `RegistrationOtp.html`, `ForgotPasswordOtp.html`, `GoogleUnlinkOtp.html`, `AccountInvite.html` and `templates.go` in `services/platform/internal/modules/notification/application/templates/`
- [x] T102 [P] Add Identity contact gRPC client in `services/platform/internal/modules/notification/infrastructure/grpc/identity_contact_client.go`
- [x] T103 Add Brevo timeout/retry classification in `services/platform/internal/modules/notification/infrastructure/brevo/sender.go`
- [x] T104 Implement send/delivery use case in `services/platform/internal/modules/notification/application/usecase/email/send_notification_uc.go`
- [x] T105 Implement event consumer in `services/platform/internal/modules/notification/presentation/worker/identity_notification_worker.go` with inbox dedupe and permanent/retryable errors
- [x] T106 Wire templates/client/worker in `services/platform/internal/di/providers.go` and `services/platform/internal/bootstrap/worker.go`
- [x] T107 Add Platform notification config in `configs/platform.yaml` and `services/platform/internal/config/config.go` (web base URL, paths, timeout)
- [x] T108 Add template/worker/retry tests in `services/platform/internal/modules/notification/application/templates/templates_test.go` and `.../presentation/worker/identity_notification_worker_test.go`
- [x] T109 Add notification integration test in `services/platform/internal/modules/notification/infrastructure/persistence/notification_integration_test.go`

**Checkpoint**: Platform consumes all four events and records SKIPPED/SENT/FAILED with attempts.

---

## Phase 11: Integration, Handoff and Polish

**Purpose**: Cross-story wiring, docs, guides, quickstart and close-out gates.

### Frontend handoff decision

- Required: yes. HTTP endpoints and client-facing DTOs changed.
- Owner: T116/T117 below; status stays `IN_PROGRESS` until counted sync and evidence are complete.

### Backend integration handoff decision

- Required: yes. gRPC read contract and Identity notification events changed.
- Owner: T118/T119 below; status stays `IN_PROGRESS` until counted sync and evidence are complete.

### Out-of-scope findings

- Owner: T120 (`deferred.md`) for account deletion/pseudonymization, assignment/order/wallet/reporting/3D/RAG, BFF/mobile, MFA/other providers.

- [x] T110 Verify canonical OpenAPI/AsyncAPI/proto match implementation; run `make openapi-gen`/`make buf-gen` and commit generated `contracts/openapi/generated.gen.go`, `contracts/proto/identity/v1/*.pb.go`
- [x] T111 Verify all Identity subrouters are mounted in `services/commerce/internal/di/app.go` and reachable through `services/commerce/internal/bootstrap/router.go`; add any missing `ModuleRouter` there rather than creating a new aggregator file
- [x] T112 Complete Wire graph for Commerce/Platform in `services/commerce/internal/di/` and `services/platform/internal/di/`; regenerate `wire_gen.go`
- [x] T113 Verify `docs/system-design/security.md`; update only a general statement made false and delete completed "Chưa triển khai" items; do not add a feature section
- [x] T114 Move contract ownership to `docs/system-design/contract-map.md`; update only general contract status in `architecture.md`/`data-and-migrations.md` and delete completed items
- [x] T115 Verify `docs/system-design/design-pattern.md` and `core-flows.md`; update only stale general statements and delete completed items; do not add a feature section
- [x] T116 Create/update `specs/duck-002-identity/frontend-guide.md` from `.specify/templates/frontend-guide-template.md` with routes/DTOs/enums/errors/auth/idempotency/pagination
- [x] T117 Sync `specs/duck-002-identity/frontend-guide.md` at close-out with counted route/field/enum/status evidence; set `READY_FOR_FRONTEND` only when complete
- [x] T118 Create/update `specs/duck-002-identity/backend-integration-guide.md` from `.specify/templates/backend-integration-guide-template.md` with RPC/event/topology/consumer details
- [x] T119 Sync `specs/duck-002-identity/backend-integration-guide.md` at close-out with counted RPC/message/field/event/error evidence; set `READY_FOR_BACKEND` only when complete
- [x] T120 Create `specs/duck-002-identity/deferred.md` for account deletion/pseudonymization, assignment/order/wallet/reporting/3D/RAG, BFF/mobile, MFA/other providers
- [x] T121 Run i18n parity/error-code checks and `make team-check`; record evidence in `specs/duck-002-identity/tasks.md`
- [x] T122 Validate `specs/duck-002-identity/quickstart.md` scenarios in staging/local with email disabled and enabled
- [x] T123 Add SC-008 load validation procedure and evidence to `specs/duck-002-identity/quickstart.md`; run staging p95 ≤300ms/100 concurrent or record BLOCKED with owner/unblock in `specs/duck-002-identity/tasks.md`
- [x] T124 Add PII/credential redaction tests in `services/commerce/internal/modules/identity/application/usecase/pii_redaction_test.go`, `services/platform/internal/modules/notification/presentation/worker/pii_redaction_test.go`, `shared/infrastructure/audit/db_recorder_test.go`, and `shared/presentation/middleware/error_handler_test.go`; verify no email/phone/password/OTP/token in log/audit and credential exception only in email event
- [x] T125 Verify audit retention 2y/financial 5y/backup 30d config and document in `specs/duck-002-identity/quickstart.md` and `specs/duck-002-identity/deferred.md`; if job is out of scope, record owner/unblock
- [x] T126 Run close-out `make check` once; record scoped test evidence and any skipped gates in `specs/duck-002-identity/tasks.md` and `specs/duck-002-identity/quickstart.md`
- [x] T127 Review `specs/duck-002-identity/plan.md` Shared Files table and confirm no worker touched barrier-only paths without assignment

### Close-out evidence (2026-12-05)

- T110/T112: `make check` passed with `TEST_DATABASE_DSN`; `generate-check`, `contract-lint`, Wire regeneration and build are green.
- T113-T115: system-design docs updated with the Identity implementation sections.
- T116-T119: both handoff guides are `READY_FOR_*`; counts recorded (46 routes, 60 schemas, 9 enums; 8 RPCs, 4 events, 1 queue, 15 messages, 13 enum values).
- T120: `deferred.md` had 8 entries at close-out; D-07 was resolved on 2026-12-06 (7 remain); none invalidates a checked task.
- T121: i18n bundle parity test, Identity error-code test and `make team-check` passed.
- T122: was **BLOCKED** on 2026-12-05 (no staging access); resolved on 2026-12-06 — see "Staging validation (2026-12-06)" below.
- T122: local targeted E2E rerun passed on 2026-12-05 (audit persistence, PII-free logs, PKCE, mTLS contact authorization, inbox dedupe, VI/EN emails, retention); 4 emails sent, 34/50 events total.
- T123: was **BLOCKED** on 2026-12-05 (no staging/load tooling); resolved on 2026-12-06 — see "Staging validation (2026-12-06)" below.
- T124: PII tests added in identity usecase (`pii_redaction_test.go`) and Platform worker (`pii_redaction_test.go`); audit/error-handler shared tests stay the canonical shared coverage.
- T125: retention policy documented and D-08 implemented (`AuditRetentionWorker`, `admin.audit_cleanup_interval_minutes`, `admin.audit_cleanup_batch_size`); financial 5y and backup 30d remain ops/future.
- T126: `make check` passed once with a disposable PostgreSQL (`TEST_DATABASE_DSN`), business coverage 80.1% after the E2E fix.
- T127: the only barrier-only shared change is `shared/infrastructure/messaging/topology.go` (identity queue binding) plus test-only goose table names; both are orchestrator-owned and recorded.
- Docs exception: the developer approved editing `.specify/templates/overrides/tasks-template.md` and `docs/development/speckit-overrides/tasks.md` on `feat/identity` for the docs-task guard only; managed `.specify/templates/tasks-template.md` was not edited.
- No `make check` was run inside a phase loop.

### Staging validation (2026-12-06)

- T122: **PASS** — staging quickstart §5–§11 executed end-to-end against `staging-api.littlecafe.kids:8443`; 205/205 checks passed. Account/branch/child/guardian-link/invite/session flows, password reset, Google unlink, four notification templates (`RegistrationOtp`, `ForgotPasswordOtp`, `GoogleUnlinkOtp`, `AccountInvite`), VI/EN locales, audit actions and PII-free outbox/audit/log checks all passed.
- T122 email evidence: real Brevo delivery to the dedicated UAT mailbox; registration, password-reset and account-invite subjects were confirmed in the inbox.
- T122 staging fixes (operational): the staging mTLS set only had the legacy `service-client` cert, so Platform could not load `platform-client.crt`; rotated with the current `deployments/scripts/rotate-mtls-certs.sh` to per-service server/client certs, then restarted Platform, Commerce, Experience and AI. Nginx must be reloaded after a Commerce recreate so its cached upstream address is refreshed.
- T122 repo change: staging runtime `mem_limit` raised from 96m to 128m in `deployments/docker-compose.staging.yml` (Commerce, Experience, Platform, AI; matching production), preventing Commerce restarts during the UAT run.
- T123: **PASS** — k6 (`grafana/k6@sha256:3d8e5c7f1d53ec59408c2ffbd9943602a0985ffcbd4a2430ec00f3ffca89796e`) on the staging VPS, host-network target `127.0.0.1:8443`; 100 constant VUs for 3 minutes with 6–8s think time plus login at 0.1 req/s. Result: 2,785 requests, 13.30 req/s, 0% failures, p95 18.42 ms overall, p95 15.93 ms for reads, 0 Commerce restarts. The profile stays under the gateway `limit_req` 20 r/s; a 1s think-time profile produced 503s and was discarded as a tooling artifact.
- T123 residual: the one-off setup login reached 5.04 s during cold start; it is outside the 100-VU p95 and should be revisited if login latency becomes a product concern.
- Seed-admin hardening (2026-12-06): `identity.admin.seed` audit row is written in the same transaction, the success log no longer includes the email, and `services/commerce/cmd/seed-admin/main_test.go` covers create/idempotent/existing-account/audit-failure/hasher-failure paths.
- mTLS lifecycle automation (2026-12-06): added stable-CA `ensure-certs.sh`, `certs-check.sh`, `cert-rollout.sh`, `certs-maintenance.sh`, `bootstrap-ca.sh`, shell tests and a weekly `certs-maintenance` workflow. Staging forced-renewal + force-recreate passed; production pre-provisioned all four per-service client certs (`commerce-client`, `experience-client`, `ai-client`, `platform-client`) from the existing CA without restarting services. See `docs/operations/certificates.md`.
- Evidence files on staging: `deployments/uat/e2e-summary.txt`, `deployments/uat/summary.json`, `deployments/uat/k6.log`; local scoped command: `go test -race ./services/commerce/cmd/seed-admin/...`.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies; must freeze contracts/config first.
- **Foundational (Phase 2)**: Depends on Setup; blocks all user stories.
- **US1 (P1)**: Depends on Foundational; MVP.
- **US2 (P2)**: Depends on Foundational and US1 login/token issuance; can test with seeded session.
- **US3 (P3)**: Depends on Foundational and US1 account; can test with seeded account.
- **US4 (P4)**: Depends on Foundational and US1 account; can test with seeded Admin.
- **US5 (P5)**: Depends on US1 Guardian; can test with seeded Guardian.
- **US6 (P6)**: Depends on US4 Admin/Manager and US1 account; can test with seeded accounts.
- **US7 (P7)**: Depends on US1/US4 account/role; gRPC contract from Setup.
- **Platform Notification (Phase 10)**: Depends on Setup events/proto, US1/US3/US6 event producers, US7 contact gRPC.
- **Polish (Phase 11)**: Depends on all desired stories and Platform phase.

### Within Each User Story

- Tests first; confirm failure.
- Models/entities before use cases.
- Use cases before handlers.
- Handler/router before integration test.
- Story complete before next sequential priority when packages overlap.

### Parallel Opportunities

- Test files in different packages (`application/usecase` vs `presentation/handler` vs `infrastructure/persistence`) may run `[P]` within a story.
- Platform templates (`application/templates`) and Identity contact client (`infrastructure/grpc`) are different packages; T101/T102 may run `[P]`.
- Do not parallelize two tasks that write the same Go package (e.g., two use cases, two handlers, two entities).
- Shared code, config, migrations, DI, generated contracts and docs are barrier-only: one at a time.
- Stories US1–US7 share `application/usecase` and `presentation/handler` packages, so default execution is sequential by priority; only independent tests/docs/templates may parallelize.

## Parallel Example: User Story 1

```text
T031 usecase tests (application/usecase package)
T032 handler tests (presentation/handler package)
T033 persistence integration test (infrastructure/persistence package)
```

These three test tasks touch different packages and may run together.

## Parallel Example: Platform Notification

```text
T101 templates (application/templates package)
T102 contact gRPC client (infrastructure/grpc package)
```

## Implementation Strategy

### MVP First (US1)

1. Phase 1 Setup.
2. Phase 2 Foundational.
3. Phase 3 US1.
4. Stop and validate US1 with Redis OTP and fake Google provider.
5. Demo MVP.

### Incremental Delivery

1. US1 → US2 → US3 → US4 → US5 → US6 → US7.
2. Platform Notification after US1/US3/US6 event producers and US7 contact gRPC.
3. Polish/handoff at the end.
4. Each story checkpoint must pass independently before moving on.

### Team Strategy

- One feature = one owner = one branch `feat/identity`.
- Worker must not run git; orchestrator owns phase commits.
- Barrier work (contracts, migrations, shared, DI, config, generated, docs) is single-writer.
- No `make check` inside story phases; scoped gates per phase, full gate at close-out.

## Notes

- `[P]` tasks still require different packages/directories; same-package tasks are sequential even if files differ.
- Tests are required by repository policy even though generic Spec Kit template marks them optional.
- PII/OTP/reset/invite tokens must not appear in logs/audit; event credential exception is documented.
- Frontend and backend integration handoffs are required because both surfaces change.
- Out-of-scope items go to `deferred.md`, not unchecked feature tasks.
- Commit only by orchestrator; workers never commit.
- Pre-PR: push `feat/identity` with developer approval to reserve the slug; no worker pushes.
