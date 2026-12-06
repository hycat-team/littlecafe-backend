# Frontend Integration Guide — Đặt đồ uống (Drink ordering)

## 1. Summary

- Feature/spec: `specs/mavil-001-drink-ordering/`
- Requirement/workflow: `UR-002`, `WF-002`, `BR-010..BR-019`, `DEC-015`, `DEC-016`, `DEC-018`
- Handoff status: **READY_FOR_FRONTEND**
- Canonical contracts: `contracts/openapi/components.yaml` (OpenAPI 3.0.3), `contracts/openapi/generated.gen.go`
- Counts: new endpoints **8** · changed 0 · removed 0 · events 0 · DTOs **8** · JSON fields **39**

HTTP handlers, gateway identity middleware, RBAC and route-sync tests are in place;
see `services/commerce/internal/modules/order/presentation/`.

## 2. Authentication and behavior

- Authentication/authorization: `bearerAuth` hoặc cookie `access_token`; role
  `GUARDIAN` (owner), `STAFF`/`MANAGER` (branch grant). Cross-branch/không quyền
  trả `403`; lookup không thấy/không thuộc quyền trả `404`.
- Multi-role: account vừa `GUARDIAN` vừa `STAFF`/`MANAGER` mặc định nhận order cá
  nhân ở `listOrders`; truyền `branchId` thuộc grant để xem order của branch đó.
- Idempotency: bắt buộc `Idempotency-Key` cho `createOrder`, `cancelOrder`,
  `createWalkInOrder`; thiếu key `400`, payload khác `409`, Redis lỗi `503`.
- Pagination: cursor cho `listOrders` (`limit` 20/max 100, `cursor` opaque,
  `ORDER BY createdAt DESC, id DESC`); không offset.
- Realtime/SSE: N/A.

## 3. Endpoints

| Method | Path | Status | Before → After |
|---|---|---|---|
| GET | `/api/v1/order/orders` | new | — |
| POST | `/api/v1/order/orders` | new | — |
| GET | `/api/v1/order/orders/{orderId}` | new | — |
| POST | `/api/v1/order/orders/{orderId}/cancel` | new | — |
| POST | `/api/v1/order/orders/{orderId}/accept` | new | — |
| POST | `/api/v1/order/orders/{orderId}/serve` | new | — |
| POST | `/api/v1/order/orders/{orderId}/complete` | new | — |
| POST | `/api/v1/order/walk-in-orders` | new | — |

Success/error: `200` đọc/action; `201` + `Location` cho create; `400`, `401`,
`403`, `404`, `409`, `429`, `500`, `503` dùng `ProblemDetails`.

## 4. Events

Không có event mới trong feature này.

| Topic / routing key | Payload summary | Status | Before → After |
|---|---|---|---|
| — | — | — | — |

## 5. Client-facing DTOs

Canonical schemas: `Order`, `OrderLine`, `OrderPageData`, `OrderEnvelope`,
`OrderPageEnvelope`, `CreateOrderRequest`, `CreateOrderItem`,
`CreateWalkInOrderRequest`.

| DTO | Field | Type | Status | Before → After |
|---|---|---|---|---|
| Order | id | uuid | new | — |
| Order | branchId | uuid | new | — |
| Order | accountId | uuid, nullable | new | — |
| Order | serviceMode | enum | new | — |
| Order | status | enum | new | — |
| Order | subtotal | integer int64 | new | — |
| Order | total | integer int64 | new | — |
| Order | pickupSlotId | uuid | new | - |
| Order | pickupSlotStart | date-time | new | - |
| Order | pickupSlotEnd | date-time | new | - |
| Order | pickupReservationId | uuid | new | - |
| Order | paymentMethod | enum | new | — |
| Order | paymentReference | string | new | — |
| Order | paidAt | date-time | new | — |
| Order | cancelledAt | date-time | new | — |
| Order | refundRequestedAt | date-time | new | — |
| Order | refundedAt | date-time | new | — |
| Order | lines | OrderLine[] | new | — |
| Order | createdAt | date-time | new | — |
| Order | updatedAt | date-time | new | — |
| OrderLine | id | uuid | new | — |
| OrderLine | menuItemId | uuid | new | — |
| OrderLine | itemName | string | new | — |
| OrderLine | unitPrice | integer int64 | new | — |
| OrderLine | quantity | integer | new | — |
| OrderLine | lineTotal | integer int64 | new | — |
| OrderPageData | items | Order[] | new | — |
| OrderPageData | nextCursor | string | new | — |
| OrderPageData | hasMore | boolean | new | — |
| CreateOrderRequest | branchId | uuid | new | — |
| CreateOrderRequest | serviceMode | enum | new | — |
| CreateOrderRequest | paymentMethod | enum | new | — |
| CreateOrderRequest | pickupSlotId | uuid | new | - |
| CreateOrderRequest | items | CreateOrderItem[] | new | - |
| CreateOrderItem | menuItemId | uuid | new | — |
| CreateOrderItem | quantity | integer | new | — |
| CreateWalkInOrderRequest | branchId | uuid | new | — |
| CreateWalkInOrderRequest | paymentMethod | enum | new | — |
| CreateWalkInOrderRequest | items | CreateOrderItem[] | new | — |

## 6. Enums

| Enum | Value | Status |
|---|---|---|
| OrderStatus | `PENDING_PAYMENT` | new |
| OrderStatus | `PAID` | new |
| OrderStatus | `PREPARING` | new |
| OrderStatus | `SERVED` | new |
| OrderStatus | `COMPLETED` | new |
| OrderStatus | `CANCELLED` | new |
| OrderStatus | `REFUNDED` | new |
| ServiceMode | `TABLE_SERVICE` | new |
| ServiceMode | `COUNTER_COLLECTION` | new |
| ServiceMode | `PRE_ORDER` | new |
| ServiceMode | `WALK_IN` | new |
| PaymentMethod | `WALLET` | new |
| PaymentMethod | `DIRECT_QR` | new |
| PaymentMethod | `CASH` | new |

## 7. Errors and compatibility

- Problem Details/error codes: `ORDER_0001` invalid state, `ORDER_0002` not
  cancellable, `ORDER_0003` menu item unavailable, `ORDER_0004` pickup slot
  unavailable; khai báo tại OpenAPI `x-error-codes`.
- Migration/compatibility: additive endpoints/DTOs; không breaking.
- Test evidence: `make openapi-gen` pass; handler/contract tests pass in
  `go test -race ./services/commerce/internal/modules/order/...`; route-sync test
  `order_router_test.go` matches all 8 routes to `contracts/openapi/components.yaml`.

## 8. Sync checklist

- [x] Every JSON field the feature's DTOs emit appears above (count: 39)
- [x] Every value of every enum compared against its source constant block, in
      both directions (count: 14)
- [x] Every route compared after normalizing path params (`:param` vs `{param}`)
      (count: 8)
- [x] Every HTTP status claimed above is one the handler can actually return
      (count: 10)

`READY_FOR_FRONTEND`: contract, handler, tests and counted sync are complete.
