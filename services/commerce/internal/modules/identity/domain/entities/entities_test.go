package entities

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestAccountEntity(t *testing.T) {
	phone := "0901234567"
	password := "hash"
	account, err := NewAccount("guardian@example.com", "Guardian One", &password, &phone)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	if account.ID == uuid.Nil || account.CreatedAt.IsZero() || account.UpdatedAt.IsZero() {
		t.Fatalf("account metadata = %+v", account)
	}
	if account.Status != constants.AccountStatusActive || !account.IsActive() {
		t.Fatalf("account status = %q, active = %v", account.Status, account.IsActive())
	}
	if account.TableName() != "identity.accounts" {
		t.Fatalf("TableName = %q", account.TableName())
	}
	account.Status = constants.AccountStatusDisabled
	if account.IsActive() {
		t.Fatal("a disabled account must not be active")
	}

	googleOnly, err := NewAccount("google@example.com", "Google", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount google-only: %v", err)
	}
	if googleOnly.PasswordHash != nil || googleOnly.Phone != nil {
		t.Fatalf("google-only account = %+v", googleOnly)
	}
}

func TestBranchEntity(t *testing.T) {
	branch, err := NewBranch("BR-A", "Branch A", nil, nil, nil)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	if branch.Status != constants.BranchStatusActive || !branch.IsActive() {
		t.Fatalf("branch status = %q, active = %v", branch.Status, branch.IsActive())
	}
	if branch.TableName() != "identity.branches" {
		t.Fatalf("TableName = %q", branch.TableName())
	}
	branch.Status = constants.BranchStatusDisabled
	if branch.IsActive() {
		t.Fatal("a disabled branch must not be active")
	}
}

func TestChildProfileEntity(t *testing.T) {
	child, err := NewChildProfile("Kid", time.Now().UTC().AddDate(-5, 0, 0), constants.GenderFemale, uuid.New())
	if err != nil {
		t.Fatalf("NewChildProfile: %v", err)
	}
	if child.Status != constants.ChildStatusActive || !child.IsActive() {
		t.Fatalf("child status = %q, active = %v", child.Status, child.IsActive())
	}
	if child.TableName() != "identity.child_profiles" {
		t.Fatalf("TableName = %q", child.TableName())
	}
	child.Status = constants.ChildStatusDeleted
	if child.IsActive() {
		t.Fatal("a deleted child must not be active")
	}
}

func TestGuardianLinkEntity(t *testing.T) {
	link, err := NewGuardianLink(uuid.New(), uuid.New())
	if err != nil {
		t.Fatalf("NewGuardianLink: %v", err)
	}
	if !link.IsActive() {
		t.Fatal("a new guardian link must be active")
	}
	if link.TableName() != "identity.guardian_links" {
		t.Fatalf("TableName = %q", link.TableName())
	}
	revokedAt := time.Now().UTC()
	link.RevokedAt = &revokedAt
	if link.IsActive() {
		t.Fatal("a revoked guardian link must not be active")
	}
}

func TestRefreshSessionEntity(t *testing.T) {
	now := time.Now().UTC()
	session, err := NewRefreshSession(uuid.New(), uuid.New(), "digest", now.Add(time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession: %v", err)
	}
	if !session.IsActive(now) {
		t.Fatal("a new refresh session must be active")
	}
	if session.TableName() != "identity.refresh_sessions" {
		t.Fatalf("TableName = %q", session.TableName())
	}

	rotatedAt := now
	session.RotatedAt = &rotatedAt
	if session.IsActive(now) {
		t.Fatal("a rotated session must not be active")
	}
	session.RotatedAt = nil
	revokedAt := now
	session.RevokedAt = &revokedAt
	if session.IsActive(now) {
		t.Fatal("a revoked session must not be active")
	}
	session.RevokedAt = nil
	if session.IsActive(now.Add(2 * time.Hour)) {
		t.Fatal("an expired session must not be active")
	}
}

func TestAccountIdentityEntity(t *testing.T) {
	identity, err := NewAccountIdentity(uuid.New(), constants.IdentityProviderGoogle, "google-user")
	if err != nil {
		t.Fatalf("NewAccountIdentity: %v", err)
	}
	if identity.Provider != constants.IdentityProviderGoogle || identity.TableName() != "identity.account_identities" {
		t.Fatalf("identity = %+v", identity)
	}
}

func TestAccountInviteEntity(t *testing.T) {
	now := time.Now().UTC()
	invite, err := NewAccountInvite("staff@example.com", roleslug.Staff, uuid.New(), uuid.New(), "digest", now.Add(72*time.Hour))
	if err != nil {
		t.Fatalf("NewAccountInvite: %v", err)
	}
	if invite.Status != constants.InviteStatusPending || invite.IsExpired(now) {
		t.Fatalf("new invite = %+v", invite)
	}
	if invite.TableName() != "identity.account_invites" {
		t.Fatalf("TableName = %q", invite.TableName())
	}
	if !invite.IsExpired(now.Add(73 * time.Hour)) {
		t.Fatal("an invite past expires_at must be expired")
	}
	invite.Status = constants.InviteStatusAccepted
	if invite.IsExpired(now.Add(73 * time.Hour)) {
		t.Fatal("an accepted invite is not derived as expired")
	}
}

func TestRoleGrantEntity(t *testing.T) {
	grant, err := NewRoleGrant(uuid.New(), roleslug.Guardian, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	if !grant.IsActive() {
		t.Fatal("a new grant must be active")
	}
	if grant.TableName() != "identity.account_role_grants" {
		t.Fatalf("TableName = %q", grant.TableName())
	}
	revokedAt := time.Now().UTC()
	grant.RevokedAt = &revokedAt
	if grant.IsActive() {
		t.Fatal("a revoked grant must not be active")
	}
}
