# Contracts: Identity — Account, AuthN, RBAC, Branch và Guardian-Child

**Feature**: `duck-002-identity`
**Date**: 2026-12-04
**Status**: Draft design contract; canonical machine-readable files are updated during implementation.

## Canonical locations

| Contract | Canonical file | Owner |
|---|---|---|
| HTTP | `contracts/openapi/components.yaml` + `generated.gen.go` | Commerce/Identity |
| Events | `contracts/asyncapi/asyncapi.yaml` | Commerce (producer), Platform (consumer) |
| gRPC read | `contracts/proto/identity/v1/identity.proto` | Commerce/Identity |
| Error codes | `contracts/openapi/components.yaml` (`x-error-codes`) | Commerce/Identity |

## Conventions

- Base URL: `/api/v1`; Identity prefix `/api/v1/identity`.
- Success envelope: `{ "message": string, "data": object|null }`.
- Errors: RFC 9457 Problem Details (`application/problem+json`), `type=about:blank`, optional `code`, `traceId`, `errors[]`.
- IDs: UUIDv7 string. Timestamps: RFC3339 with `+07:00`.
- Enums: `UPPER_SNAKE_CASE`.
- Client lists: cursor pagination (`limit`, `cursor`, `items`, `nextCursor`, `hasMore`).
- Admin tables: offset pagination (`page`, `limit`, `items`, `totalItems`).
- Auth: `Authorization: Bearer` preferred; cookie fallback `access_token`; refresh cookie `refresh_token`. BFF receives tokens in body and keeps them server-side.
- Localization: `Accept-Language: vi|en`; response `Content-Language`, `Vary: Accept-Language`.
- Idempotency: important mutations send `Idempotency-Key` (16–128 chars). See [http.md](./http.md) §7.

## Draft documents

- [http.md](./http.md) — HTTP operations, schemas, status/error mapping.
- [events.md](./events.md) — AsyncAPI event set and Platform consumer.
- [grpc.md](./grpc.md) — Identity read service.

## Implementation note

Do not add routes or events before canonical contracts are updated and generated code is committed. These drafts are traceable to `spec.md`, `plan.md`, `research.md`, and `littlecafe-docs` WF-001/BR/SR/DEC.
