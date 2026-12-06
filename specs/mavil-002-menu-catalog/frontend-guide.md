# Frontend Integration Guide — Menu catalog

## 1. Summary

- Feature/spec: `specs/mavil-002-menu-catalog/`
- Requirement/workflow: `DEC-014`, ERD `Menu`/`BranchMenuOverride`, `WF-002`, `DEC-016`
- Handoff status: **READY_FOR_FRONTEND**
- Canonical contracts: `contracts/openapi/components.yaml`, `contracts/openapi/generated.gen.go`
- Counts: new endpoints **15** · changed 0 · removed 0 · events 0 · DTOs **10** · JSON fields **52**

## 2. Authentication and behavior

- Public: `GET /order/menu` và `GET /order/pickup-slots` cho Guest/Guardian/Staff/Manager không cần đăng nhập.
- Protected: bearer/cookie; Admin (global menu/item state, approve/reject override), Manager branch grant (override/slot), Admin cũng quản lý slot.
- Idempotency: bắt buộc cho toàn bộ mutation create/update/publish/archive item, propose/approve/reject override, create/update/publish/archive slot.
- Pagination: cursor cho `listMenu`, `listMenuItems`; slot list theo range.
- Realtime/SSE: N/A.

## 3. Endpoints

| Method | Path | Status | Before → After |
|---|---|---|---|
| GET | `/api/v1/order/menu` | new | — |
| GET | `/api/v1/order/pickup-slots` | new | — |
| POST | `/api/v1/order/pickup-slots` | new | — |
| PATCH | `/api/v1/order/pickup-slots/{slotId}` | new | — |
| POST | `/api/v1/order/pickup-slots/{slotId}/publish` | new | — |
| POST | `/api/v1/order/pickup-slots/{slotId}/archive` | new | — |
| GET | `/api/v1/order/menu-items` | new | — |
| POST | `/api/v1/order/menu-items` | new | — |
| PATCH | `/api/v1/order/menu-items/{menuItemId}` | new | — |
| POST | `/api/v1/order/menu-items/{menuItemId}/publish` | new | — |
| POST | `/api/v1/order/menu-items/{menuItemId}/archive` | new | — |
| GET | `/api/v1/order/menu-items/{menuItemId}/overrides` | new | — |
| POST | `/api/v1/order/menu-items/{menuItemId}/overrides` | new | — |
| POST | `/api/v1/order/menu-overrides/{overrideId}/approve` | new | — |
| POST | `/api/v1/order/menu-overrides/{overrideId}/reject` | new | — |

Success/error: `200`/`201` (+`Location`), `400`, `401`, `403`, `404`, `409`,
`429`, `500` với `ProblemDetails`.

## 4. Events

Không có event mới.

## 5. Client-facing DTOs

Canonical schemas: `MenuItem`, `EffectiveMenuItem`, `BranchMenuOverride`,
`PickupSlot`, `MenuPageEnvelope`, `MenuItemPageEnvelope`,
`OverridePageEnvelope`, `PickupSlotPageEnvelope`, `MenuItemEnvelope`,
`OverrideEnvelope`, `PickupSlotEnvelope`, `CreateMenuItemRequest`,
`UpdateMenuItemRequest`, `ProposeOverrideRequest`, `CreatePickupSlotRequest`,
`UpdatePickupSlotRequest`.

| DTO | Field | Type | Status |
|---|---|---|---|
| MenuItem | id/name/price/status/available/publishedAt/archivedAt/createdAt/updatedAt | uuid/string/int64/enum/bool/date-time | new |
| EffectiveMenuItem | menuItemId/name/effectivePrice/priceSource/available | uuid/string/int64/enum/bool | new |
| BranchMenuOverride | id/menuItemId/branchId/price/effectiveAt/status/proposedBy/approvedBy/approvedAt/supersededAt/createdAt/updatedAt | uuid/int64/date-time/enum | new |
| PickupSlot | id/branchId/startAt/endAt/capacity/reserved/available/status/createdAt/updatedAt | uuid/date-time/int/enum | new |
| CreateMenuItemRequest | name/price/available? | string/int64/bool | new |
| UpdateMenuItemRequest | name?/price?/available? | string/int64/bool | new |
| ProposeOverrideRequest | branchId/price/effectiveAt | uuid/int64/date-time | new |
| CreatePickupSlotRequest | branchId/startAt/endAt/capacity | uuid/date-time/int | new |
| UpdatePickupSlotRequest | startAt?/endAt?/capacity? | date-time/int | new |
| Envelopes | message/data | string/object | new |

## 6. Enums

| Enum | Value | Status |
|---|---|---|
| MenuItemStatus | DRAFT, PUBLISHED, ARCHIVED | new |
| OverrideStatus | PROPOSED, APPROVED, REJECTED, SUPERSEDED | new |
| PickupSlotStatus | DRAFT, PUBLISHED, ARCHIVED | new |
| PriceSource | GLOBAL, OVERRIDE | new |

## 7. Errors and compatibility

- Problem Details/error codes: `ORDER_0005` item state, `ORDER_0006` override
  conflict, `ORDER_0007` slot full (internal reservation), `ORDER_0008` capacity
  below reserved, `ORDER_0009` slot state.
- Migration/compatibility: additive; không breaking.
- Test evidence: `make openapi-gen` pass; `go test -race ./services/commerce/internal/modules/order/...`
  pass (handler + route-sync included); route-sync test matches all 15 routes to
  `contracts/openapi/components.yaml`.

## 8. Sync checklist

- [x] Every JSON field the feature's DTOs emit appears above (count: 52)
- [x] Every enum value compared against source constants, both directions (count: 12)
- [x] Every route compared after normalizing path params (count: 15)
- [x] Every HTTP status claimed above is one the handler can return (count: 9)

`READY_FOR_FRONTEND`: contract, handler, tests and counted sync are complete.
