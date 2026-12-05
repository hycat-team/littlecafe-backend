package usecase

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

type adminAccountTestEnv struct {
	useCase     *AdminAccountUseCase
	accounts    *fakeAccountRepository
	grants      *fakeRoleGrantRepository
	identities  *fakeAccountIdentityRepository
	sessions    *fakeRefreshSessionRepository
	branches    *fakeBranchRepository
	invalidator *fakeAuthStateInvalidator
	audit       *fakeAuditRecorder
	uow         *fakeUnitOfWork
}

func newAdminAccountTestEnv(t *testing.T) *adminAccountTestEnv {
	t.Helper()
	uow := &fakeUnitOfWork{}
	env := &adminAccountTestEnv{
		accounts:    newFakeAccountRepository(),
		grants:      newFakeRoleGrantRepository(),
		identities:  newFakeAccountIdentityRepository(),
		sessions:    newFakeRefreshSessionRepository(uow),
		branches:    newFakeBranchRepository(),
		invalidator: newFakeAuthStateInvalidator(),
		audit:       newFakeAuditRecorder(uow),
		uow:         uow,
	}
	uc, err := NewAdminAccountUseCase(AdminAccountUseCaseDeps{
		UnitOfWork:      uow,
		Accounts:        env.accounts,
		RoleGrants:      env.grants,
		Identities:      env.identities,
		RefreshSessions: env.sessions,
		Branches:        env.branches,
		Invalidator:     env.invalidator,
		Audit:           env.audit,
	})
	if err != nil {
		t.Fatalf("NewAdminAccountUseCase: %v", err)
	}
	env.useCase = uc
	return env
}

func seedAdminAccount(t *testing.T, env *adminAccountTestEnv, email string, roles ...roleslug.RoleSlug) *entities.Account {
	t.Helper()
	account, err := entities.NewAccount(email, "Account", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(account)
	for _, role := range roles {
		grant, err := entities.NewRoleGrant(account.ID, role, nil, nil, nil)
		if err != nil {
			t.Fatalf("NewRoleGrant: %v", err)
		}
		env.grants.grants = append(env.grants.grants, grant)
	}
	return account
}

func TestAdminAccountListAndGet(t *testing.T) {
	env := newAdminAccountTestEnv(t)
	account := seedAdminAccount(t, env, "staff@example.com", roleslug.Staff)

	page, err := env.useCase.List(context.Background(), identitydto.AdminAccountFilter{Email: "staff@example.com"}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.TotalItems != 1 || len(page.Items) != 1 {
		t.Fatalf("page = %+v", page)
	}

	view, err := env.useCase.Get(context.Background(), account.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if view.Email != account.Email || len(view.Roles) != 1 || view.Roles[0].Role != roleslug.Staff {
		t.Fatalf("view = %+v", view)
	}
	_, err = env.useCase.Get(context.Background(), uuid.New())
	wantStatus(t, err, http.StatusNotFound)
}

func TestAdminDisableLastAdminGuard(t *testing.T) {
	env := newAdminAccountTestEnv(t)
	admin := seedAdminAccount(t, env, "admin@example.com", roleslug.Admin)
	actor := uuid.New()

	_, err := env.useCase.Disable(context.Background(), actor, admin.ID)
	wantStatus(t, err, http.StatusConflict)

	second := seedAdminAccount(t, env, "admin2@example.com", roleslug.Admin)
	view, err := env.useCase.Disable(context.Background(), actor, admin.ID)
	if err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if view.Status != constants.AccountStatusDisabled || admin.TokenVersion != 1 {
		t.Fatalf("disabled view/version = %+v/%d", view, admin.TokenVersion)
	}
	if len(env.invalidator.ids) != 1 || env.invalidator.ids[0] != admin.ID {
		t.Fatalf("auth state deletes = %v", env.invalidator.ids)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionAccountDisabled {
		t.Fatalf("audit = %+v", env.audit.entries)
	}
	_ = second
}

func TestAdminAccountGetGoogleAndBranchGrants(t *testing.T) {
	env := newAdminAccountTestEnv(t)
	account := seedAdminAccount(t, env, "google@example.com")
	branch, err := entities.NewBranch("A-1", "Branch A", nil, nil, nil)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	env.branches.put(branch)
	grant, _ := entities.NewRoleGrant(account.ID, roleslug.Staff, &branch.ID, nil, nil)
	env.grants.grants = append(env.grants.grants, grant)
	identity, _ := entities.NewAccountIdentity(account.ID, constants.IdentityProviderGoogle, "google-1")
	env.identities.byID[identity.ID] = identity

	view, err := env.useCase.Get(context.Background(), account.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !view.GoogleLinked || len(view.RoleGrants) != 1 || view.RoleGrants[0].BranchName == nil {
		t.Fatalf("view = %+v", view)
	}
}

func TestAdminAccountErrorPaths(t *testing.T) {
	env := newAdminAccountTestEnv(t)
	account := seedAdminAccount(t, env, "user2@example.com", roleslug.Staff)
	actor := uuid.New()

	page, err := env.useCase.List(context.Background(), identitydto.AdminAccountFilter{Role: roleslug.Staff, BranchID: ptrUUID(uuid.New())}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("List filters: %v", err)
	}
	_ = page

	_, err = env.useCase.Get(context.Background(), uuid.New())
	wantStatus(t, err, http.StatusNotFound)
	_, err = env.useCase.Disable(context.Background(), actor, uuid.New())
	wantStatus(t, err, http.StatusNotFound)
	_, err = env.useCase.Enable(context.Background(), actor, uuid.New())
	wantStatus(t, err, http.StatusNotFound)
	err = env.useCase.RevokeSessions(context.Background(), actor, uuid.New())
	wantStatus(t, err, http.StatusNotFound)

	// Idempotent disable/enable paths.
	account.Status = constants.AccountStatusDisabled
	if _, err := env.useCase.Disable(context.Background(), actor, account.ID); err != nil {
		t.Fatalf("disable already disabled: %v", err)
	}
	account.Status = constants.AccountStatusActive
	if _, err := env.useCase.Enable(context.Background(), actor, account.ID); err != nil {
		t.Fatalf("enable already active: %v", err)
	}
}

func ptrUUID(value uuid.UUID) *uuid.UUID { return &value }

func TestAdminEnableAndRevokeSessions(t *testing.T) {
	env := newAdminAccountTestEnv(t)
	account := seedAdminAccount(t, env, "user@example.com", roleslug.Guardian)
	account.Status = constants.AccountStatusDisabled
	session, err := entities.NewRefreshSession(account.ID, uuid.New(), "refresh-direct-digest", time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession: %v", err)
	}
	if err := env.sessions.Create(context.Background(), session); err != nil {
		t.Fatalf("create session: %v", err)
	}

	view, err := env.useCase.Enable(context.Background(), uuid.New(), account.ID)
	if err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if view.Status != constants.AccountStatusActive || account.TokenVersion != 1 {
		t.Fatalf("enabled view/version = %+v/%d", view, account.TokenVersion)
	}

	if err := env.useCase.RevokeSessions(context.Background(), uuid.New(), account.ID); err != nil {
		t.Fatalf("RevokeSessions: %v", err)
	}
	if account.TokenVersion != 2 {
		t.Fatalf("token version = %d, want 2", account.TokenVersion)
	}
	if session.RevokedAt == nil {
		t.Fatal("revoke sessions must revoke the refresh session")
	}
	if len(env.invalidator.ids) != 2 {
		t.Fatalf("auth state deletes = %d, want 2", len(env.invalidator.ids))
	}
}
