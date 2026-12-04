# Contract design — Order API (feature)

**Feature**: `specs/mavil-001-drink-ordering` | **Date**: 2026-12-04 |
**Canonical contract**: `contracts/openapi/components.yaml` (cập nhật ở phase implement)

Tài liệu này là thiết kế operation/schema để review. Canonical machine-readable
vẫn là `contracts/openapi/components.yaml`; không copy schema vào prose khi đã có
contract.

## 1. Nguyên tắc

- Base path `/api/v1`; prefix service `/order`; resource số nhiều kebab-case.
- Response thành công dùng envelope `{message, data}`; lỗi RFC 9457.
- Mutation quan trọng dùng `Idempotency-Key`.
- Auth: `bearerAuth` hoặc cookie `access_token`; trả `Content-Language` +
  `Vary: Accept-Language`.
- Cursor pagination cho danh sách; không offset cho client-facing.
- Payment/refund/menu là contract ngoài feature; order không tự định nghĩa
  endpoint provider.

## 2. Operations

| operationId | Method + path | Actor | Idempotency | Success |
|---|---|---|---|---|
| `listOrders` | `GET /api/v1/order/orders` | GUARDIAN (own), STAFF/MANAGER (branch) | Không | `200` |
| `getOrder` | `GET /api/v1/order/orders/{orderId}` | Owner / Staff/Manager branch | Không | `200` |
| `createOrder` | `POST /api/v1/order/orders` | GUARDIAN | Có | `201` + `Location` |
| `createWalkInOrder` | `POST /api/v1/order/walk-in-orders` | STAFF | Có | `201` + `Location` |
| `cancelOrder` | `POST /api/v1/order/orders/{orderId}/cancel` | GUARDIAN owner / MANAGER branch | Có | `200` |
| `acceptOrder` | `POST /api/v1/order/orders/{orderId}/accept` | STAFF assignment | Không | `200` |
| `serveOrder` | `POST /api/v1/order/orders/{orderId}/serve` | STAFF assignment | Không | `200` |
| `completeOrder` | `POST /api/v1/order/orders/{orderId}/complete` | STAFF assignment | Không | `200` |

Ghi chú:
- Payment initiation/confirmation và cash receipt thuộc contract thanh toán ngoài
  feature; order nhận kết quả qua port/event và cập nhật `PAID`/`REFUNDED`.
- Không thêm endpoint menu trong feature này; menu là contract đọc từ feature Menu.

## 3. Query/params

`listOrders`:
- `limit` (int, default 20, max 100), `cursor` (opaque).
- `status` (multi-value), `branchId` (Staff/Manager), `accountId` (Guardian own
  hoặc Manager branch nếu contract cho phép — không vượt quyền).
- Sort mặc định `createdAt DESC, id DESC`; filter/sort lạ → `400`.

`getOrder`:
- `orderId` UUID path param.
- Trả `404` nếu không tồn tại/không có quyền (không lộ tồn tại).

## 4. Schemas (tóm tắt field)

### `ServiceMode`
`TABLE_SERVICE | COUNTER_COLLECTION | PRE_ORDER | WALK_IN`

### `OrderStatus`
`PENDING_PAYMENT | PAID | PREPARING | SERVED | COMPLETED | CANCELLED | REFUNDED`

### `OrderLineResponse`
`id`, `menuItemId`, `itemName`, `unitPrice`, `quantity`, `lineTotal`

### `OrderResponse`
`id`, `branchId`, `accountId?`, `serviceMode`, `status`, `subtotal`, `total`,
`pickupSlotId?`, `pickupSlotStart?`, `pickupSlotEnd?`, `pickupReservationId?`,
`paymentMethod?`, `paymentReference?`, `paidAt?`, `cancelledAt?`,
`refundRequestedAt?`, `refundedAt?`, `lines[]`, `createdAt`, `updatedAt`

### `OrderPage`
`allOf CursorPage` với `items: OrderResponse[]`

### `CreateOrderRequest`
`branchId`, `serviceMode`, `paymentMethod`
(`WALLET | DIRECT_QR | CASH`), `pickupSlotId?`, `items[{menuItemId, quantity}]`
- Không nhận `total`/`unitPrice` từ client; server lấy price snapshot.
- `PRE_ORDER` bắt buộc `pickupSlotId` published; server reserve slot + snapshot
  start/end từ Menu contract. `WALK_IN` không dùng operation này.
- Reserve/release capacity là internal Menu contract, không phải HTTP public;
  release khi cancel/fail/expire.

### `CreateWalkInOrderRequest`
`branchId`, `items[{menuItemId, quantity}]`, `paymentMethod?`
(`CASH | DIRECT_QR` — nếu payment contract yêu cầu; order không tự xử lý provider).

## 5. Lỗi nghiệp vụ dự kiến (đăng ký trước khi dùng)

| Code | Điều kiện | HTTP |
|---|---|---|
| `ORDER_0001` | Order ở trạng thái không cho phép thao tác | `409` |
| `ORDER_0002` | Hủy không đủ điều kiện (sau prep/không thuộc quyền) | `409`/`403` |
| `ORDER_0003` | Menu item không còn phục vụ/không thuộc branch | `409`/`400` |
| `ORDER_0004` | Pickup slot không hợp lệ/hết chỗ (theo contract Menu) | `409` |

- Validation/auth/branch/ownership/rate-limit/internal không gán `code`.
- Khai báo trong OpenAPI `x-error-codes` của operation sở hữu, cùng PR contract,
  trước khi dùng trong code.

## 6. Status codes

`200` đọc/action đồng bộ; `201` + `Location` cho create; `400` validation;
`401` chưa auth; `403` sai quyền/branch; `404` không thấy; `409` state/idempotency;
`429` rate limit; `500` internal; `503` dependency không sẵn sàng.

## 7. Compatibility

- Thêm operation/schema là additive; không đổi shape base `SuccessResponse`,
  `CursorPage`, `ProblemDetails`.
- Nếu phải đổi field/enum đã publish: ghi before → after trong
  `frontend-guide.md`, bump theo API convention, không sửa lịch sử.
