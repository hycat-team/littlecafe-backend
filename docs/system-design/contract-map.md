# Contract Map

Nguồn chuẩn cho ownership và trạng thái của contract. Không chép schema; luôn link tới file canonical trong `contracts/`.

## 1. Nguồn contract

| Loại | Canonical | Generated | Ghi chú |
|---|---|---|---|
| HTTP | `contracts/openapi/components.yaml` | `contracts/openapi/generated.gen.go` | oapi-codegen strict server |
| Event | `contracts/asyncapi/asyncapi.yaml` | — | AsyncAPI + JSON Schema |
| gRPC | `contracts/proto/<service>/v1/*.proto` | `*.pb.go` | buf |
| Helper | `contracts/grpcx/` | — | dial, metadata, mTLS, error bridge |

## 2. Template cho module mới

Khi module bắt đầu có contract, thêm một dòng vào bảng module index và copy bảng surface bên dưới vào cuối file:

| Service / Module | Owner | Surfaces |
|---|---|---|
| `<service>/<module>` | `<owner>` | HTTP / Events / gRPC / In-process |

| Surface | Contract | Status | Notes |
|---|---|---|---|
| HTTP | `<path>` | `<Implemented / None>` | `<prefix, operation count>` |
| Events | `<path>` | `<Implemented / None>` | `<routing keys, queue>` |
| gRPC | `<path>` | `<Implemented / None>` | `<service, RPC count>` |
| In-process | `<path>` | `<Implemented / None>` | `<reader interfaces>` |

## 3. Module index

| Service / Module | Owner | Surfaces |
|---|---|---|
| Commerce/Identity | Commerce/Identity | HTTP, events, gRPC, in-process |
| Platform/Notification | Platform/Notification | events (consumer) |

## 4. Commerce/Identity

| Surface | Contract | Status | Notes |
|---|---|---|---|
| HTTP | `contracts/openapi/components.yaml` | Implemented | 46 operations: auth 17, accounts 8, role grants 3, branches 6, children 7, account invites 5 |
| Events | `contracts/asyncapi/asyncapi.yaml` | Implemented | 4 routing keys: registration OTP, password reset OTP, Google unlink OTP, account invite |
| gRPC | `contracts/proto/identity/v1/identity.proto` | Implemented | `IdentityReadService`, 8 RPCs |
| In-process | `services/commerce/internal/modules/identity/presentation/contract/` | Implemented | `AccountReader`, `BranchReader` |

## 5. Platform/Notification

| Surface | Contract | Status | Notes |
|---|---|---|---|
| HTTP | — | None | No public HTTP contract |
| Events | `contracts/asyncapi/asyncapi.yaml` | Implemented | Consumer queue `platform.notification.identity`, 4 routing keys, DLQ |
| gRPC | — | None | — |
| In-process | — | None | — |

## 6. Quy tắc cập nhật

| Quy tắc | Nội dung |
|---|---|
| Contract-first | Không thêm route/RPC/event trước contract; generated code phải khớp. |
| Ownership | Module owner cập nhật đúng section của module mình; không thêm section cho module chưa có contract. |
| No duplication | Không chép schema/field vào file này; chỉ ghi path, status và số liệu kiểm chứng. |
| Generated | `generated.gen.go`/`*.pb.go` được commit; CI kiểm tra drift. |
