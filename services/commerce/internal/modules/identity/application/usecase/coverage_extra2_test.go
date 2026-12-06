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

func TestBranchUseCaseErrorPaths(t *testing.T) {
	ctx := context.Background()
	env := newRoleBranchTestEnv(t)
	admin := seedRoleAccount(t, env, "admin@example.com", roleslug.Admin)

	t.Run("create errors", func(t *testing.T) {
		env.uow.err = errFakeNotFound
		if _, err := env.branches.Create(ctx, admin.ID, identitydto.CreateBranchRequest{Code: "UOW-1", Name: "UOW"}); err == nil {
			t.Fatal("Create must fail when the unit of work fails")
		}
		env.uow.err = nil
		env.audit.err = errFakeNotFound
		if _, err := env.branches.Create(ctx, admin.ID, identitydto.CreateBranchRequest{Code: "AUDIT-1", Name: "Audit"}); err == nil {
			t.Fatal("Create must fail when the audit write fails")
		}
		env.audit.err = nil
		env.branchRepo.getByCodeErr = errFakeNotFound
		if _, err := env.branches.Create(ctx, admin.ID, identitydto.CreateBranchRequest{Code: "LOOKUP-1", Name: "Lookup"}); err == nil {
			t.Fatal("Create must fail when the duplicate lookup fails")
		}
		env.branchRepo.getByCodeErr = nil
		env.branchRepo.createErr = errFakeNotFound
		if _, err := env.branches.Create(ctx, admin.ID, identitydto.CreateBranchRequest{Code: "CREATE-1", Name: "Create"}); err == nil {
			t.Fatal("Create must fail when the repository create fails")
		}
		env.branchRepo.createErr = nil
		if _, err := env.branches.Create(ctx, admin.ID, identitydto.CreateBranchRequest{Code: "TRIM-1", Name: "Trim", Address: sessionStringPtr("  "), Phone: sessionStringPtr("  ")}); err != nil {
			t.Fatalf("Create with empty optional fields: %v", err)
		}
	})

	t.Run("update errors", func(t *testing.T) {
		env := newRoleBranchTestEnv(t)
		admin := seedRoleAccount(t, env, "admin@example.com", roleslug.Admin)
		branch := seedRoleBranch(t, env, "UPD-1")
		env.branchRepo.getByIDErr = errFakeNotFound
		if _, err := env.branches.Update(ctx, admin.ID, branch.ID, identitydto.UpdateBranchRequest{}); err == nil {
			t.Fatal("Update must fail when the branch lookup fails")
		}
		env.branchRepo.getByIDErr = nil
		env.uow.err = errFakeNotFound
		if _, err := env.branches.Update(ctx, admin.ID, branch.ID, identitydto.UpdateBranchRequest{}); err == nil {
			t.Fatal("Update must fail when the unit of work fails")
		}
		env.uow.err = nil
		env.audit.err = errFakeNotFound
		if _, err := env.branches.Update(ctx, admin.ID, branch.ID, identitydto.UpdateBranchRequest{}); err == nil {
			t.Fatal("Update must fail when the audit write fails")
		}
		env.audit.err = nil
		env.branchRepo.updateErr = errFakeNotFound
		if _, err := env.branches.Update(ctx, admin.ID, branch.ID, identitydto.UpdateBranchRequest{}); err == nil {
			t.Fatal("Update must fail when the repository update fails")
		}
		env.branchRepo.updateErr = nil
		empty := "  "
		if _, err := env.branches.Update(ctx, admin.ID, branch.ID, identitydto.UpdateBranchRequest{Name: &empty}); statusCode(err) != http.StatusBadRequest {
			t.Fatalf("empty update name error = %v", err)
		}
		if _, err := env.branches.Update(ctx, admin.ID, branch.ID, identitydto.UpdateBranchRequest{Address: sessionStringPtr(""), Phone: sessionStringPtr("  ")}); err != nil {
			t.Fatalf("Update with empty optional fields: %v", err)
		}
	})

	t.Run("disable and enable errors", func(t *testing.T) {
		env := newRoleBranchTestEnv(t)
		admin := seedRoleAccount(t, env, "admin@example.com", roleslug.Admin)
		staff := seedRoleAccount(t, env, "staff@example.com")
		branch := seedRoleBranch(t, env, "DIS-1")
		grant, err := entities.NewRoleGrant(staff.ID, roleslug.Staff, &branch.ID, nil, nil)
		if err != nil {
			t.Fatalf("NewRoleGrant: %v", err)
		}
		env.grants.grants = append(env.grants.grants, grant)

		env.branchRepo.getByIDErr = errFakeNotFound
		if _, err := env.branches.Disable(ctx, admin.ID, branch.ID, nil); err == nil {
			t.Fatal("Disable must fail when the branch lookup fails")
		}
		env.branchRepo.getByIDErr = nil
		branch.Status = constants.BranchStatusActive
		env.grants.listActiveByBranchErr = errFakeNotFound
		if _, err := env.branches.Disable(ctx, admin.ID, branch.ID, nil); err == nil {
			t.Fatal("Disable must fail when the grant lookup fails")
		}
		env.grants.listActiveByBranchErr = nil
		branch.Status = constants.BranchStatusActive
		env.accounts.incrementErr = errFakeNotFound
		if _, err := env.branches.Disable(ctx, admin.ID, branch.ID, nil); err == nil {
			t.Fatal("Disable must fail when token version bump fails")
		}
		env.accounts.incrementErr = nil
		branch.Status = constants.BranchStatusActive
		env.invalidator.err = errFakeNotFound
		if _, err := env.branches.Disable(ctx, admin.ID, branch.ID, nil); err == nil {
			t.Fatal("Disable must fail when auth-state invalidation fails")
		}
		env.invalidator.err = nil
		branch.Status = constants.BranchStatusActive
		env.uow.err = errFakeNotFound
		if _, err := env.branches.Disable(ctx, admin.ID, branch.ID, nil); err == nil {
			t.Fatal("Disable must fail when the unit of work fails")
		}
		env.uow.err = nil
		branch.Status = constants.BranchStatusActive
		env.audit.err = errFakeNotFound
		if _, err := env.branches.Disable(ctx, admin.ID, branch.ID, nil); err == nil {
			t.Fatal("Disable must fail when the audit write fails")
		}
		env.audit.err = nil

		env.branchRepo.getByIDErr = errFakeNotFound
		if _, err := env.branches.Enable(ctx, admin.ID, branch.ID); err == nil {
			t.Fatal("Enable must fail when the branch lookup fails")
		}
		env.branchRepo.getByIDErr = nil
		branch.Status = constants.BranchStatusDisabled
		env.uow.err = errFakeNotFound
		if _, err := env.branches.Enable(ctx, admin.ID, branch.ID); err == nil {
			t.Fatal("Enable must fail when the unit of work fails")
		}
		env.uow.err = nil
		branch.Status = constants.BranchStatusDisabled
		env.audit.err = errFakeNotFound
		if _, err := env.branches.Enable(ctx, admin.ID, branch.ID); err == nil {
			t.Fatal("Enable must fail when the audit write fails")
		}
		env.audit.err = nil
		branch.Status = constants.BranchStatusDisabled
		env.branchRepo.statusErr = errFakeNotFound
		if _, err := env.branches.Enable(ctx, admin.ID, branch.ID); err == nil {
			t.Fatal("Enable must fail when the repository status update fails")
		}
	})

	t.Run("idempotent disable and enable", func(t *testing.T) {
		env := newRoleBranchTestEnv(t)
		admin := seedRoleAccount(t, env, "admin@example.com", roleslug.Admin)
		branch := seedRoleBranch(t, env, "IDEM-1")
		if _, err := env.branches.Disable(ctx, admin.ID, branch.ID, nil); err != nil {
			t.Fatalf("Disable: %v", err)
		}
		if _, err := env.branches.Disable(ctx, admin.ID, branch.ID, nil); err != nil {
			t.Fatalf("second Disable: %v", err)
		}
		if _, err := env.branches.Enable(ctx, admin.ID, branch.ID); err != nil {
			t.Fatalf("Enable: %v", err)
		}
		if _, err := env.branches.Enable(ctx, admin.ID, branch.ID); err != nil {
			t.Fatalf("second Enable: %v", err)
		}
	})

	t.Run("list errors", func(t *testing.T) {
		env := newRoleBranchTestEnv(t)
		env.branchRepo.listErr = errFakeNotFound
		if _, err := env.branches.List(ctx, false, "", 20); err == nil {
			t.Fatal("List must fail when the repository fails")
		}
	})
}

func TestRoleGrantUseCaseErrorPaths(t *testing.T) {
	ctx := context.Background()
	env := newRoleBranchTestEnv(t)
	admin := seedRoleAccount(t, env, "admin@example.com", roleslug.Admin)
	target := seedRoleAccount(t, env, "target@example.com")
	branch := seedRoleBranch(t, env, "ROLE-1")
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	req := identitydto.GrantRoleRequest{Email: target.Email, Role: roleslug.Staff, BranchID: &branch.ID}

	t.Run("grant errors", func(t *testing.T) {
		env.uow.err = errFakeNotFound
		if _, err := env.roles.Grant(ctx, actor, req); err == nil {
			t.Fatal("Grant must fail when the unit of work fails")
		}
		env.uow.err = nil
		env.audit.err = errFakeNotFound
		if _, err := env.roles.Grant(ctx, actor, req); err == nil {
			t.Fatal("Grant must fail when the audit write fails")
		}
		env.audit.err = nil
		env.grants.grants = nil
		env.invalidator.err = errFakeNotFound
		if _, err := env.roles.Grant(ctx, actor, req); err == nil {
			t.Fatal("Grant must fail when auth-state invalidation fails")
		}
		env.invalidator.err = nil
		env.grants.grants = nil
		env.branchRepo.getByIDErr = errFakeNotFound
		if _, err := env.roles.Grant(ctx, actor, req); err == nil {
			t.Fatal("Grant must fail when the branch lookup fails")
		}
		env.branchRepo.getByIDErr = nil
		env.grants.grants = nil
		env.accounts.getByEmailErr = errFakeNotFound
		if _, err := env.roles.Grant(ctx, actor, req); err == nil {
			t.Fatal("Grant must fail when the target lookup fails")
		}
		env.accounts.getByEmailErr = nil
		env.grants.grants = nil
		env.grants.existsErr = errFakeNotFound
		if _, err := env.roles.Grant(ctx, actor, req); err == nil {
			t.Fatal("Grant must fail when the duplicate lookup fails")
		}
		env.grants.existsErr = nil
		env.grants.grants = nil
		env.grants.createErr = errFakeNotFound
		if _, err := env.roles.Grant(ctx, actor, req); err == nil {
			t.Fatal("Grant must fail when the repository create fails")
		}
		env.grants.createErr = nil
		env.grants.grants = nil
		env.accounts.incrementErr = errFakeNotFound
		if _, err := env.roles.Grant(ctx, actor, req); err == nil {
			t.Fatal("Grant must fail when token version bump fails")
		}
		env.accounts.incrementErr = nil
		env.grants.grants = nil
		target.Status = constants.AccountStatusDisabled
		if _, err := env.roles.Grant(ctx, actor, req); statusCode(err) != http.StatusForbidden {
			t.Fatalf("inactive target error = %v", err)
		}
		target.Status = constants.AccountStatusActive
	})

	t.Run("revoke errors", func(t *testing.T) {
		seedStaff := func() *entities.RoleGrant {
			env.grants.grants = nil
			grant, err := entities.NewRoleGrant(target.ID, roleslug.Staff, &branch.ID, nil, nil)
			if err != nil {
				t.Fatalf("NewRoleGrant: %v", err)
			}
			env.grants.grants = append(env.grants.grants, grant)
			return grant
		}

		grant := seedStaff()
		env.grants.getByIDErr = errFakeNotFound
		if _, err := env.roles.Revoke(ctx, actor, grant.ID, nil); err == nil {
			t.Fatal("Revoke must fail when the grant lookup fails")
		}
		env.grants.getByIDErr = nil

		env.grants.grants = nil
		adminGrant, _ := entities.NewRoleGrant(admin.ID, roleslug.Admin, nil, nil, nil)
		env.grants.grants = append(env.grants.grants, adminGrant)
		env.grants.countActiveAdminsErr = errFakeNotFound
		if _, err := env.roles.Revoke(ctx, actor, adminGrant.ID, nil); err == nil {
			t.Fatal("Revoke must fail when the last-admin count fails")
		}
		env.grants.countActiveAdminsErr = nil

		grant = seedStaff()
		env.accounts.getByIDErr = errFakeNotFound
		if _, err := env.roles.Revoke(ctx, actor, grant.ID, nil); err == nil {
			t.Fatal("Revoke must fail when the target lookup fails")
		}
		env.accounts.getByIDErr = nil

		grant = seedStaff()
		env.uow.err = errFakeNotFound
		if _, err := env.roles.Revoke(ctx, actor, grant.ID, nil); err == nil {
			t.Fatal("Revoke must fail when the unit of work fails")
		}
		env.uow.err = nil

		grant = seedStaff()
		env.audit.err = errFakeNotFound
		if _, err := env.roles.Revoke(ctx, actor, grant.ID, nil); err == nil {
			t.Fatal("Revoke must fail when the audit write fails")
		}
		env.audit.err = nil

		grant = seedStaff()
		env.invalidator.err = errFakeNotFound
		if _, err := env.roles.Revoke(ctx, actor, grant.ID, nil); err == nil {
			t.Fatal("Revoke must fail when auth-state invalidation fails")
		}
		env.invalidator.err = nil

		grant = seedStaff()
		env.grants.revokeErr = errFakeNotFound
		if _, err := env.roles.Revoke(ctx, actor, grant.ID, nil); err == nil {
			t.Fatal("Revoke must fail when the repository revoke fails")
		}
		env.grants.revokeErr = nil

		grant = seedStaff()
		env.accounts.incrementErr = errFakeNotFound
		if _, err := env.roles.Revoke(ctx, actor, grant.ID, nil); err == nil {
			t.Fatal("Revoke must fail when token version bump fails")
		}
		env.accounts.incrementErr = nil
	})

	t.Run("list errors", func(t *testing.T) {
		env.grants.listErr = errFakeNotFound
		if _, err := env.roles.List(ctx, actor, repositories.RoleGrantFilter{}, repositories.AdminPageRequest{Page: 1, Limit: 20}); err == nil {
			t.Fatal("List must fail when the repository fails")
		}
		env.grants.listErr = nil
		env.accounts.getByIDErr = errFakeNotFound
		if _, err := env.roles.ListForAccount(ctx, actor, target.ID, repositories.AdminPageRequest{Page: 1, Limit: 20}); err == nil {
			t.Fatal("ListForAccount must fail when the account lookup fails")
		}
		env.accounts.getByIDErr = nil
		env.grants.listErr = errFakeNotFound
		if _, err := env.roles.ListForAccount(ctx, actor, target.ID, repositories.AdminPageRequest{Page: 1, Limit: 20}); err == nil {
			t.Fatal("ListForAccount must fail when the repository fails")
		}
	})
}

func TestAdminAccountUseCaseErrorPaths(t *testing.T) {
	ctx := context.Background()
	env := newAdminAccountTestEnv(t)
	admin := seedAdminAccount(t, env, "admin@example.com", roleslug.Admin)
	account := seedAdminAccount(t, env, "staff@example.com", roleslug.Staff)
	branch := seedRoleBranchForAdmin(t, env, "ADM-1")
	grant, err := entities.NewRoleGrant(account.ID, roleslug.Staff, &branch.ID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	env.grants.grants = append(env.grants.grants, grant)

	t.Run("list and get errors", func(t *testing.T) {
		env.accounts.listErr = errFakeNotFound
		if _, err := env.useCase.List(ctx, identitydto.AdminAccountFilter{}, repositories.AdminPageRequest{Page: 1, Limit: 20}); err == nil {
			t.Fatal("List must fail when the account repository fails")
		}
		env.accounts.listErr = nil
		env.grants.listActiveByAccountIDsErr = errFakeNotFound
		if _, err := env.useCase.List(ctx, identitydto.AdminAccountFilter{}, repositories.AdminPageRequest{Page: 1, Limit: 20}); err == nil {
			t.Fatal("List must fail when the grant repository fails")
		}
		env.grants.listActiveByAccountIDsErr = nil
		env.accounts.getByIDErr = errFakeNotFound
		if _, err := env.useCase.Get(ctx, account.ID); err == nil {
			t.Fatal("Get must fail when the account lookup fails")
		}
		env.accounts.getByIDErr = nil
		env.grants.listActiveByAccountErr = errFakeNotFound
		if _, err := env.useCase.Get(ctx, account.ID); err == nil {
			t.Fatal("Get must fail when the active grant lookup fails")
		}
		env.grants.listActiveByAccountErr = nil
		env.grants.listByAccountErr = errFakeNotFound
		if _, err := env.useCase.Get(ctx, account.ID); err == nil {
			t.Fatal("Get must fail when the grant history lookup fails")
		}
		env.grants.listByAccountErr = nil
		env.identities.listErr = errFakeNotFound
		if _, err := env.useCase.Get(ctx, account.ID); err == nil {
			t.Fatal("Get must fail when the identity lookup fails")
		}
		env.identities.listErr = nil
	})

	t.Run("disable and enable errors", func(t *testing.T) {
		account.Status = constants.AccountStatusActive
		env.accounts.statusErr = errFakeNotFound
		if _, err := env.useCase.Disable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Disable must fail when the status update fails")
		}
		env.accounts.statusErr = nil
		account.Status = constants.AccountStatusActive
		env.sessions.revokeAllErr = errFakeNotFound
		if _, err := env.useCase.Disable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Disable must fail when session revocation fails")
		}
		env.sessions.revokeAllErr = nil
		account.Status = constants.AccountStatusActive
		env.audit.err = errFakeNotFound
		if _, err := env.useCase.Disable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Disable must fail when the audit write fails")
		}
		env.audit.err = nil
		account.Status = constants.AccountStatusActive
		env.invalidator.err = errFakeNotFound
		if _, err := env.useCase.Disable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Disable must fail when auth-state invalidation fails")
		}
		env.invalidator.err = nil
		account.Status = constants.AccountStatusActive
		env.uow.err = errFakeNotFound
		if _, err := env.useCase.Disable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Disable must fail when the unit of work fails")
		}
		env.uow.err = nil

		account.Status = constants.AccountStatusDisabled
		env.accounts.statusErr = errFakeNotFound
		if _, err := env.useCase.Enable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Enable must fail when the status update fails")
		}
		env.accounts.statusErr = nil
		account.Status = constants.AccountStatusDisabled
		env.audit.err = errFakeNotFound
		if _, err := env.useCase.Enable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Enable must fail when the audit write fails")
		}
		env.audit.err = nil
		account.Status = constants.AccountStatusDisabled
		env.invalidator.err = errFakeNotFound
		if _, err := env.useCase.Enable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Enable must fail when auth-state invalidation fails")
		}
		env.invalidator.err = nil
		account.Status = constants.AccountStatusDisabled
		env.uow.err = errFakeNotFound
		if _, err := env.useCase.Enable(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("Enable must fail when the unit of work fails")
		}
		env.uow.err = nil
	})

	t.Run("revoke sessions errors", func(t *testing.T) {
		env.accounts.incrementErr = errFakeNotFound
		if err := env.useCase.RevokeSessions(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("RevokeSessions must fail when token version bump fails")
		}
		env.accounts.incrementErr = nil
		env.sessions.revokeAllErr = errFakeNotFound
		if err := env.useCase.RevokeSessions(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("RevokeSessions must fail when session revocation fails")
		}
		env.sessions.revokeAllErr = nil
		env.audit.err = errFakeNotFound
		if err := env.useCase.RevokeSessions(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("RevokeSessions must fail when the audit write fails")
		}
		env.audit.err = nil
		env.invalidator.err = errFakeNotFound
		if err := env.useCase.RevokeSessions(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("RevokeSessions must fail when auth-state invalidation fails")
		}
		env.invalidator.err = nil
		env.uow.err = errFakeNotFound
		if err := env.useCase.RevokeSessions(ctx, admin.ID, account.ID); err == nil {
			t.Fatal("RevokeSessions must fail when the unit of work fails")
		}
	})

	t.Run("last admin guard", func(t *testing.T) {
		env := newAdminAccountTestEnv(t)
		admin := seedAdminAccount(t, env, "admin2@example.com", roleslug.Admin)
		env.grants.existsErr = errFakeNotFound
		if _, err := env.useCase.Disable(ctx, admin.ID, admin.ID); err == nil {
			t.Fatal("Disable must fail when the admin grant lookup fails")
		}
		env.grants.existsErr = nil
		env.grants.countActiveAdminsErr = errFakeNotFound
		if _, err := env.useCase.Disable(ctx, admin.ID, admin.ID); err == nil {
			t.Fatal("Disable must fail when the admin count fails")
		}
	})
}

func seedRoleBranchForAdmin(t *testing.T, env *adminAccountTestEnv, code string) *entities.Branch {
	t.Helper()
	branch, err := entities.NewBranch(code, "Branch "+code, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	env.branches.put(branch)
	return branch
}

func TestSessionUseCaseErrorPaths(t *testing.T) {
	ctx := context.Background()
	env := newSessionTestEnv(t)
	account := seedSessionAccount(t, env)
	grant, err := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	env.grants.grants = append(env.grants.grants, grant)

	t.Run("refresh errors", func(t *testing.T) {
		session := seedRefreshSession(t, env, account.ID, uuid.New(), "refresh-error", env.clock.Now().Add(24*time.Hour))
		_ = session
		env.tokens.signErr = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-error"); err == nil {
			t.Fatal("Refresh must fail when access token signing fails")
		}
		env.tokens.signErr = nil
		env.tokens.refreshErr = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-error"); err == nil {
			t.Fatal("Refresh must fail when refresh token creation fails")
		}
		env.tokens.refreshErr = nil
		env.sessions.rotateErr = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-error"); err == nil {
			t.Fatal("Refresh must fail when rotation fails")
		}
		env.sessions.rotateErr = nil
		env.sessions.createErr = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-error"); err == nil {
			t.Fatal("Refresh must fail when creating the rotated session fails")
		}
		env.sessions.createErr = nil
		env.accounts.getByIDErr = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-error"); err == nil {
			t.Fatal("Refresh must fail when the account lookup fails")
		}
		env.accounts.getByIDErr = nil
		env.grants.listActiveByAccountErr = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-error"); err == nil {
			t.Fatal("Refresh must fail when the grant lookup fails")
		}
		env.grants.listActiveByAccountErr = nil
		env.sessions.getByTokenErr = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-error"); err == nil {
			t.Fatal("Refresh must fail when the session lookup fails")
		}
		env.sessions.getByTokenErr = nil
	})

	t.Run("refresh reuse errors", func(t *testing.T) {
		env := newSessionTestEnv(t)
		account := seedSessionAccount(t, env)
		grant, _ := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
		env.grants.grants = append(env.grants.grants, grant)
		rotated := false
		env.sessions.rotateOverride = &rotated
		session := seedRefreshSession(t, env, account.ID, uuid.New(), "refresh-reuse", env.clock.Now().Add(24*time.Hour))
		session.RotatedAt = &session.CreatedAt
		env.uow.err = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-reuse"); err == nil {
			t.Fatal("Refresh reuse must fail when family revoke fails")
		}
		env.uow.err = nil
		env.audit.err = errFakeNotFound
		if _, err := env.useCase.Refresh(ctx, "refresh-reuse"); err == nil {
			t.Fatal("Refresh reuse must fail when the audit write fails")
		}
	})

	t.Run("logout errors", func(t *testing.T) {
		env := newSessionTestEnv(t)
		account := seedSessionAccount(t, env)
		session := seedRefreshSession(t, env, account.ID, uuid.New(), "logout-error", env.clock.Now().Add(24*time.Hour))
		env.sessions.getByTokenErr = errFakeNotFound
		if err := env.useCase.Logout(ctx, account.ID, "logout-error"); err == nil {
			t.Fatal("Logout must fail when the session lookup fails")
		}
		env.sessions.getByTokenErr = nil
		env.sessions.revokeFamilyErr = errFakeNotFound
		if err := env.useCase.Logout(ctx, account.ID, "logout-error"); err == nil {
			t.Fatal("Logout must fail when family revocation fails")
		}
		env.sessions.revokeFamilyErr = nil
		_ = session
		if err := env.useCase.Logout(ctx, uuid.New(), "logout-error"); statusCode(err) != http.StatusUnauthorized {
			t.Fatalf("logout other account error = %v", err)
		}
	})

	t.Run("logout all errors", func(t *testing.T) {
		env := newSessionTestEnv(t)
		account := seedSessionAccount(t, env)
		env.accounts.incrementErr = errFakeNotFound
		if err := env.useCase.LogoutAll(ctx, account.ID); err == nil {
			t.Fatal("LogoutAll must fail when token version bump fails")
		}
		env.accounts.incrementErr = nil
		env.sessions.revokeAllErr = errFakeNotFound
		if err := env.useCase.LogoutAll(ctx, account.ID); err == nil {
			t.Fatal("LogoutAll must fail when session revocation fails")
		}
		env.sessions.revokeAllErr = nil
		env.audit.err = errFakeNotFound
		if err := env.useCase.LogoutAll(ctx, account.ID); err == nil {
			t.Fatal("LogoutAll must fail when the audit write fails")
		}
		env.audit.err = nil
		env.invalidator.err = errFakeNotFound
		if err := env.useCase.LogoutAll(ctx, account.ID); err == nil {
			t.Fatal("LogoutAll must fail when auth-state invalidation fails")
		}
		env.invalidator.err = nil
		env.uow.err = errFakeNotFound
		if err := env.useCase.LogoutAll(ctx, account.ID); err == nil {
			t.Fatal("LogoutAll must fail when the unit of work fails")
		}
	})
}
