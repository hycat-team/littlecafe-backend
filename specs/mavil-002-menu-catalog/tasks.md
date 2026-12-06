---
description: "Task list for Menu catalog"
---

# Tasks: Menu catalog

**Input**: Design documents from `specs/mavil-002-menu-catalog/`

**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**⚠️ Exception approved**: hai open feature Commerce (order paused + menu) đã được
developer chấp thuận exception; merge order trước, menu rebase/regenerate;
migration/contract merge tuần tự. Identity auth đã có trên develop; handler/DI/router
không còn bị chặn.

**Tests**: Required by `AGENTS.md`; viết test trước và phải fail trước implementation.

**Organization**: Tasks grouped by user story; `[P]` chỉ khi khác package/directory
và không phụ thuộc.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: different files/package/directory, no incomplete dependency.
- **[Story]**: US1/US2/US3/US4.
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

## Phase 1: Setup

- [x] T001 Add Menu/Override/PickupSlot paths, schemas and `x-error-codes` to `contracts/openapi/components.yaml`
- [x] T002 Run `make openapi-gen` to regenerate `contracts/openapi/generated.gen.go`
- [x] T003 Create menu package skeleton under `services/commerce/internal/modules/order/{domain,application,infrastructure,presentation}` for menu files
- [x] T004 [P] Create `specs/mavil-002-menu-catalog/frontend-guide.md` from `.specify/templates/frontend-guide-template.md` with `DRAFT`
- [x] T005 Add `GUARDIAN`/`STAFF`/`MANAGER` to `shared/domain/constants/roleslug/roleslug.go` if the branch still has legacy roles

## Phase 2: Foundational

- [x] T006 [P] Create menu/override/slot enums in `services/commerce/internal/modules/order/domain/constants/menu_status.go`, `override_status.go`, `pickup_slot_status.go`
- [x] T007 Create entities in `services/commerce/internal/modules/order/domain/entities/menu_item.go`, `branch_menu_override.go`, `pickup_slot.go`, `pickup_slot_reservation.go`
- [x] T008 Create repository interfaces in `services/commerce/internal/modules/order/domain/repositories/menu_repository.go` and `pickup_slot_repository.go`
- [x] T009 Create ports in `services/commerce/internal/modules/order/application/ports/branch_reader.go` (validate branch/active) and reservation contract used by order
- [x] T010 Create Goose migration via `make migrate-create svc=commerce name=create_menu_catalog`; implement `menu_items`, `branch_menu_overrides`, `pickup_slots`, `pickup_slot_reservations` per `data-model.md`
- [x] T011 [P] Implement GORM repositories in `services/commerce/internal/modules/order/infrastructure/persistence/menu_repository_impl.go` and `pickup_slot_repository_impl.go`
- [x] T012 [P] Create DTOs in `services/commerce/internal/modules/order/application/dto/menu.go`, `override.go`, `pickup_slot.go`
- [x] T013 Create mappers in `services/commerce/internal/modules/order/application/mapper/menu_mapper.go`
- [x] T014 Create errors in `services/commerce/internal/modules/order/application/errors/menu_errors.go` using OpenAPI `x-error-codes`
- [x] T015 Add unit tests for enums/entities/effective-price helpers in `services/commerce/internal/modules/order/domain/constants/*_test.go` and `domain/entities/*_test.go`

**Checkpoint**: Domain/ports/migration/persistence ready.

## Phase 3: US1 — Public menu (P1) 🎯 MVP

**Goal**: Guest/Guardian đọc menu published theo branch với giá hiệu lực.

### Tests (write first)

- [x] T016 [US1] Unit test effective price (global/override/superseded) in `services/commerce/internal/modules/order/application/usecase/menu_price_test.go`
- [x] T017 [US1] Unit test published/available filtering in `services/commerce/internal/modules/order/application/usecase/get_published_menu_test.go`
- [x] T018 [US1] Handler/contract test for `GET /order/menu` in `services/commerce/internal/modules/order/presentation/handler/menu_us1_handler_test.go`

### Implementation

- [x] T019 [US1] Implement `get_published_menu.go` in `services/commerce/internal/modules/order/application/usecase/`
- [x] T020 [US1] Implement `list_pickup_slots.go` public read in `services/commerce/internal/modules/order/application/usecase/`
- [x] T021 [US1] Implement handlers in `services/commerce/internal/modules/order/presentation/handler/menu_public_handler.go`
- [x] T022 [US1] Add validation/error mapping/message keys for public reads in `services/commerce/internal/modules/order/presentation/handler/menu_public_handler.go`, `menu_support.go` and `services/commerce/internal/modules/order/application/errors/menu_errors.go`

**Checkpoint**: US1 independently testable with fake branch/menu data.

## Phase 4: US2 — Admin menu management (P2)

### Tests

- [x] T023 [US2] Unit test create/update/publish/archive states in `services/commerce/internal/modules/order/application/usecase/manage_menu_item_test.go`
- [x] T024 [US2] Handler/contract test for menu item admin operations in `services/commerce/internal/modules/order/presentation/handler/menu_us2_handler_test.go`

### Implementation

- [x] T025 [US2] Implement `create_menu_item.go`, `update_menu_item.go`, `publish_menu_item.go`, `archive_menu_item.go` in `services/commerce/internal/modules/order/application/usecase/`
- [x] T026 [US2] Implement handlers in `services/commerce/internal/modules/order/presentation/handler/menu_admin_handler.go`
- [x] T027 [US2] Add audit for create/update/publish/archive using `audit.Recorder`

## Phase 5: US3 — Branch override (P3)

### Tests

- [x] T028 [US3] Unit test propose/approve/reject/supersede/overlap in `services/commerce/internal/modules/order/application/usecase/manage_override_test.go`
- [x] T029 [US3] Handler/contract test for override endpoints in `services/commerce/internal/modules/order/presentation/handler/menu_us3_handler_test.go`

### Implementation

- [x] T030 [US3] Implement `propose_override.go`, `approve_override.go`, `reject_override.go` in `services/commerce/internal/modules/order/application/usecase/`
- [x] T031 [US3] Implement handlers in `services/commerce/internal/modules/order/presentation/handler/menu_override_handler.go`
- [x] T032 [US3] Add Manager branch-scope and Admin approval authorization checks in `services/commerce/internal/modules/order/application/usecase/menu_authorization.go`, `propose_override.go`, `approve_override.go`, `reject_override.go` and `menu_override_handler.go` / `menu_router.go`

## Phase 6: US4 — Pickup slots + reservation (P4)

### Tests

- [x] T033 [US4] Unit test slot create/update/publish/archive and capacity rules in `services/commerce/internal/modules/order/application/usecase/manage_pickup_slot_test.go`
- [x] T034 [US4] Unit test reserve/release/TTL/idempotency/no-overbook in `services/commerce/internal/modules/order/application/usecase/pickup_slot_reservation_test.go`
- [x] T035 [US4] Handler/contract test for slot admin/public endpoints in `services/commerce/internal/modules/order/presentation/handler/menu_us4_handler_test.go`

### Implementation

- [x] T036 [US4] Implement `create_pickup_slot.go`, `update_pickup_slot.go`, `publish_pickup_slot.go`, `archive_pickup_slot.go`
- [x] T037 [US4] Implement `reserve_pickup_slot.go` and `release_pickup_slot.go` with atomic capacity + TTL
- [x] T038 [US4] Implement expiry worker in `services/commerce/internal/modules/order/presentation/worker/pickup_slot_expiry_worker.go`
- [x] T039 [US4] Implement handlers in `services/commerce/internal/modules/order/presentation/handler/menu_pickup_slot_handler.go`
- [x] T040 [US4] Add audit for slot publish/archive/reservation release in `services/commerce/internal/modules/order/application/usecase/manage_pickup_slot.go` and `reserve_pickup_slot.go`

## Phase 7: Integration & Wiring

- [x] T041 Add menu providers (repos/usecases/handlers/worker/ports) to `services/commerce/internal/di/providers_menu.go` and `wire.go`; run `make wire` for `wire_gen.go`
- [x] T042 Register menu routes/middleware in `services/commerce/internal/modules/order/presentation/router/menu_router.go` and `newModuleRouters` (auth/role/branch, idempotency, strict server); Identity auth available
- [x] T043 Run `make openapi-gen` after contract freeze; confirm generated drift clean
- [x] T044 Run scoped gate: gofmt, go vet, `go test -race -count=3` for order module, `make team-check`


- [x] T053 Document order integration interface in `specs/mavil-002-menu-catalog/contracts/order-integration.md`

## Phase 8: Polish & Handoff

- [x] T045 [P] Create `specs/mavil-002-menu-catalog/deferred.md` for order integration, Identity/branch dependency, and any out-of-scope findings
- [x] T046 [P] Create/update `frontend-guide.md` with routes/fields/enums/statuses; set `IN_PROGRESS`
- [x] T047 Sync `frontend-guide.md` with canonical contract + handler source using counted checks; set `READY_FOR_FRONTEND` only when complete
- [x] T048 Record backend handoff decision: no gRPC/event/service-to-service surface change (reserve/release is internal application interface); do not create `backend-integration-guide.md`
- [x] T049 Run `quickstart.md` scenarios possible with stubs; record blocked E2E paths
- [x] T050 Run `make check` once at close-out; report non-applicable checks
- [x] T051 Ask developer whether to close spec; update `meta.json.status` only with approval — developer chose to keep `open` until Order merge and final rebase

---

### Frontend handoff decision *(required)*

- [x] **Client-surface change**: create/update `frontend-guide.md` with before → after, canonical contract, auth, error, idempotency, pagination, compatibility, test evidence.
- [x] **Sync the frontend guide at close-out** with counted routes/fields/enums/statuses; set `READY_FOR_FRONTEND` only when complete.

### Backend integration handoff decision *(required)*

- [x] **No backend-integration-surface change**: no gRPC method/message, event contract/topology, or other service-to-service surface; reserve/release is internal Commerce application interface. Do not create `backend-integration-guide.md`.
- [x] Re-check the no-change conclusion after implementation: Menu adds no
      `contracts/asyncapi/**`, `contracts/grpcx/**`, gRPC or event surface; reserve/release
      stays an internal Commerce application interface.

### Out-of-scope findings *(required when applicable)*

- [x] T052 Verify `specs/mavil-002-menu-catalog/deferred.md` contains the order integration, Identity/branch dependency and out-of-scope findings with unblock conditions; do not move in-scope work there.

---

## Dependencies & Execution Order

- **Setup (Phase 1)** → **Foundational (Phase 2)** → US1/US2/US3/US4.
- US1 is MVP; US2/US3/US4 can run as a wave only if write sets are disjoint; they share handler/DI/contract barriers, so serialize barriers.
- **Integration (Phase 7)** depends on all desired stories; **blocked by Identity** for T042.
- **Polish (Phase 8)** depends on integration.
- **Migration/contract/package conflict with order feature is a hard blocker**; resolve before T001/T010/T041/T042.

## Parallel Opportunities

- Phase 2: T011/T012 can run in parallel with T013/T014 after T007/T008.
- Phase 8: T045/T046 can run in parallel; T047/T048 depend on T046/T042.

## Implementation Strategy

1. Resolve two-open-Commerce-feature conflict.
2. Setup + Foundational.
3. US1 MVP → validate; US2/US3/US4 sequential or wave with disjoint writes.
4. Integration after Identity; sync guide; `make check`; close decision.

## Notes

- Do not create a new `menu` module; ERD says Commerce/Order owns Menu.
- Do not implement auth fake; wait for Identity.
- Reserve/release is internal; do not expose public HTTP.
- No voucher/media/category/description unless new DEC.
