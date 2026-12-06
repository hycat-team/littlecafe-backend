# Implementation Plan: Menu catalog

**Branch**: `feat/menu-catalog` | **Feature**: `specs/mavil-002-menu-catalog` | **Date**: 2026-12-04 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/mavil-002-menu-catalog/spec.md`

**Note**: This template is filled in by the `$speckit-plan` command; its definition describes the execution workflow.

## Summary

Triển khai Menu catalog trong Commerce/Order: menu item global + giá VND +
publish/archive, branch price override (Manager đề xuất, Admin duyệt), đọc menu
published theo giá hiệu lực, pickup slot theo branch với capacity/reservation
(Menu sở hữu reserve/release, TTL 15 phút). Feature phục vụ order qua application
interface; không làm order lifecycle/payment/voucher.

## Technical Context

**Language/Version**: Go 1.26 (workspace version in `go.work`)

**Primary Dependencies**: Gin + `oapi-codegen` strict server, Google Wire, Goose,
GORM/pgx, Zap, `shared/pkg/i18n`, shared middleware/idempotency/audit.

**Storage**: PostgreSQL `littlecafe_commerce`; migration Goose; Redis dùng chung
cho idempotency nếu mutation cần.

**Testing**: `go test -race` scoped to `services/commerce/internal/modules/order/...`;
repository/migration test trên DB rỗng; contract test sau generate; handler test
sau khi có Identity auth.

**Target Platform**: Linux containers (Docker Compose / production)

**Project Type**: Multi-service Go workspace

**Services touched**: commerce (Order module theo ERD); contracts (OpenAPI).

**Performance Goals**: API p95 ≤ 300 ms, 100 concurrent users (NFR-001); cursor
pagination cho danh sách admin.

**Constraints**: contract-first; RBAC Admin/Manager/Staff/Guardian; giá VND;
timestamp `TIMESTAMPTZ`/`Asia/Ho_Chi_Minh`; idempotency cho mutation; i18n
`vi`/`en`; pickup slot reserve/release atomic.

**Scale/Scope**: Capstone; menu item/branch/override vừa; pickup slot capacity
nhỏ (vài chục). Không cần sharding/queue.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Evidence / note |
| --- | --- | --- |
| I. Authoritative Sources & Workflow | PASS | Bám `DEC-014`, ERD `Menu`/`BranchMenuOverride`, `WF-002`, `DEC-016`; điểm mở đã clarify trong spec. |
| II. Service Boundaries & Data Ownership | PASS | Menu thuộc Commerce/Order; chỉ lưu `branchId`; không đọc DB service khác. |
| III. Architecture & Contracts | PASS | OpenAPI contract-first; generated code commit; không route ngoài contract. |
| IV. Data & Consistency | PASS | UUIDv7, money `int64` VND, `TIMESTAMPTZ`, transaction/atomic capacity, outbox nếu event. |
| V. Security & Privacy | PASS | RBAC Admin/Manager/Staff; branch grant; audit; không log PII. |
| VI. API & Realtime | PASS | `/api/v1/order/**`, Problem Details, cursor pagination, idempotency. |
| VII. Runtime & Quality | PASS | Scoped test-race; migration timestamp; full gate close-out. |
| VIII. Open Decisions | PASS | Không có AI/payout/voucher trong feature; availability global theo clarify. |
| IX. Branch Discipline | PASS | Làm trên `feat/menu-catalog`; không commit/push nếu chưa được duyệt. |

**Team invariant exception (approved 2026-12-04)**: hiện có hai open feature của
Commerce — `mavil-001-drink-ordering` (paused) và `mavil-002-menu-catalog` (feature
này) — cùng cần migration/contract/package order. Developer đã chấp thuận
exception: menu được tiếp tục; khi order resume/merge thì merge order trước, menu
rebase và regenerate; migration/contract merge tuần tự. Đây không còn là blocker
plan, nhưng **handler/DI/router vẫn chờ Identity**.

## Project Structure

### Documentation (this feature)

```text
specs/mavil-002-menu-catalog/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output: thiết kế operation/schema
├── checklists/          # requirements quality
└── tasks.md             # Phase 2 output ($speckit-tasks)
```

### Source Code (repository root)

```text
contracts/openapi/                  # components.yaml + generated.gen.go
services/commerce/
├── internal/bootstrap/router.go    # route registration
├── internal/di/{wire.go,wire_gen.go}
├── internal/modules/order/         # Menu thuộc Commerce/Order (ERD)
│   ├── domain/{entities,repositories,constants}
│   ├── application/{usecase,ports,dto,mapper,errors}
│   ├── infrastructure/persistence
│   └── presentation/{handler,router}
└── database/migrations/            # Goose SQL + embed FS
shared/domain/constants/roleslug/   # GUARDIAN/STAFF/MANAGER/ADMIN
configs/commerce.yaml               # nếu cần setting menu/slot
```

**Structure Decision**: Menu thuộc module `order` theo ERD; không tạo module mới.
Feature này thêm file menu vào các package hiện có của order, nên **write set
trùng package** với feature order đang pause. Khi merge phải serialize: một
feature rebase sau feature còn lại; không sửa file của feature kia.

## Shared Files & Conflict Hotspots

> Required for team work. List every file outside this feature's own source and
> `specs/mavil-002-menu-catalog/` that the feature will create or change.

| Path | Why this feature must touch it | Owner / other feature | Merge point |
|------|-------------------------------|-----------------------|-------------|
| `contracts/openapi/components.yaml` | Thêm menu/override/pickup-slot paths/schemas/x-error-codes | Order feature cũng sửa file này | Serialize; order trước hoặc menu trước, feature sau rebase |
| `contracts/openapi/generated.gen.go` | Generated; không sửa tay | Generated | Sau `make openapi-gen` |
| `services/commerce/database/migrations/` | Một migration menu/override/slot/reservation | Order feature đã có migration | **Conflict rule**: cần exception hoặc merge order trước |
| `services/commerce/internal/di/wire.go` | Provider menu | Order feature cũng sửa | Serialize/rebase |
| `services/commerce/internal/di/wire_gen.go` | Regenerate | Generated | Sau `make wire` |
| `services/commerce/internal/bootstrap/router.go` | Register menu routes | Order feature cũng sửa | Serialize/rebase |
| `services/commerce/internal/modules/order/` | Menu entity/usecase/handler nằm cùng package order | Order feature đang mở | **Package conflict**: merge order trước hoặc tách module `menu` (cần quyết định) |
| `shared/domain/constants/roleslug/roleslug.go` | Cần GUARDIAN/STAFF/MANAGER | Order feature cũng sửa | Serialize/rebase |
| `go.work.sum` | Dependency sums sau generate | Generated | Sau `make generate` |
| `configs/commerce.yaml` | Chỉ nếu thêm setting menu/slot | Commerce config | Trước khi implement config loader |

**Migration rule**: chỉ một open feature được thêm migration cho Commerce. Hiện
order + menu cùng mở → **blocked** cho đến khi developer quyết định exception
hoặc merge order trước.

**Contract rule**: `contracts/` shared; merge tuần tự; feature sau rebase/regenerate.

**Generated code rule**: `wire_gen.go`, OpenAPI types không sửa tay.

## Integration contract with order

Menu và Order cùng Commerce/Order module, nên dùng application interface nội bộ
(không gRPC/HTTP public). Interface chốt tại
`specs/mavil-002-menu-catalog/contracts/order-integration.md`:
`GetEffectiveMenu`, `ValidatePickupSlot`, `ReservePickupSlot`, `ReleasePickupSlot`.

Order branch hiện có port cũ (`GetItems`/`ValidatePickupSlot`) và chưa có
reserve/release; việc mở rộng port thuộc order feature. Developer đã chốt
2026-12-04: order feature sẽ mở rộng port/use case khi resume; menu feature cung
cấp implementation; không viết adapter order trong menu branch. Ghi ở
`deferred.md` D-01.

## Complexity Tracking

| Violation / risk | Why Needed | Simpler Alternative Rejected Because |
|------------------|------------|-------------------------------------|
| Hai open feature cùng Commerce | Menu cần migration/contract/package order | Tách module `menu` vẫn cần contract/DI/router; không tránh migration |
| Menu nằm cùng module `order` | ERD ghi Commerce/Order sở hữu Menu | Tạo module mới trái ERD/architecture hiện hành; cần ADR nếu đổi |
| Identity auth chưa có | Handler menu cần actor/role/branch | Không thể tạo auth giả; phải chờ Identity |
| Branch existence/validation | Menu đọc theo branch | Branch thuộc Identity; dùng `branchId` + fail-closed/assumption cho đến khi Identity có |
