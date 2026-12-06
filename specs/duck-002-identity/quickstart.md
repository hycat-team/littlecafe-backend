# Quickstart Validation: Identity

**Feature**: `duck-002-identity`
**Purpose**: Run and validate the feature end-to-end without duplicating implementation details.

## 1. Prerequisites

- Go 1.26, Docker Desktop/Compose.
- Repo root `littlecafe-backend`, branch `feat/identity`.
- Local env: `make env-local` (or existing `.env`).
- Platform email disabled locally: `EMAIL_ENABLED=false`; notification rows become `SKIPPED`.
- Google OAuth credentials only if testing real Google exchange.

## 2. Start infrastructure and migrate

```bash
make docker-infra-up
make migrate-up svc=commerce
make migrate-up svc=platform
```

Verify migrations:

```bash
make migrate-status svc=commerce
make migrate-status svc=platform
```

Expected: `identity` schema/tables in `littlecafe_commerce`; `notification` schema/tables in `littlecafe_platform`; no drift.

## 3. Seed first Admin

Set env without committing secrets:

```powershell
$env:SEED_ADMIN_EMAIL="admin@example.com"
$env:SEED_ADMIN_PASSWORD="<strong-password>"
$env:SEED_ADMIN_DISPLAY_NAME="Admin"
$env:SEED_ADMIN_PHONE="<phone>"
go run ./services/commerce/cmd/seed-admin
```

Expected:
- Account `ACTIVE`.
- Active `ADMIN` grant.
- Audit entry.
- Re-run is idempotent and does not create a second Admin if one is active.

## 4. Run services

Option A — host:

```bash
make run svc=commerce
make run svc=platform
```

Option B — full stack:

```bash
make docker-dev-up
```

Commerce HTTP local: `http://localhost:8101`; through Nginx: `http://localhost:8080`.
Platform runs its worker; email disabled locally.

## 5. Scenario 1 — Register Guardian + confirm OTP + auto-login

1. Register:

```http
POST /api/v1/identity/auth/register
{
  "email": "guardian1@example.com",
  "password": "<strong-password>",
  "displayName": "Guardian One",
  "phone": "<phone>"
}
```

Expected:
- `202`
- `data.registrationId`, `maskedEmail`, `otpExpiresInSeconds=900`, `resendAvailableInSeconds=60`
- `Location` points to `/api/v1/identity/auth/registrations/{registrationId}`
- No account created yet.

2. Read local OTP from Redis:

```bash
redis-cli GET identity:otp:reg:<registrationId>:code
```

3. Confirm:

```http
POST /api/v1/identity/auth/register/confirm-otp
{
  "registrationId": "<registrationId>",
  "otpCode": "<otp>"
}
```

Expected:
- `200`
- `TokenResponse` with access/refresh tokens.
- Account `ACTIVE` + `GUARDIAN`.
- Auto-login; profile call succeeds.
- Redis registration keys removed.

4. Negative checks:
- Confirm again → 400/410.
- Resend within 60s → 429.
- Wrong OTP 5 times → OTP invalidated; resend after cooldown.

## 6. Scenario 2 — Login, refresh, logout

1. Login:

```http
POST /api/v1/identity/auth/login
{ "email": "guardian1@example.com", "password": "<strong-password>" }
```

2. Refresh with returned refresh token:

```http
POST /api/v1/identity/auth/refresh
{ "refreshToken": "<refresh>" }
```

Expected: new access + new refresh; old refresh reused → family revoked, 401.

3. Logout current / logout-all:

```http
POST /api/v1/identity/auth/logout
POST /api/v1/identity/auth/logout-all
```

Expected: 204. Logout current only revokes the refresh family; the old access token may remain valid up to its 15-minute expiry. Logout-all bumps `token_version` and rejects the old access token.

## 7. Scenario 3 — Role, branch, cross-branch

Use seeded Admin access token.

1. Create branches A/B:

```http
POST /api/v1/identity/branches
{ "code": "BR-A", "name": "Branch A", "address": "..." }
```

2. Create/choose Manager account (self-register or invite), grant Manager at A:

```http
POST /api/v1/identity/role-grants
{ "email": "manager-a@example.com", "role": "MANAGER", "branchId": "<A>" }
```

3. Login Manager A; grant Staff at A → success; grant Staff at B → 403.
4. Manager grant Manager/Admin → 403.
5. Revoke last Admin → 409.
6. Disable branch A; branch-scoped request → 403/409; enable A; grant effective again.
7. Revoke a grant; old access token rejected; grant history still visible/audited.

## 8. Scenario 4 — Child and GuardianLink

1. Guardian1 creates Child:

```http
POST /api/v1/identity/children
{
  "nickname": "Bé Mít",
  "dateOfBirth": "2021-05-20",
  "gender": "FEMALE"
}
```

Expected: ChildProfile + GuardianLink `ACTIVE`; 201.

2. Guardian2 without link calls `GET /children/{childId}` → 403.
3. Guardian1 creates Guardian invite:

```http
POST /api/v1/identity/children/{childId}/guardian-invites
```

Expected: code + 48h expiry.

4. Guardian2 accepts code → link active; both can read.
5. Guardian1 revokes own link → Guardian2 still reads; Guardian1 403.
6. Guardian without phone attempts create Child → rejected with `IDENTITY_0013`.
7. Admin `GET /children/{childId}` → không có endpoint/không được phép; Admin chỉ `DELETE /children/{childId}/guardian-links/{linkId}` → 204; no PII in logs.

## 9. Scenario 5 — Forgot/reset password

1. Request OTP:

```http
POST /api/v1/identity/auth/forgot-password
{ "email": "guardian1@example.com" }
```

Expected: 202; OTP in Redis `identity:otp:reset:<accountId>:code`.

2. Confirm OTP → `resetToken` (15m).
3. Reset with `logoutAllDevices=false`:

Expected: password changed; existing sessions remain until expiry.

4. Reset with `logoutAllDevices=true`:

Expected: all sessions revoked.
5. Reuse reset token → 400.
6. Disabled account requests reset → 202 but no OTP.
7. Google-only account resets password → can login with password.

## 10. Scenario 6 — Account invite Staff/Manager

1. Admin creates Manager invite:

```http
POST /api/v1/identity/account-invites
{ "email": "manager-b@example.com", "role": "MANAGER", "branchId": "<B>" }
```

Expected: 201; `PENDING`; 72h; notification event/outbox.

2. Local invite token: inspect Commerce outbox payload or enable email and use test mailbox.
3. Accept as new account:

```http
POST /api/v1/identity/account-invites/accept
{
  "token": "<invite-token>",
  "displayName": "Manager B",
  "password": "<strong-password>",
  "phone": "<phone>"
}
```

Expected: account `ACTIVE` + `MANAGER` grant; no OTP; no auto-login (client logs in).

4. Accept as existing account: login with matching email, call accept with bearer + token → grant only.
5. Wrong email → 403; expired/reused → 400; disabled account → 403.
6. Resend pending → expiry +72h; accepted/revoked → 409.

## 11. Scenario 7 — Platform Notification

With `EMAIL_ENABLED=false`:
- `notification.notifications` rows have `status=SKIPPED`.
- `delivery_attempts` records `SKIPPED`.
- No email sent; no PII/token in DB.

With `EMAIL_ENABLED=true` and Brevo credentials:
- Registration/reset/unlink/invite email arrives.
- `notifications.status=SENT`, `sent_at` set.
- Brevo failure: retry; permanent → DLQ; `delivery_attempts` shows attempts.

## 12. Contract and test gates

Scoped during phases:

```bash
gofmt -l <changed-go-files>
go vet ./services/commerce/internal/modules/identity/...
go test -race -count=3 ./services/commerce/internal/modules/identity/...
go test -race -count=3 ./services/platform/internal/modules/notification/...
make openapi-lint
make buf-lint
make team-check
```

Close-out:

```bash
make check
```

Expected:
- OpenAPI/AsyncAPI/proto lint pass; generated drift clean.
- Unit + env-gated integration + race pass.
- `team-check` OK.
- No PII/credential in logs/audit/events.
- UAT-001/UAT-007 evidence captured; UAT-010 account audit validated in staging.

## 13. Performance validation (SC-008)

Use staging with a clean dataset. Run the generator on the VPS against `127.0.0.1:8443` (host network) so the measurement is server-side; a local Internet run adds network latency and is not the target measurement.

Procedure:

- Warm up 10 VUs for 20s on the profile/children/branches endpoints.
- Run 100 constant VUs for 3 minutes with 6–8s think time; keep the aggregate request rate under the gateway `limit_req` of 20 r/s.
- Add a small realistic login share: 0.1 request/s (not 1/s; Argon2id uses 64 MB per hash and is not a steady-state read workload).
- Record p95, error rate and throughput; target p95 ≤ 300 ms and <1% errors.
- Do not use a 1s think time against the default 20 r/s gateway limit; that measures the rate limiter (503s), not Identity latency.
- If load tooling/environment is unavailable, record `BLOCKED` with owner and unblock condition in `tasks.md`; do not claim pass.

Executed 2026-12-06 on staging:

- k6 `grafana/k6@sha256:3d8e5c7f1d53ec59408c2ffbd9943602a0985ffcbd4a2430ec00f3ffca89796e`, host network, `staging-api.littlecafe.kids` mapped to `127.0.0.1`.
- 100 VUs / 3m, 2,785 requests, 13.30 req/s, 0% failures, 0 Commerce restarts.
- p95 18.42 ms overall; p95 15.93 ms for reads; max read 112.11 ms.
- Staging runtime services are at 128m (Commerce, Experience, Platform, AI); the earlier 96m limit restarted Commerce under UAT load and was raised to match production.
- One-off setup login took 5.04 s on cold start; it is outside the 100-VU p95. Revisit Argon2/memory headroom if login tail latency becomes a concern.

## 14. Retention/backup verification (SC-012)

Verify and record:

- Audit retention 2 years (`admin.audit_retention_months: 24`): `AuditRetentionWorker` chạy mỗi `admin.audit_cleanup_interval_minutes` (mặc định 60) và xóa theo batch `admin.audit_cleanup_batch_size` (mặc định 500). Worker được wire trong Commerce, nơi sở hữu `audit_log`.
- Financial records 5 years (Wallet/Order owner; no deletion by Identity).
- Backup retention 30 days (operations runbook).

## 15. Notes

- Do not use production data.
- Do not log/commit OTP, reset token, invite token, email, phone.
- If Redis is unavailable, Identity auth falls back to DB for auth state; OTP flows return 503.
- If Platform consumer is down, outbox retries; user can resend after cooldown.
- Google real exchange requires valid OAuth client and redirect URI allowlist; otherwise use unit/integration tests with a fake provider.

## 16. Close-out evidence (2026-12-05, staging updated 2026-12-06)

- Local disposable PostgreSQL (`TEST_DATABASE_DSN` set): `make check` passed; business coverage 80.3%.
- Scoped phase gates: `gofmt`, `go vet`, `go test -race -count=3`, `make team-check` passed for Commerce and Platform phases.
- Contract/codegen: `make check` includes `generate-check` and `contract-lint`; both passed.
- PII redaction: identity audit-detail test and Platform notification-row test passed.
- Local targeted E2E rerun (2026-12-05): audit persistence, PII-free logs, PKCE exchange, per-service mTLS contact authorization, shared inbox dedupe, VI/EN emails (registration, reset, unlink, invite) and audit retention all passed. 4 emails sent; total 34/50 events.
- T122 staging quickstart: **PASS (2026-12-06)** — 205/205 checks passed on `staging-api.littlecafe.kids:8443`; account/branch/child/link/invite/session/reset/Google-unlink flows, four notification templates, VI/EN locales, audit actions and PII-free outbox/audit/log checks all passed. Real Brevo delivery to the dedicated UAT mailbox was confirmed.
- T122 staging fixes: rotated the stale mTLS set from the legacy `service-client` to per-service `platform-client`/`commerce-client` certs using `deployments/scripts/rotate-mtls-certs.sh`; reloaded nginx after recreating Commerce; raised the staging runtime `mem_limit` from 96m to 128m (Commerce, Experience, Platform, AI) in `deployments/docker-compose.staging.yml`.
- T123 SC-008 load test: **PASS (2026-12-06)** — 100 VUs / 3m, 13.30 req/s, 0% failures, p95 18.42 ms overall and 15.93 ms for reads, 0 Commerce restarts; profile respects the gateway 20 r/s with 6–8s think time.
- Seed-admin hardening (2026-12-06): `identity.admin.seed` audit row in the same transaction; success log no longer includes email; `main_test.go` covers create/idempotent/existing-account/audit-failure/hasher-failure.
- mTLS lifecycle automation (2026-12-06): stable CA + `ensure-certs.sh`/`certs-check.sh`/`cert-rollout.sh`/`certs-maintenance.sh`; staging forced-renewal passed; production pre-provisioned all four per-service client certs (`commerce-client`, `experience-client`, `ai-client`, `platform-client`) from the existing CA. See `docs/operations/certificates.md`.
- T125 retention: policy is audit 2 years, financial 5 years, backup 30 days. `AuditRetentionWorker` (D-08) is implemented and wired in Commerce; it deletes audit rows older than 24 months in bounded batches. Financial 5-year deletion remains Wallet/Order ownership and backup 30-day remains the operations runbook.
- UAT-001/UAT-007 identity paths are covered by feature tests; UAT-010 account audit was validated in staging on 2026-12-06.
- No production data was used; staging used dedicated UAT accounts and a dedicated mailbox.
