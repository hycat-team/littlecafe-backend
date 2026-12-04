# Data Model: Identity — Account, AuthN, RBAC, Branch và Guardian-Child

**Feature**: `duck-002-identity`
**Date**: 2026-12-04
**Source**: `spec.md`, `research.md`, `littlecafe-docs/architecture/ERD.md`, DEC-013/014/021/025.

## 1. Ownership và schema

| Dữ liệu | Service | Schema | Ghi chú |
|---|---|---|---|
| Account, external identity, branch, role grant, child, guardian link, refresh session, account invite | Commerce/Identity | `identity` | Không module/service khác đọc trực tiếp |
| Notification, delivery attempt | Platform/Notification | `notification` | Không lưu email/OTP/token |
| Audit | Commerce/Identity, Platform | `public.audit_log` | Bảng bootstrap hiện có |
| Outbox/inbox | Commerce, Platform | `public` | Bảng bootstrap hiện có |

Không có FK xuyên database/service. ID giữa service chỉ là UUID + snapshot/DTO tối thiểu.

## 2. Commerce/Identity tables

### 2.1. `identity.accounts`

| Column | Type | Constraints | Notes |
|---|---|---|---|
| `id` | `uuid` | PK | UUIDv7 sinh ở application |
| `created_at` | `timestamptz` | not null | |
| `updated_at` | `timestamptz` | not null | |
| `email` | `text` | not null | Lưu lowercase, max 254 |
| `password_hash` | `text` | null | Argon2id; null cho Google-only |
| `display_name` | `text` | not null | 2–100 |
| `phone` | `text` | null | Guardian/invite; không unique |
| `status` | `text` | not null, check `ACTIVE|DISABLED` | Mặc định `ACTIVE` |
| `token_version` | `bigint` | not null, default 0 | Tăng khi grant/revoke/status/password |

Indexes:
- unique `lower(email)`.
- index `(status)`.
- check `email <> ''`, `display_name <> ''`.

Không lưu `email_verified_at`, `must_change_password`, `last_login_at`, `deleted_at`, `pseudonymized_at`.

### 2.2. `identity.account_identities`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null |
| `account_id` | `uuid` | FK accounts, not null |
| `provider` | `text` | not null, check `GOOGLE` |
| `provider_user_id` | `text` | not null |

Indexes:
- unique `(provider, provider_user_id)`.
- unique `(account_id, provider)`.

### 2.3. `identity.branches`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null |
| `updated_at` | `timestamptz` | not null |
| `code` | `text` | not null, unique, immutable |
| `name` | `text` | not null |
| `address` | `text` | null |
| `phone` | `text` | null |
| `status` | `text` | not null, check `ACTIVE|DISABLED` |
| `created_by` | `uuid` | FK accounts |
| `disabled_at` | `timestamptz` | null |

Indexes:
- unique `code`.
- index `(status)`.

### 2.4. `identity.account_role_grants`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null (grant time) |
| `account_id` | `uuid` | FK accounts, not null |
| `role_slug` | `text` | not null, check `GUARDIAN|STAFF|MANAGER|ADMIN` |
| `branch_id` | `uuid` | FK branches, null |
| `granted_by` | `uuid` | FK accounts, null (system/self-register) |
| `revoked_at` | `timestamptz` | null |
| `revoked_by` | `uuid` | FK accounts, null |
| `reason` | `text` | null |

Checks:
```sql
CHECK (
  (role_slug IN ('STAFF','MANAGER') AND branch_id IS NOT NULL)
  OR (role_slug IN ('GUARDIAN','ADMIN') AND branch_id IS NULL)
)
```

Partial unique active:
```sql
CREATE UNIQUE INDEX uq_active_grant_no_branch
ON identity.account_role_grants (account_id, role_slug)
WHERE revoked_at IS NULL AND branch_id IS NULL;

CREATE UNIQUE INDEX uq_active_grant_branch
ON identity.account_role_grants (account_id, role_slug, branch_id)
WHERE revoked_at IS NULL AND branch_id IS NOT NULL;
```

Indexes:
- `(account_id)`.
- `(branch_id, role_slug) WHERE revoked_at IS NULL`.

### 2.5. `identity.child_profiles`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null |
| `updated_at` | `timestamptz` | not null |
| `nickname` | `text` | not null, 1–50 |
| `date_of_birth` | `date` | not null | App validation: not future |
| `gender` | `text` | not null, check `MALE|FEMALE|OTHER|UNSPECIFIED` |
| `status` | `text` | not null, check `ACTIVE|DELETED`; default `ACTIVE` |
| `created_by` | `uuid` | FK accounts, not null |

Indexes:
- `(status)`.

No full name, email, phone, avatar, address.

### 2.6. `identity.guardian_links`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null |
| `guardian_id` | `uuid` | FK accounts, not null |
| `child_id` | `uuid` | FK child_profiles, not null |
| `revoked_at` | `timestamptz` | null |

Partial unique active pair:
```sql
CREATE UNIQUE INDEX uq_active_guardian_link
ON identity.guardian_links (guardian_id, child_id)
WHERE revoked_at IS NULL;
```

Indexes:
- `(child_id) WHERE revoked_at IS NULL`.
- `(guardian_id) WHERE revoked_at IS NULL`.

### 2.7. `identity.refresh_sessions`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null |
| `account_id` | `uuid` | FK accounts, not null |
| `family_id` | `uuid` | not null |
| `token_digest` | `text` | not null, unique |
| `expires_at` | `timestamptz` | not null |
| `rotated_at` | `timestamptz` | null |
| `revoked_at` | `timestamptz` | null |

Indexes:
- unique `token_digest`.
- `(account_id)`.
- `(family_id)`.
- `(expires_at)`.

Active: `rotated_at IS NULL AND revoked_at IS NULL AND expires_at > now()`.

### 2.8. `identity.account_invites`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null |
| `email` | `text` | not null, lowercase |
| `role_slug` | `text` | not null, check `STAFF|MANAGER` |
| `branch_id` | `uuid` | FK branches, not null |
| `invited_by` | `uuid` | FK accounts, not null |
| `token_digest` | `text` | not null, unique |
| `expires_at` | `timestamptz` | not null |
| `status` | `text` | not null, check `PENDING|ACCEPTED|REVOKED` |
| `accepted_at` | `timestamptz` | null |
| `accepted_by` | `uuid` | FK accounts, null |
| `revoked_at` | `timestamptz` | null |

Indexes:
- unique `token_digest`.
- `lower(email)`.
- `(status, expires_at)`.
- `(branch_id, role_slug)`.

Expired: `status = 'PENDING' AND expires_at <= now()` (API maps to `EXPIRED`; DB status remains PENDING).

## 3. Platform/Notification tables

### 3.1. `notification.notifications`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null |
| `message_id` | `uuid` | not null, unique (event messageId) |
| `registration_id` | `uuid` | null |
| `account_id` | `uuid` | null |
| `invite_id` | `uuid` | null |
| `channel` | `text` | not null, check `EMAIL` |
| `template` | `text` | not null |
| `locale` | `text` | not null, check `vi|en` |
| `status` | `text` | not null, check `PENDING|SENT|FAILED|SKIPPED` |
| `attempts` | `int` | not null, default 0 |
| `last_error` | `text` | null |
| `sent_at` | `timestamptz` | null |

Indexes:
- unique `message_id`.
- `(status, created_at)`.

### 3.2. `notification.delivery_attempts`

| Column | Type | Constraints |
|---|---|---|
| `id` | `uuid` | PK |
| `created_at` | `timestamptz` | not null |
| `notification_id` | `uuid` | FK notifications, not null |
| `attempt_no` | `int` | not null |
| `provider` | `text` | not null |
| `provider_message_id` | `text` | null |
| `status` | `text` | not null, check `SENT|FAILED|SKIPPED` |
| `error_code` | `text` | null |

No email, OTP, reset token, invite token stored.

## 4. Redis keys

| Purpose | Key | TTL | Value |
|---|---|---|---|
| Registration data | `identity:reg:<registrationId>` | 15m | JSON register data (password hash) |
| Registration email index | `identity:reg:email:<sha256(email)>` | 15m | registrationId |
| Registration OTP | `identity:otp:reg:<registrationId>:code` | 15m | 6-digit |
| Registration attempts | `identity:otp:reg:<registrationId>:attempts` | 15m | int |
| Registration cooldown | `identity:otp:reg:<registrationId>:cooldown` | 60s | `1` |
| Reset OTP | `identity:otp:reset:<accountId>:code` | 15m | 6-digit |
| Reset attempts/cooldown | `identity:otp:reset:<accountId>:attempts`, `:cooldown` | 15m/60s | int/`1` |
| Reset token | `identity:reset_token:<sha256(token)>` | 15m | accountId |
| Google unlink OTP | `identity:otp:google_unlink:<accountId>:code` | 15m | 6-digit |
| Google unlink attempts/cooldown | `...:attempts`, `...:cooldown` | 15m/60s | |
| Auth state cache | `identity:auth_state:<accountId>` | 1h | JSON `{ver,status}` |
| Guardian invite | `identity:guardian_invite:<sha256(code)>` | 48h | JSON `{childId,createdBy}` |
| Access-token blacklist | `blacklist:token:<jti>` | until exp | `revoked` |

Không lưu refresh session trong Redis; không lưu OTP/reset token trong Postgres.

## 5. State transitions

### Account

```text
ACTIVE ──disable──▶ DISABLED ──enable──▶ ACTIVE
```

- Disable: revoke all refresh sessions, bump token_version, delete auth cache.
- Enable: account login được; session cũ không tự khôi phục.
- `DELETED` deferred.

### Branch

```text
ACTIVE ──disable──▶ DISABLED ──enable──▶ ACTIVE
```

- Disable: chặn grant mới/request branch-scoped; grant cũ giữ nguyên.
- Enable: grant cũ tự động hiệu lực lại.

### RoleGrant

```text
ACTIVE (revoked_at NULL) ──revoke──▶ REVOKED (revoked_at set)
```

- Không update role/branch; revoke + create grant mới nếu cần.
- Last-admin guard khi revoke ADMIN cuối cùng.

### GuardianLink

```text
ACTIVE (revoked_at NULL) ──revoke──▶ REVOKED
```

- Revoke một link không ảnh hưởng Guardian khác.
- Không còn link active: ChildProfile vẫn giữ; retention deferred.

### RefreshSession

```text
ACTIVE ──rotate──▶ ROTATED (rotated_at set) ──reuse──▶ family revoked
ACTIVE ──logout/disable──▶ REVOKED (revoked_at set)
ACTIVE ──expiry──▶ EXPIRED
```

### AccountInvite

```text
PENDING ──accept──▶ ACCEPTED (accepted_at/by set)
PENDING ──revoke──▶ REVOKED (revoked_at set)
PENDING + expires_at <= now() ──▶ EXPIRED (derived, not stored)
```

Resend: PENDING only; `expires_at = now() + 72h`; token/digest unchanged.

## 6. Validation rules

- Email: valid, lowercase, unique, max 254.
- Password: min 8/max 128, uppercase/lowercase/digit/special (existing validator).
- Display name: 2–100.
- Phone: 9–15 digits, optional `+`; required for Guardian self-register and invite accept; Google can complete before Child.
- Branch code: uppercase slug, unique, immutable.
- Role/branch consistency as check constraint.
- Child nickname 1–50; DOB not future; gender enum.
- Invite role only STAFF/MANAGER; branch active.
- Refresh token digest unique; rotation/reuse.
- Audit metadata only IDs/roles/branch/reason; no PII/credential.

## 7. Migration plan

Commerce:
- `make migrate-create svc=commerce name=identity_core`
- File `YYYYMMDDHHMMSS_identity_core.sql` tạo schema `identity`, tables, constraints, indexes.
- Không sửa migration đã áp dụng; chạy trên DB rỗng.

Platform:
- `make migrate-create svc=platform name=notification_identity`
- File `YYYYMMDDHHMMSS_notification_identity.sql` tạo schema `notification`, tables, indexes.

Both:
- Goose Up/Down; Down drop tables theo thứ tự FK.
- `DB_MIGRATE_ON_START` local; production migration job.
- `audit_log`, `outbox_records`, `inbox_messages` đã có từ bootstrap.
