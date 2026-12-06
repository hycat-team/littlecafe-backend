---
description: "Task list for drink ordering (WF-002)"
---

# Tasks: Đặt đồ uống (Drink ordering)

**Input**: Design documents from `specs/mavil-001-drink-ordering/`

**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Required by `AGENTS.md` (write tests with the change). Tests are written
before implementation and must fail first.

**Organization**: Tasks grouped by user story so each story can be implemented and
tested independently. `[P]` only when files, package/directory and dependencies
are disjoint.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, different package/directory, no
  incomplete dependency)
- **[Story]**: US1 / US2 / US3
- Every task names concrete file paths.

## Parallel and wave rules

- `[P]` means different files, no dependency, and **different package/directory**.
- Every task must name the concrete file(s) it creates or edits. A task with no concrete path cannot be marked `[P]`.
- Do not mark `[P]` for shared code, config, migrations, DI, contract/generated files, or docs.
- Do not mark two tasks `[P]` when they write the same Go package or test package.
- `application/usecase`, `presentation/handler`, `domain/entities` are single-package barriers per phase; story phases are primarily sequential.
- Contract/DI codegen is an orchestrator barrier, not a worker task.
- Service boundaries: no cross-service imports or another service's database.
- Platform consumers start after the event/gRPC contracts are frozen and must not edit Commerce packages.

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Contract, error registry and package skeleton.

- [x] T001 Add Order paths/schemas/components to canonical contract in `contracts/openapi/components.yaml` (operations and schemas from `specs/mavil-001-drink-ordering/contracts/order-api.md`)
- [x] T002 Declare business error codes `ORDER_*` in OpenAPI `x-error-codes` on the owning operations before they are used in code
- [x] T003 Run `make openapi-gen` to regenerate `contracts/openapi/generated.gen.go` and confirm the generated diff matches the contract
- [x] T004 Create order module package skeleton under `services/commerce/internal/modules/order/{domain,application,infrastructure,presentation}` with package doc comments matching `plan.md`
- [x] T005 [P] Add `specs/mavil-001-drink-ordering/frontend-guide.md` from `.specify/templates/frontend-guide-template.md` with `DRAFT` status and the operation list from `contracts/order-api.md`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Domain model, ports, migration and persistence used by all stories.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete.

- [x] T006 [P] Create order enums/constants in `services/commerce/internal/modules/order/domain/constants/order_status.go` and `service_mode.go` (`PENDING_PAYMENT`, `PAID`, `PREPARING`, `SERVED`, `COMPLETED`, `CANCELLED`, `REFUNDED`; `TABLE_SERVICE`, `COUNTER_COLLECTION`, `PRE_ORDER`, `WALK_IN`)
- [x] T007 Create entities in `services/commerce/internal/modules/order/domain/entities/order.go` and `order_line.go` with fields/constraints from `data-model.md`, including `account_id` nullable for walk-in
- [x] T008 Create repository interfaces in `services/commerce/internal/modules/order/domain/repositories/order_repository.go` (`GetByID`, `GetByIDs`, `List`, `Create`, `Update`, `UpdateStatus`, `GetLines`, `CreateLines`) using the `Get` prefix
- [x] T009 Create application ports in `services/commerce/internal/modules/order/application/ports/`: `menu_reader.go`, `payment.go`, `refund.go`, `assignment.go`; interfaces only, no provider implementation
- [x] T010 Rebase `main`, then create one Goose migration with `make migrate-create svc=commerce name=create_orders`; implement `orders` and `order_lines` DDL, indexes/check constraints from `data-model.md` in `services/commerce/database/migrations/YYYYMMDDHHMMSS_create_orders.sql`; verify up/down on an empty DB
- [x] T011 [P] Implement GORM repositories in `services/commerce/internal/modules/order/infrastructure/persistence/order_repository_impl.go` and `order_line_repository_impl.go`, using `GetDB(ctx)`/transaction context and returning empty slices (not nil)
- [x] T012 [P] Create request/response DTOs in `services/commerce/internal/modules/order/application/dto/order.go` for non-OpenAPI shapes (internal contract payloads, if any); HTTP DTOs come from generated OpenAPI types
- [x] T013 Create mappers in `services/commerce/internal/modules/order/application/mapper/order_mapper.go` for entity ↔ contract/read-model conversion; do not put mappers in use case files
- [x] T014 [P] Create domain/application error helpers in `services/commerce/internal/modules/order/application/errors/order_errors.go` using `apperror` and registered `ORDER_*` codes only
- [x] T015 Add unit tests for enums/entities/repository filters in `services/commerce/internal/modules/order/domain/constants/*_test.go` and `domain/entities/*_test.go`

**Checkpoint**: Domain, ports, migration and persistence ready.

---

## Phase 3: User Story 1 - Guardian đặt và theo dõi đơn (Priority: P1) 🎯 MVP

**Goal**: Guardian tạo order, xem order của mình, hủy trước prep và nhận hoàn tiền
theo contract ngoài.

**Independent Test**: Guardian tạo order từ menu published (contract stub), thấy
price snapshot, gửi lại cùng idempotency key thấy replay, hủy trước prep thấy
order `CANCELLED` + refund request; không cần Staff thao tác.

### Tests for User Story 1 (write first, must fail) ⚠️

- [x] T016 [US1] Unit test create order/price snapshot/idempotent replay in `services/commerce/internal/modules/order/application/usecase/create_order_test.go`
- [x] T017 [US1] Unit test cancel eligibility and refund request in `services/commerce/internal/modules/order/application/usecase/cancel_order_test.go`
- [x] T018 [US1] Unit test get/list order ownership and cursor shape in `services/commerce/internal/modules/order/application/usecase/get_order_test.go` and `list_orders_test.go`
- [x] T019 [US1] Handler/contract test for create/get/list/cancel envelopes and status codes in `services/commerce/internal/modules/order/presentation/handler/order_us1_handler_test.go`

### Implementation for User Story 1

- [x] T020 [US1] Implement create order use case in `services/commerce/internal/modules/order/application/usecase/create_order.go`: resolve effective menu via `MenuReader.GetEffectiveMenu`; for `PRE_ORDER` load `pickupSlotId`, reserve slot in the same UoW with TTL 15m, snapshot start/end; require account for Guardian; persist order + lines with `PENDING_PAYMENT`
- [x] T021 [US1] Implement get order use case in `services/commerce/internal/modules/order/application/usecase/get_order.go`: owner or branch scoped; return not-found for unauthorized lookup
- [x] T022 [US1] Implement list orders use case in `services/commerce/internal/modules/order/application/usecase/list_orders.go`: cursor pagination (`created_at DESC, id DESC`), filters `status`/`branchId`/`accountId` per role
- [x] T023 [US1] Implement cancel order use case in `services/commerce/internal/modules/order/application/usecase/cancel_order.go`: `PENDING_PAYMENT` → `CANCELLED` no refund; `PAID` before prep → `CANCELLED` + `RefundPort` request; release pickup reservation; never transition after `PREPARING`
- [x] T049 [US1] Implement payment confirmation use case in `services/commerce/internal/modules/order/application/usecase/confirm_payment.go`: only `PENDING_PAYMENT → PAID` from external payment/cash result; set `payment_method`, `paid_at`, `payment_reference`; idempotent; reject invalid state
- [x] T050 [US1] Unit test payment confirmation/cash flow in `services/commerce/internal/modules/order/application/usecase/confirm_payment_test.go` (write first, must fail)
- [x] T054 [US1] Extend `MenuReader` to `GetEffectiveMenu`/`GetPickupSlot`/`ReservePickupSlot`/`ReleasePickupSlot`, add expiry release use case and tests in `services/commerce/internal/modules/order/application/usecase/expire_order.go` and `expire_order_test.go`
- [x] T055 [US1] Update order contract/spec/data-model for `pickupSlotId`/`pickupReservationId` and reserve/release; regenerate `contracts/openapi/generated.gen.go`
- [x] T024 [US1] Implement handlers in `services/commerce/internal/modules/order/presentation/handler/handler.go` for create/get/list/cancel using generated OpenAPI models + `presentation.WrapHandler`
- [x] T025 [US1] Add request validation/error mapping in handlers/use cases and message keys in `services/commerce/internal/modules/order/presentation/handler/` using `validation.Bind*` and `apperror`

**Checkpoint**: US1 independently testable with a menu contract stub.

---

## Phase 4: User Story 2 - Staff vận hành order (Priority: P2)

**Goal**: Staff accept/serve/complete order theo assignment; tạo walk-in order
không account/wallet.

**Independent Test**: Dùng order `PAID` + Staff assignment đúng branch để accept →
serve → complete; tạo walk-in QR/cash và kiểm tra không có account link/top-up.

### Tests for User Story 2 (write first, must fail) ⚠️

- [x] T026 [US2] Unit test accept/serve/complete transitions and assignment checks in `services/commerce/internal/modules/order/application/usecase/order_fulfillment_test.go`
- [x] T027 [US2] Unit test walk-in creation/no-account rules in `services/commerce/internal/modules/order/application/usecase/create_walkin_order_test.go`
- [x] T028 [US2] Handler/contract test for accept/serve/complete/walk-in endpoints in `services/commerce/internal/modules/order/presentation/handler/order_us2_handler_test.go`

### Implementation for User Story 2

- [x] T029 [US2] Implement fulfillment use cases in `services/commerce/internal/modules/order/application/usecase/accept_order.go`, `serve_order.go`, `complete_order.go` with assignment/branch checks and state guards
- [x] T030 [US2] Implement walk-in use case in `services/commerce/internal/modules/order/application/usecase/create_walkin_order.go`: `account_id NULL`, `WALK_IN`, no pre-order; payment reference is supplied by the external payment contract
- [x] T031 [US2] Implement handlers in `services/commerce/internal/modules/order/presentation/handler/handler.go` for accept/serve/complete/walk-in
- [x] T032 [US2] Add audit logging for state changes/cash/refund actions in the use cases or `services/commerce/internal/modules/order/application/usecase/` using the shared audit/logger pattern

**Checkpoint**: US1 + US2 work independently and together.

---

## Phase 5: User Story 3 - Manager giám sát và đối soát (Priority: P3)

**Goal**: Manager xem order/cash/refund trong branch mình, bị chặn cross-branch,
và đối soát được order với payment/refund reference.

**Independent Test**: Manager branch A xem/lọc order branch A, thao tác branch B bị
`403`; order lookup hiển thị đúng state/time refs; test dùng payment/refund stub.

### Tests for User Story 3 (write first, must fail) ⚠️

- [x] T033 [US3] Unit test manager branch scoping/cross-branch denial in `services/commerce/internal/modules/order/application/usecase/manager_orders_test.go`
- [x] T034 [US3] Handler/contract test for manager list/get filters in `services/commerce/internal/modules/order/presentation/handler/order_us3_handler_test.go`

### Implementation for User Story 3

- [x] T035 [US3] Extend `list_orders.go`/`get_order.go` or add `manager_orders.go` in `services/commerce/internal/modules/order/application/usecase/` for Manager branch filters and reconciliation fields
- [x] T036 [US3] Add manager-specific query params/authorization in `services/commerce/internal/modules/order/presentation/handler/handler.go` without weakening Guardian ownership checks

**Checkpoint**: All three stories independently functional.

---

## Phase 6: Integration & Wiring

**Purpose**: DI, route registration, middleware and codegen barrier.

- [x] T037 Add Order providers to `services/commerce/internal/di/wire.go` (repositories, use cases, handlers, ports) and add fail-closed adapters in `services/commerce/internal/modules/order/infrastructure/adapters/unavailable_ports.go` for external `MenuReader`/`PaymentPort`/`RefundPort`/`AssignmentChecker` returning `503`/`ServiceUnavailable` until the owning feature lands; run `make wire` to regenerate `services/commerce/internal/di/wire_gen.go`
- [x] T038 Register Order routes/middleware through `services/commerce/internal/modules/order/presentation/router/order_router.go` and `newModuleRouters`: auth/role, ownership in use cases, locale, idempotency for create/cancel/walk-in, `presentation.WrapHandler`
- [x] T039 Run `make openapi-gen` after the contract is frozen and confirm `contracts/openapi/generated.gen.go` has no diff
- [x] T040 Run the scoped phase gate: `gofmt -l` on changed files, `go vet` on touched packages, `go test -race -count=3` for `./services/commerce/internal/modules/order/...`, plus `make team-check`

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Handoff guides, deferred findings, quickstart validation and close-out.

- [x] T041 Create/update `specs/mavil-001-drink-ordering/frontend-guide.md`: routes, request/response fields, enums, success/error statuses, auth, idempotency, pagination; set `IN_PROGRESS` while drafting
- [x] T042 Sync `frontend-guide.md` with canonical `contracts/openapi/components.yaml` and handler source using counted checks (routes/fields/enums/statuses); set `READY_FOR_FRONTEND` only when counts and test evidence are complete
- [x] T043 Record the backend handoff decision in this file: no gRPC method/message, event contract/topology, or other service-to-service surface changes; do not create `backend-integration-guide.md`
- [x] T044 Create `specs/mavil-001-drink-ordering/deferred.md` from `.specify/templates/deferred-template.md` for voucher/promotion, partial refund after prep, and external menu/payment/assignment dependencies; include unblock conditions
- [x] T045 Run the `quickstart.md` validation scenarios that are possible with contract stubs; record which E2E paths remain blocked by external features
- [x] T046 Run `make check` once at close-out (not inside a task/phase loop); report any non-applicable check explicitly
- [x] T047 Ask the developer whether to close the spec; update `meta.json.status` to `closed` only with approval, other leave `open` — developer chose to keep `open` until after merge

---

### Frontend handoff decision *(required)*

- [x] **Client-surface change**: create/update
      `specs/mavil-001-drink-ordering/frontend-guide.md` from
      `.specify/templates/frontend-guide-template.md`; record the before → after
      delta, canonical contract, auth, error, idempotency, pagination, realtime,
      compatibility and test evidence.
- [x] **Sync the frontend guide at close-out**: compare it with the canonical
      contract/source and fill in the checked route, field, enum and
      status/error counts; set `READY_FOR_FRONTEND` only when all evidence and
      sync checkboxes are complete.

### Backend integration handoff decision *(required)*

- [x] **No backend-integration-surface change**: feature does not add, change or
      remove a gRPC method/message, event contract/topology, or other
      service-to-service surface; do not create `backend-integration-guide.md`.
- [x] Re-check the no-change conclusion after implementation: `git diff
      origin/develop...HEAD` touches no `contracts/asyncapi/**`, `contracts/grpcx/**`
      or gRPC/event surface; only the OpenAPI order HTTP contract changed.

### Out-of-scope findings *(required when applicable)*

- [x] T048 Verify `specs/mavil-001-drink-ordering/deferred.md` (created by T044)
      contains voucher/promotion, partial refund policy and external feature
      dependencies with explicit unblock conditions; do not move in-scope work
      there.
- [x] T056 Fix multi-role `listOrders` precedence: `GUARDIAN` + `STAFF`/`MANAGER`
      keeps the personal list unless a granted `branchId` is supplied; add the
      regression test in `list_orders_test.go`.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately.
- **Foundational (Phase 2)**: Depends on Setup; BLOCKS all user stories.
- **User Stories (Phase 3+)**: Depend on Foundational. US1 first for MVP; US2/US3
  may run as a phase wave only when their write sets are disjoint and no barrier
  resource is touched.
- **Integration (Phase 6)**: Depends on all desired stories; barrier work serial.
- **Polish (Phase 7)**: Depends on all desired stories and integration.

### User Story Dependencies

- **US1 (P1)**: No dependency on US2/US3 — MVP.
- **US2 (P2)**: Independent after Foundational; integrates with US1 data.
- **US3 (P3)**: Independent after Foundational; read/authorization focus.

### Within Each User Story

- Tests first and failing; models/ports before use cases; use cases before
  handlers; handlers before integration.
- Same Go package/directory tasks are never `[P]` with each other.

### Parallel Opportunities

- Phase 1: T005 (frontend guide draft) can run in parallel with T001/T002 when
  contract operations are already outlined.
- Phase 2: T011/T012/T013/T014 live in different packages and can run in
  parallel after T007/T008/T009 are in place; T006 is independent.
- Tests within a story are in the same `application/usecase` package and are not
  `[P]` with each other; run sequentially or split by package.

---

## Parallel Example: Phase 2

```bash
# After T007/T008/T009:
Task: "T011 Implement GORM repositories"
Task: "T012 Create request/response DTOs"
Task: "T013 Create mappers"
Task: "T014 Create error helpers"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: US1.
4. **STOP and VALIDATE**: run US1 tests with menu/payment contract stubs.
5. Demo if ready; do not claim E2E until external contracts exist.

### Incremental Delivery

1. Setup + Foundational → foundation ready.
2. US1 → validate → demo (MVP).
3. US2 → validate → demo.
4. US3 → validate → demo.
5. Integration → polish → close-out gate.

### Team Strategy

- 1 feature = 1 owner = 1 branch. Do not assign another owner to this `tasks.md`.
- `[P]` only for disjoint package/directory write sets; barrier resources
  (`contracts/`, migration, DI/wiring, router) are serial.

---

## Notes

- `[P]` = different files, different package/directory, no incomplete dependency.
- Tests are required by `AGENTS.md`; write them first and verify they fail.
- Do not create menu/payment/refund ledger/voucher implementation in this feature; use
  ports/contract stubs and record blocked E2E paths in `deferred.md`.
- Commit once per gated phase only when authorized; standalone commands never
  commit. No push/tag without explicit permission.
- Stop at checkpoints to validate each story independently.
