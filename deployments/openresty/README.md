# OpenResty gateway auth

OpenResty is the only HTTP authentication boundary. Services consume the
identity headers it forwards and never verify access tokens themselves.

## Files

- `Dockerfile`: OpenResty image with `lua-resty-jwt` (maintained fork, ES256),
  `lua-resty-hmac`, and `envsubst`.
- `lua/auth.lua`: extracts the access token, verifies ES256, reads
  `identity:auth_state:<id>`, falls back to Commerce's internal auth-state
  endpoint, and forwards identity headers.
- `auth.conf`: `access_by_lua` include plus the internal cache-miss location.
- `entrypoint.sh`: renders `*.template` files into `/etc/nginx/conf.d`, validates
  the result with `openresty -t`, then starts OpenResty.
- `lua/policy_gen.json`: generated list of public/optional route exceptions.

## Required environment

| Variable | Purpose |
|---|---|
| `JWT_PUBLIC_KEY_FILE` | PKIX PEM public key |
| `JWT_ISSUER` / `JWT_AUDIENCE` | expected JWT claims |
| `REDIS_HOST` / `REDIS_PORT` / `REDIS_PASSWORD` / `REDIS_DB` | auth-state cache |
| `GATEWAY_INTERNAL_TOKEN` | shared secret; must match `auth.internal_token` in `configs/base.yaml` and be non-empty |
| `FRONTEND_ORIGINS` | CORS allowlist, comma-separated |

## Enable

1. Build the image with the repository root as context:
   `docker build -f deployments/openresty/Dockerfile -t littlecafe/openresty-auth .`
2. Include `/etc/nginx/auth.conf` inside each `/api/v1` server block. The file
   must be included at server scope, not at http scope.
3. Set the same non-empty `GATEWAY_INTERNAL_TOKEN` for Nginx and every service.
   Services refuse to boot without it and reject identity headers without a
   matching value.

## Notes

- Route policy is generated from OpenAPI `security` into
  `lua/policy_gen.json` by `make gateway-policy`. The file lists only
  `public`/`optional` exceptions; every other route inherits the `required`
  default. Regenerate and commit the JSON whenever an operation changes.
- The gateway reads Redis; it never writes auth state. On a miss or Redis
  error it calls Commerce's internal endpoint, which owns DB access,
  singleflight, SET with TTL=refresh, and validate-after-set.
- `X-User-Token` carries the raw access token for logout and gRPC forwarding.
  Never log request headers at the edge.
- `X-Gateway-Auth` is a shared secret, not mTLS. Do not publish service ports
  outside the private network.
