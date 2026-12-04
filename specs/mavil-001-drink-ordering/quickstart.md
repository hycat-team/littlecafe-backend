# Quickstart validation — Đặt đồ uống (Drink ordering)

**Feature**: `specs/mavil-001-drink-ordering` | **Date**: 2026-12-04 |
**Plan**: [plan.md](./plan.md) | **Spec**: [spec.md](./spec.md)

Mục tiêu: cung cấp checklist chạy/verify feature sau khi implement. Không chứa
implementation code, migration hay test suite đầy đủ.

## 1. Prerequisites

- Go `>= 1.26`, Docker + Compose, GNU Make, `sh` (Git Bash/WSL).
- Local env: `make env-local` (SOPS key đã cấu hình) và `make docker-infra-up`.
- Contract generate: `make openapi-gen`.
- DB migrate: `make migrate-up svc=commerce`.
- Chạy service: `make run svc=commerce` hoặc `make docker-dev-up`.

## 2. Scoped checks trong phase

```bash
gofmt -l services/commerce/internal/modules/order
go vet ./services/commerce/internal/modules/order/...
go test -race -count=3 ./services/commerce/internal/modules/order/...
```

- Không chạy `make check` giữa phase; chỉ chạy ở close-out.
- Nếu chạm `specs/**`/`meta.json`, chạy `make team-check` (trên Windows cần
  `C:\Program Files\Git\usr\bin` trong PATH để có `echo.exe`).

## 3. Validation scenarios

### 3.1 Guardian tạo và theo dõi order

1. Login Guardian, lấy access token.
2. `POST /api/v1/order/orders` với `Idempotency-Key`, body gồm `branchId`,
   `serviceMode=TABLE_SERVICE`, `items`.
3. Kỳ vọng: `201`, `Location`, order `PENDING_PAYMENT`, price snapshot đúng.
4. `GET /api/v1/order/orders/{orderId}` → thấy order của mình.
5. Gửi lại cùng request + cùng key → replay response cũ; payload khác → `409`.

### 3.2 Payment confirmation và Staff vận hành

1. Dùng contract thanh toán ngoài để xác nhận payment (test stub/contract test).
2. Kỳ vọng: order `PAID`; chưa `PREPARING` trước xác nhận.
3. Staff đúng branch/assignment `POST .../accept` → `PREPARING`.
4. `POST .../serve` → `SERVED`; `POST .../complete` → `COMPLETED`.
5. Staff sai branch/không assignment → `403`.

### 3.3 Hủy và hoàn tiền

1. Order `PAID` trước prep; Guardian `POST .../cancel`.
2. Kỳ vọng: order `CANCELLED`, refund obligation được yêu cầu; khi credit xác
   nhận → `REFUNDED`; credit fail → vẫn `CANCELLED` và obligation còn hiệu lực.
3. Hủy order `PREPARING` → `409` (ngoài scope policy hiện tại).
4. Direct QR/cash: không credit ví; payment reference được lưu đúng.

### 3.4 Walk-in

1. Staff `POST /api/v1/order/walk-in-orders` với `Idempotency-Key`.
2. Kỳ vọng: `201`, `accountId=null`, không pre-order; payment/cash receipt do
   contract ngoài ghi nhận; không tạo top-up.

### 3.5 Phân quyền và lookup

1. Guardian A không xem/hủy order của Guardian B → `403`/`404` theo contract.
2. Manager branch A không thao tác order branch B → `403`.
3. `GET /order/orders?limit=20&status=PAID` trả cursor page đúng; filter/sort lạ
   → `400`.

## 4. Contract/DB checks

- `make openapi-gen` → generated diff sạch sau khi commit contract.
- `make migrate-up svc=commerce` trên DB rỗng; `make migrate-down svc=commerce`
  rollback được; migration idempotent.
- `make contract-lint` pass; error code mới có trong registry docs.
- `frontend-guide.md` được tạo/cập nhật nếu client surface đổi (có).

## 5. Known dependency blockers

- Menu published và payment/refund/assignment là contract ngoài feature. Trong
  lúc chưa có implementation thật, integration test dùng contract stub; E2E thật
  chỉ chạy khi dependency tương ứng hoàn tất.
- Voucher/promotion và hoàn một phần sau prep không thuộc feature này.

## 6. Validation status (2026-12-04)

- `make openapi-gen`: pass; generated types compile.
- `go test ./services/commerce/internal/modules/order/...`: pass.
- Use case tests cover create/price snapshot, cancel/refund, ownership, list scope,
  confirm payment, fulfillment, walk-in, manager scope.
- HTTP quickstart (curl) chưa chạy được vì handler/auth middleware chưa có
  (Identity dependency); E2E payment/menu cũng đang blocked bởi feature ngoài.
