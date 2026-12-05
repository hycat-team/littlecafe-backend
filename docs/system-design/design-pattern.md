# Design Patterns & Conventions

Tài liệu này quy định pattern bắt buộc cho backend LittleCafe: cách chia layer, contract, handler, auth, validation, error, persistence, DI và runtime. Đọc section liên quan trước khi implement; contract machine-readable nằm trong `contracts/`.

## 0. Quick reference

| Công việc | Section |
|---|---|
| Chia layer, mapper, helper | §1 |
| Contract, DTO, OpenAPI | §2 |
| Handler, response envelope | §3 |
| Auth, JWT cross-service | §4 |
| Validation, bind request | §5 |
| Error, Problem Details | §6 |
| Pagination | §7 |
| Idempotency | §8 |
| Repository, Unit of Work | §9 |
| Wire/DI | §10 |
| Background worker | §11 |
| Rate limiting | §12 |
| SSE/realtime | §13 |
| Logging, config | §14 |
| Constants | §15 |
| Utility packages | §16 |
| i18n | §17 |

## 1. Layering & module structure

Backend chia bốn layer với dependency một chiều: `presentation → application → domain`; `infrastructure` implement port của domain/application. Domain không import layer ngoài.

- `presentation/{handler,router,grpc,worker}`: nhận request, gọi use case, ghi response. Không chứa business logic.
- `application/{usecase,ports,dto,mapper,errors}`: orchestration; `ports` là interface ra ngoài; `mapper` chuyển entity ↔ DTO; `errors` compose `apperror`.
- `domain/{entities,repositories,constants}`: entity, repository interface, enum/constant. Không phụ thuộc layer ngoài.
- `infrastructure/persistence`: implement repository.
- Mapper entity ↔ DTO đặt trong `application/mapper`.
- Mapping application output → generated OpenAPI response đặt trong `presentation` (ví dụ `presentation/handler/response_mapper.go`).
- Helper chỉ phục vụ một use case đặt cùng package, hậu tố `_helper.go`; không tạo helper nếu chỉ bọc một biểu thức đơn giản.
- Contract liên module đặt ở `presentation/contract`, không dùng cho HTTP DTO.

## 2. Contracts & DTO

OpenAPI, AsyncAPI và protobuf trong `contracts/` là nguồn machine-readable. Sửa contract trước, generate sau; không thêm route/RPC/event trước contract.

- HTTP wire types sinh từ OpenAPI (`contracts/openapi/generated.gen.go`).
- **Rule A**:
  - handler bind generated OpenAPI request;
  - handler map sang application input trong `application/dto`;
  - use case trả application output;
  - handler map output sang generated OpenAPI response trước khi ghi envelope.
- `application/dto` chỉ chứa field use case cần; không trở thành wire contract thứ hai và không lặp schema OpenAPI.
- Manual route registration được phép khi cần per-operation auth; vẫn dùng generated model và phải có route-sync test với OpenAPI.
- URL có major version `/api/v1`; mutation quan trọng gửi `Idempotency-Key`.
- OpenAPI 3.0.3 dùng base schema `SuccessResponse`, `CursorPage`, `AdminPage`, `ProblemDetails`; resource dùng `allOf`; naming `XxxResponse`, `XxxPage`, `CreateXxxRequest`; `operationId` camelCase.
- Protobuf dùng cho gRPC; generated code commit; CI kiểm tra drift.
- `application/dto` giữ contract payload liên module, event payload, read-model/analytics và alias pagination.
- Enum/constant đặt ở `domain/constants`, không ở `dto`; list trả slice rỗng, không `nil`.
- Không tái dùng một struct cho cả API response và contract payload.

## 3. HTTP handler & response

Handler chỉ bind request, gọi use case và ghi response; lỗi trả về cho global error handler.

- Handler có chữ ký `func(c *gin.Context) error`, bọc bằng `presentation.WrapHandler`.
- Success dùng `APIResponse{message,data}` qua `presentation.Success`, `Created`, `Accepted`; dùng `Localized*` hoặc `presentation.Message` với message key.
- `message` và `data` luôn có trong envelope (trừ `204`); `data` có thể `null`.
- Delete dùng `presentation.NoContent`; `Location` dùng `CreatedWithLocation`/`AcceptedWithLocation`.
- Route public và protected đăng ký thành hai group; protected group dùng `Guard.Handle()`, route optional dùng `Guard.OptionalHandle()`.
- Mutation quan trọng gắn `IdempotencyMiddleware` sau auth (§8).
- Message key có thể nằm trong service locale bundle; handler tham chiếu symbol, không hardcode câu client-facing.

## 4. Auth & authorization

Access token là ES256 JWT. HTTP authentication xảy ra duy nhất ở OpenResty gateway:

- Gateway verify JWT + Redis `identity:auth_state:<id>`; cache miss gọi `GET /api/v1/internal/identity/auth-state/{accountId}` của Commerce (DB primary + singleflight + validate-after-set).
- Gateway set `X-User-Id`, `X-User-Roles` (base64 JSON), `X-User-Token`, `X-Gateway-Auth`; xoá mọi header `X-User-*` do client gửi.
- Service dùng `Guard.Handle()`/`Guard.OptionalHandle()`, không verify JWT/Redis; `CtxAccessToken` lấy từ `X-User-Token`. Thiếu hoặc sai `X-Gateway-Auth` → `401`.
- gRPC service-to-service vẫn verify JWT riêng bằng public key; đây là boundary khác, không dùng HTTP middleware.
- Middleware auth phụ thuộc interface `Guard`, không import Identity.
- Redis auth-state TTL = refresh token TTL; login/refresh không ghi cache; chỉ ghi khi bump hoặc cache miss. Invalidation dùng transactional outbox DEL.
- 401 challenge:
  - thiếu credential → `WWW-Authenticate: Bearer`;
  - token invalid/expired/revoked → `WWW-Authenticate: Bearer error="invalid_token"`.
- Client refresh một lần khi gặp `invalid_token`, retry request một lần; refresh fail thì logout. Không refresh khi plain `Bearer` hoặc `403`.
- Phân quyền dùng `RolesAuthorize` + branch check; RBAC không thay ownership hoặc Guardian-Child.
- Public key đọc từ file cấu hình; chỉ Commerce giữ private key.

## 5. Validation

Handler bind request bằng `shared/pkg/utils/validation` để lỗi validation được localize và map sang Problem Details thống nhất.

- `BindJSON`, `BindQuery`, `BindURI`: bind + `TranslateValidationError(ctx, err)`
  + NFC normalize.
- `TranslateValidationError` map `validator.ValidationErrors` sang `errors[]`; message lấy từ catalog `validation.*`; field label lấy từ `field.<jsonName>` (fallback humanize).
- Map `json.UnmarshalTypeError` và `http.MaxBytesReader` (`413`).
- `GetUUIDParam`, `GetStringParam`, `GetInt64Param` trả `NewBadRequest` với key `validation.param.*`.
- Validator dùng trong LittleCafe: `password_complexity`, `nfcmax`.
- Handler MUST dùng `validation.Bind*`, không gọi trực tiếp `c.ShouldBind*`.

## 6. Errors

Mọi lỗi HTTP dùng `application/problem+json` theo RFC 9457, shape tại `contracts/openapi/components.yaml`:

| Field | Bắt buộc | Ghi chú |
|---|---|---|
| `type`/`title`/`status` | có | `about:blank`; localize |
| `detail`/`instance` | không | localize; request path |
| `code` | không | mã nghiệp vụ |
| `traceId` | không | `X-Trace-ID` |
| `errors` | không | `{field,message}` |

- `code` chỉ dùng cho lỗi nghiệp vụ đã đăng ký; validation/auth/rate-limit/ internal không gán code.
- `errors[].field` dùng JSON path (`items[0].quantity`).
- `debugMessage`/`stackTrace` nằm ngoài contract, chỉ xuất hiện ngoài production.

**Constructor.** `shared/application/constants/apperror` là nguồn duy nhất:

- `New`/`NewError` nhận message key trong `shared/pkg/i18n`.
- Factory theo status: `NewBadRequest`, `NewNotFound`, `NewConflict`, `NewUnauthorized`, `NewForbidden`, `NewTooManyRequest`, `NewRequestEntityTooLarge`, `NewInternalError`, `NewServiceUnavailable`.
- `NewUpstreamUnavailable(cause)` trả 503; raw error chỉ nằm ở `Cause`.
- `Wrap`/`From` bọc lỗi ngoài thành 500; `Localize(loc)` render theo locale.

**Flow.**

1. `LocaleMiddleware` parse `Accept-Language`, lưu locale và set `Content-Language`.
2. Handler trả `error` qua `presentation.WrapHandler` → `c.Error(err)`.
3. `GlobalErrorHandler` chuyển qua `errorutils.ToAppError`, gọi `Localize`, log Zap rồi serialize Problem Details.
4. Panic được recover trong middleware; stack chỉ xuất hiện ngoài production.
5. `instance=request path`; `traceId=X-Trace-ID`; `detail` rỗng thì lấy `message`.

Router phải bật `gin.Engine.ContextWithFallback = true` để đọc locale.

**gRPC bridge.** `contracts/grpcx/errors.go` map status hai chiều và render theo locale. `code` đi qua `google.rpc.ErrorInfo.Reason` kèm `messageKey`/`locale`; field errors đi qua `google.rpc.BadRequest.FieldViolations`. Locale truyền bằng `x-littlecafe-locale`; details additive; client rẽ nhánh theo `code`, không theo message.

**Registry.** Format `<PREFIX>_<NNNN>`; prefix `IDENTITY_`, `ORDER_`, `ACTIVITY_`, `WALLET_`, `AI_`, `NOTIFICATION_`, `REPORTING_`. OpenAPI `x-error-codes` là registry duy nhất; code phải được khai báo trong operation sở hữu trước khi dùng; không tạo registry thủ công thứ hai; không tái sử dụng hoặc đánh số lại code đã phát hành. `make error-codes-check` kiểm tra OpenAPI với registry.

## 7. Pagination

Client-facing dùng cursor; bảng admin dùng offset.

- `CursorPage[T]{Items,NextCursor,HasMore}`; `AdminPage[T]{Items,Page,Limit, TotalItems}`.
- Cursor là base64 URL opaque; query `ORDER BY <sort_key> DESC, id DESC` và `WHERE (<sort_key>, id) < (?, ?)`.
- Lấy `limit+1` để suy ra `HasMore`; `NextCursor` lấy từ item cuối; cursor không trả `totalItems`.
- `limit` mặc định 20, tối đa 100; filter theo tên field; sort `-field`.
- Không dùng offset cho client-facing.

## 8. Idempotency

Mutation quan trọng phải chống replay bằng Redis.

- Middleware `IdempotencyMiddleware` đăng ký sau auth.
- Store dùng `idempotency.Store` + `RedisIdempotencyStore`.
- Key `Idempotency-Key`, opaque 16–128 ký tự; scope `userId+method+path+key`; Redis prefix `idempotency:`; TTL `idempotency.ttl_hours` (mặc định 24h).
- Thiếu key ở operation bắt buộc → `400`; key đang xử lý → `409`; payload hash khác → `409`; Redis lỗi → `503` fail closed.
- Lưu status, body, `Content-Type`; replay nguyên response; không cache `5xx`.
- Operation bắt buộc: order, booking, hold, payment, top-up, refund, withdrawal, capacity mutation; OpenAPI dùng parameter `IdempotencyKey`.

## 9. Persistence & Unit of Work

Repository và transaction đi qua interface; use case không cầm `*gorm.DB`.

- `IGenericRepository[T,ID]` có `GetByID`, `GetByIDs`, `GetAll`, `Create`, `Update`, `Delete`, `BatchUpdate`, `BatchUpdateMap`.
- `IUnitOfWork.Execute(ctx, fn)` bọc `gorm.Transaction`; transaction được bind vào context qua `db.InjectTx`/`db.GetTx`, không truyền tay.
- Repository lấy DB bằng `getDB(ctx)`: transaction trong context nếu có, ngược lại base DB. Mọi query dùng `WithContext(ctx)`.
- `GenericRepository` transaction-aware; custom query dùng `GetDB(ctx)` hoặc `GetQueryWithPreload(ctx)`; `GetAll`/`GetByIDs` trả slice rỗng.
- Outbox port nằm ở domain; implementation GORM ở `shared/infrastructure/messaging`.

```go
if err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
    if err := uc.repo.Create(txCtx, entity); err != nil {
        return err
    }
    return uc.outbox.Create(txCtx, record)
}); err != nil {
    return err
}
```

- Inbox/outbox/UoW là shared: `shared/domain/repositories/uow.go`, `shared/infrastructure/db/uow.go`, `shared/domain/repositories/outbox.go`, `shared/domain/repositories/inbox.go`, `shared/infrastructure/messaging`. Không tạo bản service-local.
- Consumer transaction: claim inbox + tạo notification trong một `IUnitOfWork.Execute`; gửi email ngoài transaction; ghi delivery outcome + `processed_at` trong transaction thứ hai. Redelivery đã `processed_at` thì ack; claim chưa processed thì retry.
- Audit `DBRecorder` dùng `getDB(ctx)`/`db.GetTx(ctx)` và nằm trong cùng transaction với business mutation + outbox.

## 10. Dependency Injection

- `internal/di/wire.go` (build tag `wireinject`) khai báo `InitializeApp`; `wire_gen.go` sinh bởi `make wire` hoặc `make wire-all` và được commit.
- `shared/provider.go` gom `ProviderSet` dùng chung; service thêm provider khi có module thật.
- Thêm hoặc bớt constructor/provider/use case phải chạy lại wire; không đổi graph thì không chạy.
- Ưu tiên provider rời cho use case/handler/router; tránh god-constructor.

## 11. Background workers

- `shared/presentation/worker.BaseWorker` quản lý `Start/Stop`, context derive và trạng thái `running`.
- `OutboxWorker` dùng `LISTEN/NOTIFY`, poll fallback 2 giây, gauge 30 giây và cleanup theo config.
- Worker nghiệp vụ implement `ModuleWorker`; goroutine nền dùng `w.Context()`.
- Worker là wrapper mỏng, delegate business logic cho use case.
- Consumer đăng ký qua `messaging.RegisterTypedHandler`.
- `RetryableError` → requeue; `PermanentError` → DLQ; lỗi không phân loại → DLQ kèm log.

## 12. Rate limiting

Hai cơ chế Redis, chọn theo ngữ nghĩa:

- **IP shield**: `RateLimitMiddleware` + `RedisTokenBucketLimiter`, key theo `ClientIP()`; atomic Lua + Redis TIME; fail-open.
- **Business quota**: `RedisRateLimiter` fixed window cho login/OTP và use case.
- Vượt hạn mức trả `429` với `error.rate_limit.exceeded` hoặc `error.login.rate_limit_exceeded`.
- Response set `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`; `429` thêm `Retry-After`.
- Config `rate_limit.*` phải dương; `ClientIP()` phải resolve đúng sau proxy.

## 13. SSE & realtime

- `presentation.InitSSE` set `text/event-stream`, `no-cache`, `keep-alive` và write deadline 90 giây.
- Event dùng `sse.Event{ID,Name,Data}`; `ID` là opaque UUIDv7; `WriteSSE` ghi `id`, `event`, `data` và flush.
- Client resume bằng `Last-Event-ID`; buffer 100 event/300 giây; heartbeat 15 giây.
- `SSERelay` subscribe Redis Pub/Sub và fan-out local; lỗi chỉ log và tăng metric.
- Redis không authoritative; endpoint SSE phải có REST fallback.

## 14. Logging & config

- `shared/pkg/logger.Interface` dùng Zap; console ở dev, JSON ở môi trường khác; file rotation qua lumberjack.
- `shared/config` load `base.yaml`, merge overlay service và env; validate khi boot.
- Service config embed `shared/config.Config`; retry dependency qua `resilience.RunStartupRetry`.

## 15. Constants

Áp dụng cho enum/domain (status, type, code, key, reason); không áp dụng message key, literal protocol bên thứ ba hoặc giá trị đã phát hành contract/DB.

- String dùng `UPPER_SNAKE_CASE`: `NEEDS_REVIEW`, `ACCESS_TOKEN`.
- Roleslug: `GUARDIAN`, `STAFF`, `MANAGER`, `ADMIN`.
- Ngoại lệ: literal protocol (`classic`, `topic`, URL, gRPC metadata `x-littlecafe-jwt`), exchange/queue/routing key, Redis prefix.
- Số không nhận `0`; `0` là zero-value/unset. Không dùng `0` đầu `iota`.
- Tham chiếu symbol, không hardcode value (trừ test wire/contract).
- Constant dùng chung đặt ở `shared/application/constants` hoặc `shared/domain/constants`; constant một service đặt trong service đó.
- Message key có thể nằm trong service locale bundle; handler dùng symbol.

## 16. Utility Packages

`shared/pkg/utils` chỉ chứa building block dùng chung:

| Package | Dùng cho |
|---|---|
| `contextutils` | `GetUserId`, `GetUserIdOptional`, `GetRoles`, `GetBranchId`, `GetAccessToken` |
| `validation` | `BindJSON`, `BindQuery`, `BindURI`; param helpers; `TranslateValidationError`; NFC; `password_complexity`, `nfcmax` |
| `errorutils` | `ToAppError`, `WrapError`, `FilterStackTraceArray`, `PrimaryStackFrame` |
| `numberutils` | `FormatBytes` |
| `sliceutils` | `IndexBy`, `UniqueUUIDs`, `UniqueAndSortStrings` |
| `jwtutils` | `ValidateTokenES256`, load EC public key; signer ở Commerce `infrastructure/security/token_service.go` |
| `cryptoutils` | `Encrypt`, `Decrypt` AES-GCM |
| `timeutils` | `BusinessLocation`, `FormatAPI`, `GetNow` (Asia/Ho_Chi_Minh) |

## 17. i18n

Phạm vi: mọi nội dung trả client (HTTP, email/SMS, notification); log nội bộ giữ English.

- `vi` mặc định, `en`; nguồn `Accept-Language`; thiếu hoặc không hỗ trợ → default locale.
- Response set `Content-Language` và `Vary: Accept-Language`.
- Catalog `shared/pkg/i18n`; bundle `locales/<locale>/<domain>.json` gồm `error`, `validation`, `field`, `success`; loader merge và chống trùng key; `Validate()` kiểm tra parity.
- Key namespace: `error.title.*`, `error.*`, `validation.*`, `field.*`, `success.*`, `notification.*`; key chung ở `keys.go`; bundle service đăng ký lúc boot.
- `LocaleMiddleware` chạy sau `GlobalErrorHandler`; error dùng `Localize`; success dùng `Localized*` hoặc `Message`; validation dùng `TranslateValidationError(ctx, err)`.
- Đọc locale bằng `i18n.FromContext(c)`; cần `ContextWithFallback=true`.
- gRPC dùng `x-littlecafe-locale`; event dùng `EventEnvelope.locale`; consumer gọi `i18n.WithLocale` trước khi render; thiếu locale dùng `vi`.
- Không hardcode câu client-facing trong handler/use case; log giữ English.
- Thêm key phải đủ `vi` và `en`; đổi message/header phải cập nhật `frontend-guide.md`.
