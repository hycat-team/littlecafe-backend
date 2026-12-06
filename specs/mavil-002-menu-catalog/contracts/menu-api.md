# Contract design — Menu catalog API

**Feature**: `specs/mavil-002-menu-catalog` | **Date**: 2026-12-04 |
**Canonical contract**: `contracts/openapi/components.yaml` (cập nhật ở phase implement)

Tài liệu này là thiết kế operation/schema để review; canonical machine-readable
vẫn là `contracts/openapi/components.yaml`.

## 1. Nguyên tắc

- Base `/api/v1/order`; resource plural/kebab-case.
- Success envelope `{message, data}`; lỗi RFC 9457.
- Mutation quan trọng dùng `Idempotency-Key`.
- Auth: bearer/cookie; role Admin/Manager/Staff/Guardian theo contract.
- Cursor pagination cho list admin/public; filter/sort không thay đổi tie-breaker.
- Reserve/release capacity là **application interface nội bộ Commerce**, không
  phải HTTP public; order gọi port sau merge.

## 2. Operations

| operationId | Method + path | Actor | Idempotency | Success |
|---|---|---|---|---|
| `listMenu` | `GET /order/menu?branchId=...` | Guest/Guardian/Staff/Manager | Không | 200 |
| `listPickupSlots` | `GET /order/pickup-slots?branchId=...&from=...&to=...` | Guest/Guardian | Không | 200 |
| `listMenuItems` | `GET /order/menu-items` | Admin | Không | 200 |
| `createMenuItem` | `POST /order/menu-items` | Admin | Có | 201 + Location |
| `updateMenuItem` | `PATCH /order/menu-items/{menuItemId}` | Admin | Có | 200 |
| `publishMenuItem` | `POST /order/menu-items/{menuItemId}/publish` | Admin | Không | 200 |
| `archiveMenuItem` | `POST /order/menu-items/{menuItemId}/archive` | Admin | Không | 200 |
| `listBranchOverrides` | `GET /order/menu-items/{menuItemId}/overrides?branchId=...` | Manager/Admin | Không | 200 |
| `proposeOverride` | `POST /order/menu-items/{menuItemId}/overrides` | Manager | Có | 201 + Location |
| `approveOverride` | `POST /order/menu-overrides/{overrideId}/approve` | Admin | Không | 200 |
| `rejectOverride` | `POST /order/menu-overrides/{overrideId}/reject` | Admin | Không | 200 |
| `listPickupSlots` | `GET /order/pickup-slots` | Manager/Admin (published view) | Không | 200 |
| `createPickupSlot` | `POST /order/pickup-slots` | Manager/Admin | Có | 201 + Location |
| `updatePickupSlot` | `PATCH /order/pickup-slots/{slotId}` | Manager/Admin | Có | 200 |
| `publishPickupSlot` | `POST /order/pickup-slots/{slotId}/publish` | Manager/Admin | Không | 200 |
| `archivePickupSlot` | `POST /order/pickup-slots/{slotId}/archive` | Manager/Admin | Không | 200 |

## 3. Schemas (tóm tắt field)

### `MenuItemStatus`
`DRAFT | PUBLISHED | ARCHIVED`

### `OverrideStatus`
`PROPOSED | APPROVED | REJECTED | SUPERSEDED`

### `PickupSlotStatus`
`DRAFT | PUBLISHED | ARCHIVED`

### `MenuItem`
`id`, `name`, `price`, `status`, `available`, `publishedAt?`, `archivedAt?`,
`createdAt`, `updatedAt`

### `EffectiveMenuItem`
`menuItemId`, `name`, `effectivePrice`, `priceSource` (`GLOBAL | OVERRIDE`),
`available`

### `BranchMenuOverride`
`id`, `menuItemId`, `branchId`, `price`, `effectiveAt`, `status`, `proposedBy?`,
`approvedBy?`, `approvedAt?`, `supersededAt?`, `createdAt`, `updatedAt`

### `PickupSlot`
`id`, `branchId`, `startAt`, `endAt`, `capacity`, `reserved`, `available`,
`status`, `createdAt`, `updatedAt`

### Requests
- `CreateMenuItemRequest`: `name`, `price`, `available?`
- `UpdateMenuItemRequest`: `name?`, `price?`, `available?`
- `ProposeOverrideRequest`: `branchId`, `price`, `effectiveAt`
- `CreatePickupSlotRequest`: `branchId`, `startAt`, `endAt`, `capacity`
- `UpdatePickupSlotRequest`: `startAt?`, `endAt?`, `capacity?`
- Không nhận `effectivePrice`/`reserved`/`available` từ client; server tính.

## 4. Lỗi nghiệp vụ dự kiến (OpenAPI `x-error-codes`)

| Code | Điều kiện | HTTP |
|---|---|---|
| `ORDER_0005` | Menu item ở trạng thái không cho phép thao tác | 409 |
| `ORDER_0006` | Override `effectiveAt` trùng/trước override hiện hành | 409 |
| `ORDER_0007` | Pickup slot hết capacity | 409 |
| `ORDER_0008` | Giảm capacity dưới `reserved` | 409 |
| `ORDER_0009` | Slot không cho publish/archive do state | 409 |

- Validation/auth/branch/ownership/rate-limit/internal không gán code.
- Khai báo trong OpenAPI `x-error-codes` trước khi dùng.

## 5. Status codes

`200` đọc/action; `201` + `Location` cho create; `400`, `401`, `403`, `404`,
`409`, `429`, `500`, `503` dùng `ProblemDetails`.

## 6. Compatibility

- Thêm operation/schema là additive; không đổi base `SuccessResponse`,
  `CursorPage`, `ProblemDetails`.
- Nếu đổi field/enum đã publish: ghi before → after trong `frontend-guide.md`.
