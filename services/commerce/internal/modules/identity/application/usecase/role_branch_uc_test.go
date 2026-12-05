package usecase

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

type roleBranchTestEnv struct {
	roles       *RoleGrantUseCase
	branches    *BranchUseCase
	accounts    *fakeAccountRepository
	grants      *fakeRoleGrantRepository
	branchRepo  *fakeBranchRepository
	invalidator *fakeAuthStateInvalidator
	audit       *fakeAuditRecorder
	uow         *fakeUnitOfWork
}

func newRoleBranchTestEnv(t *testing.T) *roleBranchTestEnv {
	t.Helper()

	uow := &fakeUnitOfWork{}
	env := &roleBranchTestEnv{
		accounts:    newFakeAccountRepository(),
		grants:      newFakeRoleGrantRepository(),
		branchRepo:  newFakeBranchRepository(),
		invalidator: newFakeAuthStateInvalidator(),
		audit:       newFakeAuditRecorder(uow),
		uow:         uow,
	}
	roles, err := NewRoleGrantUseCase(RoleGrantUseCaseDeps{
		UnitOfWork:  uow,
		Accounts:    env.accounts,
		RoleGrants:  env.grants,
		Branches:    env.branchRepo,
		Invalidator: env.invalidator,
		Audit:       env.audit,
	})
	if err != nil {
		t.Fatalf("NewRoleGrantUseCase: %v", err)
	}
	branches, err := NewBranchUseCase(BranchUseCaseDeps{
		UnitOfWork:  uow,
		Branches:    env.branchRepo,
		RoleGrants:  env.grants,
		Accounts:    env.accounts,
		Invalidator: env.invalidator,
		Audit:       env.audit,
	})
	if err != nil {
		t.Fatalf("NewBranchUseCase: %v", err)
	}
	env.roles = roles
	env.branches = branches
	return env
}

func seedRoleAccount(t *testing.T, env *roleBranchTestEnv, email string, roles ...roleslug.RoleSlug) *entities.Account {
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

func seedRoleBranch(t *testing.T, env *roleBranchTestEnv, code string) *entities.Branch {
	t.Helper()

	branch, err := entities.NewBranch(code, "Branch "+code, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	env.branchRepo.put(branch)
	return branch
}

func TestGrantRoleAdminCreatesGrantAndBumpsVersion(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	admin := seedRoleAccount(t, env, "admin@example.com", roleslug.Admin)
	target := seedRoleAccount(t, env, "staff@example.com", roleslug.Guardian)
	branch := seedRoleBranch(t, env, "HCM-1")

	view, err := env.roles.Grant(context.Background(), Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}, identitydto.GrantRoleRequest{
		Email:    target.Email,
		Role:     roleslug.Staff,
		BranchID: &branch.ID,
	})
	if err != nil {
		t.Fatalf("Grant: %v", err)
	}
	if view.AccountEmail != target.Email || view.BranchName == nil || *view.BranchName != branch.Name {
		t.Fatalf("grant view = %+v", view)
	}
	if target.TokenVersion != 1 {
		t.Fatalf("target token version = %d, want 1", target.TokenVersion)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionRoleGranted {
		t.Fatalf("audit = %+v", env.audit.entries)
	}
	if len(env.invalidator.ids) != 1 || env.invalidator.ids[0] != target.ID {
		t.Fatalf("auth state deletes = %v", env.invalidator.ids)
	}

	_, err = env.roles.Grant(context.Background(), Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}, identitydto.GrantRoleRequest{
		Email:    target.Email,
		Role:     roleslug.Staff,
		BranchID: &branch.ID,
	})
	wantStatus(t, err, http.StatusConflict)
}

func TestGrantRoleManagerScope(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	manager := seedRoleAccount(t, env, "manager@example.com", roleslug.Manager)
	target := seedRoleAccount(t, env, "staff@example.com")
	branchA := seedRoleBranch(t, env, "A-1")
	branchB := seedRoleBranch(t, env, "B-1")
	managerGrant, err := entities.NewRoleGrant(manager.ID, roleslug.Manager, &branchA.ID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	env.grants.grants = append(env.grants.grants, managerGrant)

	actor := Actor{AccountID: manager.ID, Roles: []roleslug.RoleSlug{roleslug.Manager}}
	if _, err := env.roles.Grant(context.Background(), actor, identitydto.GrantRoleRequest{
		Email: target.Email, Role: roleslug.Staff, BranchID: &branchA.ID,
	}); err != nil {
		t.Fatalf("grant in own branch: %v", err)
	}

	_, err = env.roles.Grant(context.Background(), actor, identitydto.GrantRoleRequest{
		Email: target.Email, Role: roleslug.Staff, BranchID: &branchB.ID,
	})
	wantStatus(t, err, http.StatusForbidden)

	_, err = env.roles.Grant(context.Background(), actor, identitydto.GrantRoleRequest{
		Email: target.Email, Role: roleslug.Manager, BranchID: &branchA.ID,
	})
	wantStatus(t, err, http.StatusForbidden)
}

func TestGrantRoleRejectsInvalidRoleBranchAndDisabledBranch(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	admin := seedRoleAccount(t, env, "admin@example.com", roleslug.Admin)
	target := seedRoleAccount(t, env, "target@example.com")
	branch := seedRoleBranch(t, env, "A-1")
	disabledBranch := seedRoleBranch(t, env, "B-1")
	disabledBranch.Status = constants.BranchStatusDisabled
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}

	_, err := env.roles.Grant(context.Background(), actor, identitydto.GrantRoleRequest{Email: target.Email, Role: roleslug.Guardian, BranchID: &branch.ID})
	wantStatus(t, err, http.StatusBadRequest)

	_, err = env.roles.Grant(context.Background(), actor, identitydto.GrantRoleRequest{Email: target.Email, Role: roleslug.Staff})
	wantStatus(t, err, http.StatusBadRequest)

	_, err = env.roles.Grant(context.Background(), actor, identitydto.GrantRoleRequest{Email: target.Email, Role: roleslug.Staff, BranchID: &disabledBranch.ID})
	wantStatus(t, err, http.StatusConflict)

	_, err = env.roles.Grant(context.Background(), actor, identitydto.GrantRoleRequest{Email: "missing@example.com", Role: roleslug.Guardian})
	wantStatus(t, err, http.StatusNotFound)
}

func TestRevokeRoleGrantLastAdmin(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	admin := seedRoleAccount(t, env, "admin@example.com")
	target := seedRoleAccount(t, env, "target@example.com")
	grant, err := entities.NewRoleGrant(target.ID, roleslug.Admin, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	env.grants.grants = append(env.grants.grants, grant)

	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	_, err = env.roles.Revoke(context.Background(), actor, grant.ID, nil)
	wantStatus(t, err, http.StatusConflict)

	second, err := entities.NewRoleGrant(admin.ID, roleslug.Admin, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	env.grants.grants = append(env.grants.grants, second)

	view, err := env.roles.Revoke(context.Background(), actor, grant.ID, nil)
	if err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if view.RevokedAt == nil || view.AccountEmail != target.Email {
		t.Fatalf("revoked view = %+v", view)
	}
	if target.TokenVersion != 1 {
		t.Fatalf("target token version = %d, want 1", target.TokenVersion)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionRoleRevoked {
		t.Fatalf("audit = %+v", env.audit.entries)
	}
}

func TestRevokeRoleManagerScope(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	manager := seedRoleAccount(t, env, "manager@example.com", roleslug.Manager)
	target := seedRoleAccount(t, env, "staff@example.com")
	branchA := seedRoleBranch(t, env, "A-1")
	branchB := seedRoleBranch(t, env, "B-1")
	managerGrant, _ := entities.NewRoleGrant(manager.ID, roleslug.Manager, &branchA.ID, nil, nil)
	staffA, _ := entities.NewRoleGrant(target.ID, roleslug.Staff, &branchA.ID, nil, nil)
	staffB, _ := entities.NewRoleGrant(target.ID, roleslug.Staff, &branchB.ID, nil, nil)
	env.grants.grants = append(env.grants.grants, managerGrant, staffA, staffB)

	actor := Actor{AccountID: manager.ID, Roles: []roleslug.RoleSlug{roleslug.Manager}}
	if _, err := env.roles.Revoke(context.Background(), actor, staffA.ID, nil); err != nil {
		t.Fatalf("revoke own branch: %v", err)
	}
	_, err := env.roles.Revoke(context.Background(), actor, staffB.ID, nil)
	wantStatus(t, err, http.StatusForbidden)
}

func TestBranchCreateUpdateDisableEnable(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	admin := seedRoleAccount(t, env, "admin@example.com", roleslug.Admin)
	target := seedRoleAccount(t, env, "staff@example.com")
	actorID := admin.ID

	branch, err := env.branches.Create(context.Background(), actorID, identitydto.CreateBranchRequest{
		Code: "hcm-1",
		Name: "Ho Chi Minh 1",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if branch.Code != "HCM-1" || branch.Status != constants.BranchStatusActive {
		t.Fatalf("branch = %+v", branch)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionBranchCreated {
		t.Fatalf("audit = %+v", env.audit.entries)
	}

	_, err = env.branches.Create(context.Background(), actorID, identitydto.CreateBranchRequest{Code: "HCM-1", Name: "Duplicate"})
	wantStatus(t, err, http.StatusConflict)

	name := "Ho Chi Minh 1 Updated"
	updated, err := env.branches.Update(context.Background(), actorID, branch.ID, identitydto.UpdateBranchRequest{Name: &name})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != name {
		t.Fatalf("updated name = %q", updated.Name)
	}

	grant, _ := entities.NewRoleGrant(target.ID, roleslug.Staff, &branch.ID, nil, nil)
	env.grants.grants = append(env.grants.grants, grant)
	reason := "maintenance"
	disabled, err := env.branches.Disable(context.Background(), actorID, branch.ID, &reason)
	if err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if disabled.Status != constants.BranchStatusDisabled || disabled.DisabledAt == nil {
		t.Fatalf("disabled branch = %+v", disabled)
	}
	if target.TokenVersion != 1 {
		t.Fatalf("target token version = %d, want 1", target.TokenVersion)
	}
	if len(env.invalidator.ids) != 1 || env.invalidator.ids[0] != target.ID {
		t.Fatalf("auth state deletes = %v", env.invalidator.ids)
	}

	enabled, err := env.branches.Enable(context.Background(), actorID, branch.ID)
	if err != nil {
		t.Fatalf("Enable: %v", err)
	}
	if enabled.Status != constants.BranchStatusActive || enabled.DisabledAt != nil {
		t.Fatalf("enabled branch = %+v", enabled)
	}
}

func TestBranchAndRoleErrorPaths(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	actorID := uuid.New()
	admin := Actor{AccountID: actorID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	target := seedRoleAccount(t, env, "target2@example.com")
	branch := seedRoleBranch(t, env, "A-2")

	if _, err := env.branches.Create(context.Background(), actorID, identitydto.CreateBranchRequest{Code: "x", Name: "Bad"}); err == nil {
		t.Fatal("short branch code must fail")
	}
	if _, err := env.branches.Create(context.Background(), actorID, identitydto.CreateBranchRequest{Code: "OK-1"}); err == nil {
		t.Fatal("empty branch name must fail")
	}
	if _, err := env.branches.Update(context.Background(), actorID, uuid.New(), identitydto.UpdateBranchRequest{}); statusCode(err) != http.StatusNotFound {
		t.Fatalf("update missing branch error = %v", err)
	}
	if _, err := env.branches.Disable(context.Background(), actorID, uuid.New(), nil); statusCode(err) != http.StatusNotFound {
		t.Fatalf("disable missing branch error = %v", err)
	}
	if _, err := env.branches.Enable(context.Background(), actorID, uuid.New()); statusCode(err) != http.StatusNotFound {
		t.Fatalf("enable missing branch error = %v", err)
	}

	_, err := env.roles.Grant(context.Background(), admin, identitydto.GrantRoleRequest{Email: "missing@example.com", Role: roleslug.Staff, BranchID: &branch.ID})
	wantStatus(t, err, http.StatusNotFound)
	_, err = env.roles.Grant(context.Background(), admin, identitydto.GrantRoleRequest{Email: target.Email, Role: roleslug.Staff, BranchID: &branch.ID})
	if err != nil {
		t.Fatalf("grant: %v", err)
	}
	grant, _ := env.roles.List(context.Background(), admin, repositories.RoleGrantFilter{AccountID: &target.ID}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if grant.TotalItems != 1 {
		t.Fatalf("grant list = %d", grant.TotalItems)
	}
	_, err = env.roles.Revoke(context.Background(), admin, uuid.New(), nil)
	wantStatus(t, err, http.StatusNotFound)

	empty := seedRoleAccount(t, env, "empty@example.com")
	_, err = env.roles.Grant(context.Background(), admin, identitydto.GrantRoleRequest{Email: empty.Email, Role: roleslug.Admin, BranchID: &branch.ID})
	wantStatus(t, err, http.StatusBadRequest)
}

func TestBranchListAndGet(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	active := seedRoleBranch(t, env, "A-1")
	disabled := seedRoleBranch(t, env, "B-1")
	disabled.Status = constants.BranchStatusDisabled

	page, err := env.branches.List(context.Background(), false, "", 20)
	if err != nil {
		t.Fatalf("List active: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != active.ID {
		t.Fatalf("active page = %+v", page)
	}
	all, err := env.branches.List(context.Background(), true, "", 20)
	if err != nil {
		t.Fatalf("List all: %v", err)
	}
	if len(all.Items) != 2 {
		t.Fatalf("all page = %d", len(all.Items))
	}
	view, err := env.branches.Get(context.Background(), active.ID)
	if err != nil || view.Code != active.Code {
		t.Fatalf("Get = %+v, %v", view, err)
	}
	_, err = env.branches.Get(context.Background(), uuid.New())
	wantStatus(t, err, http.StatusNotFound)
}

func TestRoleGrantListForAccount(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	account := seedRoleAccount(t, env, "account@example.com")
	grant, _ := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
	env.grants.grants = append(env.grants.grants, grant)

	page, err := env.roles.ListForAccount(context.Background(), Actor{AccountID: account.ID, Roles: []roleslug.RoleSlug{roleslug.Guardian}}, account.ID, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("ListForAccount: %v", err)
	}
	if page.TotalItems != 1 {
		t.Fatalf("total = %d", page.TotalItems)
	}
	_, err = env.roles.ListForAccount(context.Background(), Actor{AccountID: uuid.New(), Roles: []roleslug.RoleSlug{roleslug.Guardian}}, account.ID, repositories.AdminPageRequest{Page: 1, Limit: 20})
	wantStatus(t, err, http.StatusForbidden)
}

func TestRoleGrantListScopesManagerAndAdmin(t *testing.T) {
	env := newRoleBranchTestEnv(t)
	admin := seedRoleAccount(t, env, "admin@example.com")
	manager := seedRoleAccount(t, env, "manager@example.com")
	target := seedRoleAccount(t, env, "staff@example.com")
	branch := seedRoleBranch(t, env, "A-1")
	managerGrant, _ := entities.NewRoleGrant(manager.ID, roleslug.Manager, &branch.ID, nil, nil)
	staffGrant, _ := entities.NewRoleGrant(target.ID, roleslug.Staff, &branch.ID, nil, nil)
	env.grants.grants = append(env.grants.grants, managerGrant, staffGrant)

	adminPage, err := env.roles.List(context.Background(), Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}, repositories.RoleGrantFilter{}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("admin list: %v", err)
	}
	if adminPage.TotalItems != 2 {
		t.Fatalf("admin total = %d, want 2", adminPage.TotalItems)
	}

	managerActor := Actor{AccountID: manager.ID, Roles: []roleslug.RoleSlug{roleslug.Manager}}
	_, err = env.roles.List(context.Background(), managerActor, repositories.RoleGrantFilter{}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	wantStatus(t, err, http.StatusForbidden)

	managerPage, err := env.roles.List(context.Background(), managerActor, repositories.RoleGrantFilter{BranchID: &branch.ID}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("manager list: %v", err)
	}
	if managerPage.TotalItems != 2 {
		t.Fatalf("manager total = %d, want 2", managerPage.TotalItems)
	}
}
