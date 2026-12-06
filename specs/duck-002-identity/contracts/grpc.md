# gRPC Contract: Identity Read Service

**Feature**: `duck-002-identity`
**Owner**: Commerce/Identity
**Canonical file**: `contracts/proto/identity/v1/identity.proto`
**Package**: `littlecafe_backend.identity.v1`
**Status**: Draft; canonical proto updated and generated during implementation.

## 1. Purpose

Read-only cross-service contract for:

- Order/Wallet (in-process module contract may be used instead of gRPC inside Commerce).
- Experience/Activity: branch, GuardianLink, child snapshot.
- AI: authorized account/GuardianLink/child reads.
- Platform/Notification: email contact for OTP/invite delivery.
- Any service needing token version/status.

No mutation RPCs. Mutations go through events or owner use cases.

## 2. Service

```proto
service IdentityReadService {
  rpc GetAccount(GetAccountRequest) returns (AccountSummary);
  rpc GetBranch(GetBranchRequest) returns (BranchSummary);
  rpc CheckGuardianLink(CheckGuardianLinkRequest) returns (CheckGuardianLinkResponse);
  rpc GetChildProfile(GetChildProfileRequest) returns (ChildSnapshot);
  rpc GetAccountContact(GetAccountContactRequest) returns (AccountContact);
  rpc GetAccountInviteContact(GetAccountInviteContactRequest) returns (AccountInviteContact);
  rpc GetRegistrationContact(GetRegistrationContactRequest) returns (RegistrationContact);
  rpc GetAccountAuthState(GetAccountAuthStateRequest) returns (AccountAuthState);
}
```

## 3. Messages

### AccountSummary

```proto
message AccountSummary {
  string id = 1;
  string display_name = 2;
  AccountStatus status = 3;
}
```

No email/phone/password/role history.

### BranchSummary

```proto
message BranchSummary {
  string id = 1;
  string code = 2;
  string name = 3;
  BranchStatus status = 4;
}
```

### ChildSnapshot

```proto
message ChildSnapshot {
  string id = 1;
  string nickname = 2;
  string date_of_birth = 3; // YYYY-MM-DD
  Gender gender = 4;
  ChildStatus status = 5;
}
```

### AccountContact

```proto
message AccountContact {
  string account_id = 1;
  string email = 2;
  string display_name = 3;
  string locale = 4; // optional preference; event locale wins
}
```

- PII internal only; no logging.
- Chỉ Platform/Notification được dùng cho email.

### AccountInviteContact

```proto
message AccountInviteContact {
  string invite_id = 1;
  string email = 2;
}
```

### RegistrationContact

```proto
message RegistrationContact {
  string registration_id = 1;
  string email = 2;
  string locale = 3;
}
```

- Reads Redis pending registration; expired → NOT_FOUND.

### AccountAuthState

```proto
message AccountAuthState {
  string account_id = 1;
  int64 token_version = 2;
  AccountStatus status = 3;
}
```

- Dùng cho service khác kiểm tra `ver`/status.
- Identity handler có thể populate Redis cache.

### Enums

```proto
enum AccountStatus { ACCOUNT_STATUS_UNSPECIFIED = 0; ACCOUNT_STATUS_ACTIVE = 1; ACCOUNT_STATUS_DISABLED = 2; }
enum BranchStatus { BRANCH_STATUS_UNSPECIFIED = 0; BRANCH_STATUS_ACTIVE = 1; BRANCH_STATUS_DISABLED = 2; }
enum ChildStatus { CHILD_STATUS_UNSPECIFIED = 0; CHILD_STATUS_ACTIVE = 1; CHILD_STATUS_DELETED = 2; }
enum Gender { GENDER_UNSPECIFIED = 0; GENDER_MALE = 1; GENDER_FEMALE = 2; GENDER_OTHER = 3; }
```

## 4. Requests

```proto
message GetAccountRequest { string account_id = 1; }
message GetBranchRequest { string branch_id = 1; }
message CheckGuardianLinkRequest { string guardian_id = 1; string child_id = 2; }
message CheckGuardianLinkResponse { bool active = 1; }
message GetChildProfileRequest { string child_id = 1; }
message GetAccountContactRequest { string account_id = 1; }
message GetAccountInviteContactRequest { string invite_id = 1; }
message GetRegistrationContactRequest { string registration_id = 1; }
message GetAccountAuthStateRequest { string account_id = 1; }
```

## 5. Authorization

- mTLS bắt buộc; service identity from client cert.
- User-scoped reads forward JWT via metadata `x-littlecafe-jwt`; Identity validates subject where applicable.
- Owner/GuardianLink checks:
  - `CheckGuardianLink` validates IDs; caller (Experience) owns assignment check.
  - `GetChildProfile` MUST require metadata `x-littlecafe-jwt` whose subject has an active GuardianLink to the child; otherwise return `PERMISSION_DENIED`. Staff/assignment access uses participant data inside Experience, not this RPC.
- `GetAccountContact`/`GetAccountInviteContact`/`GetRegistrationContact`: internal service-only, not exposed to end users.
- `GetAccountAuthState`: internal service-only.
- No RPC returns password, refresh token, OTP, reset token, or audit history.

## 6. Errors

Use `contracts/grpcx` bridge:

- `NOT_FOUND` when entity/registration/invite missing/expired.
- `PERMISSION_DENIED` when JWT subject/GuardianLink/role check fails.
- `UNAVAILABLE` when Redis/DB dependency unavailable; caller may retry.
- `INVALID_ARGUMENT` for malformed UUID/field.
- Client-facing message localized via `x-littlecafe-locale`; error `code` only for registered identity codes where applicable.

## 7. Versioning/generation

- Additive fields only within `v1`; breaking changes require `v2`.
- `buf lint`/`buf-gen`; generated code committed.
- `contracts/identity/v1/client` adapter (if needed) delegates to generated stub; transport mapper lives in `services/commerce/contract/identity/transport` for service consumers.
- No entity types on the wire; only primitives/UUID/enums.
