package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"

	identityconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	identityentities "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	identityrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
)

type fakeAccountRepository struct {
	account      *identityentities.Account
	created      *identityentities.Account
	updateHash   string
	createErr    error
	updateErr    error
	updateBumped bool
}

func (f *fakeAccountRepository) GetByID(context.Context, uuid.UUID) (*identityentities.Account, error) {
	return f.account, nil
}

func (f *fakeAccountRepository) GetByIDs(context.Context, []uuid.UUID) ([]*identityentities.Account, error) {
	return nil, nil
}

func (f *fakeAccountRepository) GetByEmail(context.Context, string) (*identityentities.Account, error) {
	return f.account, nil
}

func (f *fakeAccountRepository) Create(_ context.Context, account *identityentities.Account) error {
	f.created = account
	return f.createErr
}

func (f *fakeAccountRepository) UpdateProfile(context.Context, uuid.UUID, string, *string) error {
	return nil
}

func (f *fakeAccountRepository) UpdatePassword(_ context.Context, _ uuid.UUID, passwordHash string, bump bool) (int64, error) {
	f.updateHash = passwordHash
	f.updateBumped = bump
	return 1, f.updateErr
}

func (f *fakeAccountRepository) SetStatus(context.Context, uuid.UUID, identityconstants.AccountStatus) (int64, error) {
	return 1, nil
}

func (f *fakeAccountRepository) IncrementTokenVersion(context.Context, uuid.UUID) (int64, error) {
	return 1, nil
}

func (f *fakeAccountRepository) List(context.Context, identityrepositories.AccountFilter, identityrepositories.AdminPageRequest) (*identityrepositories.AdminPageResult[*identityentities.Account], error) {
	return nil, nil
}

type fakeRoleGrantRepository struct {
	activeAdmins int64
	created      *identityentities.RoleGrant
	createErr    error
}

func (f *fakeRoleGrantRepository) GetByID(context.Context, uuid.UUID) (*identityentities.RoleGrant, error) {
	return nil, nil
}

func (f *fakeRoleGrantRepository) GetActiveByAccountRoleBranch(context.Context, uuid.UUID, roleslug.RoleSlug, *uuid.UUID) (*identityentities.RoleGrant, error) {
	return nil, nil
}

func (f *fakeRoleGrantRepository) ListActiveByAccount(context.Context, uuid.UUID) ([]*identityentities.RoleGrant, error) {
	return nil, nil
}

func (f *fakeRoleGrantRepository) ListActiveByAccountIDs(context.Context, []uuid.UUID) ([]*identityentities.RoleGrant, error) {
	return nil, nil
}

func (f *fakeRoleGrantRepository) ListActiveByBranch(context.Context, uuid.UUID) ([]*identityentities.RoleGrant, error) {
	return nil, nil
}

func (f *fakeRoleGrantRepository) ListByAccount(context.Context, uuid.UUID) ([]*identityentities.RoleGrant, error) {
	return nil, nil
}

func (f *fakeRoleGrantRepository) ExistsActive(context.Context, uuid.UUID, roleslug.RoleSlug, *uuid.UUID) (bool, error) {
	return false, nil
}

func (f *fakeRoleGrantRepository) CountActiveAdmins(context.Context, *uuid.UUID) (int64, error) {
	return f.activeAdmins, nil
}

func (f *fakeRoleGrantRepository) Create(_ context.Context, grant *identityentities.RoleGrant) error {
	f.created = grant
	return f.createErr
}

func (f *fakeRoleGrantRepository) Revoke(context.Context, uuid.UUID, *uuid.UUID, time.Time, *string) (bool, error) {
	return false, nil
}

func (f *fakeRoleGrantRepository) List(context.Context, identityrepositories.RoleGrantFilter, identityrepositories.AdminPageRequest) (*identityrepositories.AdminPageResult[*identityentities.RoleGrant], error) {
	return nil, nil
}

type fakeUnitOfWork struct {
	err error
}

func (f fakeUnitOfWork) Execute(ctx context.Context, fn func(context.Context) error) error {
	if f.err != nil {
		return f.err
	}
	return fn(ctx)
}

type fakeHasher struct {
	hash string
	err  error
}

func (f fakeHasher) Hash(string) (string, error) {
	return f.hash, f.err
}

type fakeAuditRecorder struct {
	entry appaudit.Entry
	calls int
	err   error
}

func (f *fakeAuditRecorder) Record(_ context.Context, entry appaudit.Entry) error {
	f.calls++
	f.entry = entry
	return f.err
}

func TestSeedAdminCreatesAccountGrantAndAudit(t *testing.T) {
	accounts := &fakeAccountRepository{}
	grants := &fakeRoleGrantRepository{}
	audit := &fakeAuditRecorder{}
	deps := seedDeps{
		Accounts:   accounts,
		RoleGrants: grants,
		UnitOfWork: fakeUnitOfWork{},
		Hasher:     fakeHasher{hash: "hashed-password"},
		Audit:      audit,
	}

	seeded, err := seedAdmin(context.Background(), deps, "admin@example.com", "secret", "Admin")
	if err != nil {
		t.Fatalf("seedAdmin returned error: %v", err)
	}
	if !seeded {
		t.Fatal("seedAdmin did not report a seeded admin")
	}
	if accounts.created == nil {
		t.Fatal("account was not created")
	}
	if accounts.created.Email != "admin@example.com" {
		t.Fatalf("created email = %q", accounts.created.Email)
	}
	if accounts.created.PasswordHash == nil || *accounts.created.PasswordHash != "hashed-password" {
		t.Fatal("created account did not store the hashed password")
	}
	if grants.created == nil || grants.created.RoleSlug != roleslug.Admin {
		t.Fatal("ADMIN grant was not created")
	}
	if grants.created.BranchID != nil {
		t.Fatal("ADMIN grant must not have a branch")
	}
	if audit.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", audit.calls)
	}
	if audit.entry.Action != auditActionAdminSeeded {
		t.Fatalf("audit action = %q", audit.entry.Action)
	}
	if audit.entry.TargetType != "account" {
		t.Fatalf("audit target type = %q", audit.entry.TargetType)
	}
	if audit.entry.TargetID != accounts.created.ID.String() {
		t.Fatalf("audit target = %q, want %q", audit.entry.TargetID, accounts.created.ID)
	}
	if audit.entry.ActorID != "" {
		t.Fatalf("audit actor = %q, want system actor", audit.entry.ActorID)
	}
	if role, _ := audit.entry.Detail["role"].(string); role != string(roleslug.Admin) {
		t.Fatalf("audit detail role = %q", role)
	}
	if strings.Contains(fmt.Sprint(audit.entry.Detail), "@") {
		t.Fatal("audit detail must not contain an email address")
	}
}

func TestSeedAdminDoesNothingWhenActiveAdminExists(t *testing.T) {
	accounts := &fakeAccountRepository{}
	grants := &fakeRoleGrantRepository{activeAdmins: 1}
	audit := &fakeAuditRecorder{}
	deps := seedDeps{
		Accounts:   accounts,
		RoleGrants: grants,
		UnitOfWork: fakeUnitOfWork{},
		Hasher:     fakeHasher{hash: "hashed-password"},
		Audit:      audit,
	}

	seeded, err := seedAdmin(context.Background(), deps, "admin@example.com", "secret", "Admin")
	if err != nil {
		t.Fatalf("seedAdmin returned error: %v", err)
	}
	if seeded {
		t.Fatal("seedAdmin reported a seed even though an active admin exists")
	}
	if accounts.created != nil || grants.created != nil {
		t.Fatal("seedAdmin wrote rows despite an active admin")
	}
	if audit.calls != 0 {
		t.Fatalf("audit calls = %d, want 0", audit.calls)
	}
}

func TestSeedAdminSetsPasswordForExistingAccountWithoutPassword(t *testing.T) {
	existing := &identityentities.Account{
		Email:        "existing@example.com",
		DisplayName:  "Existing",
		PasswordHash: nil,
		Status:       identityconstants.AccountStatusActive,
	}
	accounts := &fakeAccountRepository{account: existing}
	grants := &fakeRoleGrantRepository{}
	audit := &fakeAuditRecorder{}
	deps := seedDeps{
		Accounts:   accounts,
		RoleGrants: grants,
		UnitOfWork: fakeUnitOfWork{},
		Hasher:     fakeHasher{hash: "new-hash"},
		Audit:      audit,
	}

	seeded, err := seedAdmin(context.Background(), deps, "existing@example.com", "secret", "Existing")
	if err != nil {
		t.Fatalf("seedAdmin returned error: %v", err)
	}
	if !seeded {
		t.Fatal("seedAdmin did not report a seeded admin")
	}
	if accounts.updateHash != "new-hash" || !accounts.updateBumped {
		t.Fatal("existing account without a password was not updated")
	}
	if grants.created == nil || grants.created.AccountID != existing.ID {
		t.Fatal("ADMIN grant was not attached to the existing account")
	}
	if audit.calls != 1 || audit.entry.TargetID != existing.ID.String() {
		t.Fatal("audit entry was not recorded for the existing account")
	}
}

func TestSeedAdminReturnsAuditFailure(t *testing.T) {
	accounts := &fakeAccountRepository{}
	grants := &fakeRoleGrantRepository{}
	audit := &fakeAuditRecorder{err: errors.New("audit unavailable")}
	deps := seedDeps{
		Accounts:   accounts,
		RoleGrants: grants,
		UnitOfWork: fakeUnitOfWork{},
		Hasher:     fakeHasher{hash: "hashed-password"},
		Audit:      audit,
	}

	seeded, err := seedAdmin(context.Background(), deps, "admin@example.com", "secret", "Admin")
	if err == nil {
		t.Fatal("seedAdmin did not return the audit error")
	}
	if seeded {
		t.Fatal("seedAdmin reported success after audit failure")
	}
}

func TestSeedAdminReturnsHasherFailure(t *testing.T) {
	accounts := &fakeAccountRepository{}
	grants := &fakeRoleGrantRepository{}
	audit := &fakeAuditRecorder{}
	deps := seedDeps{
		Accounts:   accounts,
		RoleGrants: grants,
		UnitOfWork: fakeUnitOfWork{},
		Hasher:     fakeHasher{err: errors.New("hash unavailable")},
		Audit:      audit,
	}

	seeded, err := seedAdmin(context.Background(), deps, "admin@example.com", "secret", "Admin")
	if err == nil {
		t.Fatal("seedAdmin did not return the hasher error")
	}
	if seeded {
		t.Fatal("seedAdmin reported success after hasher failure")
	}
	if audit.calls != 0 {
		t.Fatal("audit must not run after hasher failure")
	}
}
