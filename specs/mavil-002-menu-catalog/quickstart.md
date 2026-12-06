# Quickstart validation — Menu catalog

**Feature**: `specs/mavil-002-menu-catalog` | **Date**: 2026-12-04 |
**Plan**: [plan.md](./plan.md) | **Spec**: [spec.md](./spec.md)

## 1. Prerequisites

- Go `>= 1.26`, Docker + Compose, GNU Make, `sh` (Git Bash/WSL).
- `make env-local`; `make docker-infra-up`.
- `make openapi-gen`; `make migrate-up svc=commerce`.

## 2. Scoped checks trong phase

```bash
gofmt -l services/commerce/internal/modules/order
go vet ./services/commerce/internal/modules/order/...
go test -race -count=3 ./services/commerce/internal/modules/order/...
```

- Không chạy `make check` giữa phase.
- Chạm `specs/**`/`meta.json` → `make team-check`.

## 3. Validation scenarios

### 3.1 Public menu

1. Admin tạo item DRAFT → publish.
2. `GET /api/v1/order/menu?branchId=...` bằng Guest.
3. Kỳ vọng: thấy item published, giá global; không thấy item draft/archived.

### 3.2 Branch override

1. Manager branch A `POST /order/menu-items/{id}/overrides` với `effectiveAt`.
2. Guest vẫn thấy giá global (override chưa duyệt).
3. Admin `POST /order/menu-overrides/{id}/approve`.
4. Guest thấy giá override; tạo override khác có `effectiveAt` trùng/trước → `409`.
5. Manager branch B sửa override branch A → `403`.

### 3.3 Pickup slot + reservation

1. Manager tạo slot capacity 5, publish.
2. `GET /order/pickup-slots?branchId=...` thấy slot capacity/reserved/available.
3. Reserve 5 lần → lần 6 `409`.
4. Release 1 → available 1.
5. Giảm capacity xuống dưới reserved → `409`.
6. Reservation HELD quá 15 phút → job expire release (test clock).

### 3.4 Admin/item states

1. Publish item → archive → publish lại phải bị từ chối nếu archive terminal.
2. Unpublish PUBLISHED → DRAFT; Guest không thấy.
3. Audit entries cho publish/archive/override approval.

### 3.5 Auth/branch

1. Guest chỉ đọc public; Admin/Manager mutation đúng role.
2. Manager không có grant branch A → `403`.
3. Cross-branch override/slot → `403`.
4. Chưa có Identity middleware → handler test dùng `dto.Actor` fake; E2E blocked.

## 4. Contract/DB checks

- `make openapi-gen` → generated diff sạch.
- `make migrate-up/down svc=commerce` trên DB rỗng.
- `make contract-lint`; error codes có trong OpenAPI `x-error-codes`.
- `frontend-guide.md` nếu client surface đổi (có).

## 5. Known blockers

- Identity auth middleware (handler/E2E).
- Branch existence/status (Identity).
- Order feature migration/contract/package conflict (xem `plan.md`).
- Order feature integration port `MenuReader`/reserve/release sau merge.

## 6. Validation status (2026-12-04)

- `make openapi-gen`: pass; generated types compile.
- `go test -race -count=3 ./services/commerce/internal/modules/order/...`: pass.
- Use case tests cover menu effective price, admin item lifecycle, override
  propose/approve/supersede/reject, slot lifecycle, reserve/release/no-overbook.
- HTTP quickstart (curl) chưa chạy được vì handler/Identity chưa có; E2E order
  integration blocked bởi order feature/Identity.
