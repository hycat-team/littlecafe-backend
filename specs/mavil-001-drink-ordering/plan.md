# Implementation Plan: Đặt đồ uống (Drink ordering)

**Branch**: `feat/drink-ordering` | **Feature**: `specs/mavil-001-drink-ordering` | **Date**: 2026-12-04 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `specs/mavil-001-drink-ordering/spec.md`

**Note**: This template is filled in by the `$speckit-plan` command; its definition describes the execution workflow.

## Summary

Triển khai vòng đời order đồ uống trong Commerce/Order: tạo order tại quán,
pre-order pickup slot và walk-in; chốt price snapshot; state machine
`PENDING_PAYMENT → PAID → PREPARING → SERVED → COMPLETED` và nhánh hủy/hoàn;
Staff accept/serve/complete theo assignment; Guardian/Manager lookup và hủy hợp lệ.

Feature này **chỉ sở hữu phần Order**. Menu published và payment/refund là
contract bên ngoài feature (deferred theo clarification); plan định nghĩa port để
tích hợp, không tự triển khai menu management hay payment/refund ledger trong feature này.

**Menu integration update (2026-12-04)**: order dùng `MenuReader.GetEffectiveMenu`,
`GetPickupSlot`, `ReservePickupSlot`, `ReleasePickupSlot`; pre-order chọn
`pickupSlotId`, reserve trong UoW, release khi cancel/fail/expire; order lưu
`pickupSlotId`/`pickupReservationId` và snapshot start/end.

## Technical Context

**Language/Version**: Go 1.26 (workspace version in `go.work`)

**Primary Dependencies**: Gin + `oapi-codegen` strict server, Google Wire, Goose,
GORM/pgx, Zap, `shared/pkg/i18n`, `shared/presentation/middleware` (idempotency,
locale, error handler), `contracts/grpcx` nếu cần gọi contract ngoài.

**Storage**: PostgreSQL `littlecafe_commerce`; migration Goose trong
`services/commerce/database/migrations/`; Redis dùng chung cho idempotency.

**Testing**: `go test -race` scoped to `services/commerce/internal/modules/order/...`
và package contract liên quan; unit test cho state machine/authorization; contract
test cho OpenAPI sau khi generate.

**Target Platform**: Linux containers (Docker Compose / production)

**Project Type**: Multi-service Go workspace

**Services touched**: commerce (Order); contracts (OpenAPI); không sửa service khác.

**Performance Goals**: API p95 ≤ 300 ms, 100 concurrent users (NFR-001); cursor
pagination cho danh sách order.

**Constraints**: contract-first; không đọc/ghi DB service khác; mutation quan
trọng dùng `Idempotency-Key`; RBAC role + branch + ownership/assignment; money
`int64` VND; timestamp `TIMESTAMPTZ` / `Asia/Ho_Chi_Minh`; message client-facing
localize `vi`/`en`.

**Scale/Scope**: Capstone; order volume vừa, một VPS; không cần sharding. Feature
chỉ gồm order lifecycle + read/query, không gồm menu CRUD, payment/refund ledger, voucher.
External ports (menu, payment, refund, assignment) dùng fail-closed adapter trả
`503`/`ServiceUnavailable` cho đến khi feature sở hữu có implementation; không
tạo dữ liệu giả.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Evidence / note |
| --- | --- | --- |
| I. Authoritative Sources & Workflow | PASS | Spec bám `UR-002`, `WF-002`, `BR-010..019`, `DEC-015/016/018`; điểm mở được đưa ra khỏi scope thay vì tự quyết. |
| II. Service Boundaries & Data Ownership | PASS | Chỉ Commerce/Order; menu/payment/refund là contract ngoài, không đọc DB hay import implementation service khác. |
| III. Architecture & Contracts | PASS | OpenAPI contract-first; strict server; generated code commit; không tạo route ngoài contract. |
| IV. Data & Consistency | PASS | UUIDv7, money `int64` VND, `TIMESTAMPTZ`, idempotency, transaction + outbox khi cần event. |
| V. Security & Privacy | PASS | RBAC GUARDIAN/STAFF/MANAGER; branch/assignment/ownership check; audit; không log PII. |
| VI. API & Realtime | PASS | `/api/v1/order/**`, Problem Details, cursor pagination, idempotency; không WebSocket. |
| VII. Runtime & Quality | PASS | Scoped `go test -race`; full gate ở close-out; migration timestamp; không hardcode env. |
| VIII. Open Decisions | PASS | Không chọn AI/provider/payout; voucher và hoàn một phần sau prep để ngoài scope. |
| IX. Branch Discipline | PASS | Làm trên `feat/drink-ordering`; không commit/push nếu chưa được duyệt. |

**Post-design re-check**: PASS. Không có vi phạm cần justify. Dependency ngoài
feature (menu published, payment/refund, assignment) được cô lập sau port; feature
không giả lập production behavior.

## Project Structure

### Documentation (this feature)

```text
specs/mavil-001-drink-ordering/
├── plan.md              # This file ($speckit-plan command output)
├── research.md          # Phase 0 output ($speckit-plan command)
├── data-model.md        # Phase 1 output ($speckit-plan command)
├── quickstart.md        # Phase 1 output ($speckit-plan command)
├── contracts/           # Phase 1 output: thiết kế operation/schema (không thay canonical contract)
├── checklists/          # requirements quality
└── tasks.md             # Phase 2 output ($speckit-tasks command - NOT created by $speckit-plan)
```

### Source Code (repository root)

```text
contracts/
├── openapi/             # components.yaml + generated.gen.go (canonical HTTP contract)
├── asyncapi/            # event contract (chưa dùng trong feature này)
└── proto/               # gRPC read contracts (chưa dùng)

services/commerce/
├── cmd/commerce/
├── internal/
│   ├── bootstrap/       # router registration, app lifecycle
│   ├── di/              # Wire providers + wire_gen.go
│   └── modules/order/
│       ├── domain/{entities,repositories,constants}
│       ├── application/{usecase,ports,dto,mapper,errors}
│       ├── infrastructure/persistence
│       └── presentation/{handler,router,grpc,worker}
└── database/migrations/ # Goose SQL + embed FS

shared/                  # cross-cutting building blocks
configs/                 # base + commerce overlay
deployments/             # Compose
```

**Structure Decision**: Giữ layout Clean Architecture hiện có của
`services/commerce/internal/modules/order`; thêm entity/repository/usecase/
handler trong module order. Port cho menu/payment/assignment nằm trong
`application/ports`; implementation của port thuộc feature tương ứng, không thêm
vào `shared/`.

## Shared Files & Conflict Hotspots

> Required for team work. List every file outside this feature's own source and
> `specs/mavil-001-drink-ordering/` that the feature will create or change. Two open
> features must not touch the same row. If a row is owned by another open
> feature, STOP and re-plan; do not edit it on this branch.

| Path | Why this feature must touch it | Owner / other feature | Merge point |
|------|-------------------------------|-----------------------|-------------|
| `contracts/openapi/components.yaml` | Thêm Order paths/schemas/error responses | None đang mở; duck-001 closed | Sau merge `main`, trước PR |
| `contracts/openapi/generated.gen.go` | Generated từ OpenAPI; không sửa tay | Generated artifact | Sau `make openapi-gen` |
| `services/commerce/database/migrations/` | Một migration mới cho `orders`/`order_lines` | Commerce; không feature nào khác đang mở | Rebase `main` trước `make migrate-create` |
| `services/commerce/internal/di/wire.go` | Thêm provider Order | Commerce DI | Sau khi provider code có |
| `services/commerce/internal/di/wire_gen.go` | Regenerate bằng Wire | Generated artifact | Sau `make wire` |
| `services/commerce/internal/bootstrap/router.go` | Đăng ký route Order | Commerce bootstrap | Cùng phase wiring |
| `shared/domain/constants/roleslug/roleslug.go` | Thêm `GUARDIAN`/`STAFF`/`MANAGER` bên cạnh `ADMIN` legacy | Shared cross-cutting; DEC-013 | Trước khi handler/RBAC dùng |
| `go.work.sum` | Dependency sums cho OpenAPI runtime sau `make generate` | Generated artifact | Sau `make generate` |
| `configs/commerce.yaml` | Chỉ khi cần setting order (ví dụ cutoff pre-order) | Commerce config | Trước khi implement config loader |

**Migration rule**: Chỉ một open feature được thêm migration cho Commerce. Feature
này tạo đúng một migration timestamp; rebase `main` trước khi tạo; không sửa
migration đã áp dụng.

**Contract rule**: `contracts/` là shared. Feature announce trong plan này; merge
contract tuần tự; feature sau rebase và regenerate.

**Generated code rule**: `wire_gen.go`, OpenAPI types không sửa tay; regenerate
sau merge và để CI drift check xác nhận.

## Complexity Tracking

Không có vi phạm Constitution cần justify.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
