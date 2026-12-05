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

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

type accountInviteTestEnv struct {
	useCase     *AccountInviteUseCase
	clock       *testClock
	accounts    *fakeAccountRepository
	grants      *fakeRoleGrantRepository
	branches    *fakeBranchRepository
	invites     *fakeAccountInviteRepository
	tokens      *fakeInviteTokenStore
	cooldowns   *fakeCooldownStore
	invalidator *fakeAuthStateInvalidator
	outbox      *fakeOutboxRepository
	audit       *fakeAuditRecorder
	uow         *fakeUnitOfWork
}

func newAccountInviteTestEnv(t *testing.T) *accountInviteTestEnv {
	t.Helper()

	clock := newTestClock()
	uow := &fakeUnitOfWork{}
	env := &accountInviteTestEnv{
		clock:       clock,
		accounts:    newFakeAccountRepository(),
		grants:      newFakeRoleGrantRepository(),
		branches:    newFakeBranchRepository(),
		invites:     newFakeAccountInviteRepository(),
		tokens:      newFakeInviteTokenStore(),
		cooldowns:   newFakeCooldownStore(clock),
		invalidator: newFakeAuthStateInvalidator(),
		outbox:      newFakeOutboxRepository(uow),
		audit:       newFakeAuditRecorder(uow),
		uow:         uow,
	}
	useCase, err := NewAccountInviteUseCase(AccountInviteUseCaseDeps{
		UnitOfWork:     uow,
		Accounts:       env.accounts,
		RoleGrants:     env.grants,
		Branches:       env.branches,
		Invites:        env.invites,
		InviteTokens:   env.tokens,
		Cooldowns:      env.cooldowns,
		Invalidator:    env.invalidator,
		Passwords:      fakePasswordHasher{},
		Outbox:         env.outbox,
		Audit:          env.audit,
		InviteTTL:      72 * time.Hour,
		ResendCooldown: time.Minute,
		Producer:       "commerce",
		Now:            clock.Now,
	})
	if err != nil {
		t.Fatalf("NewAccountInviteUseCase: %v", err)
	}
	env.useCase = useCase
	return env
}

func seedInviteBranch(t *testing.T, env *accountInviteTestEnv, code string) *entities.Branch {
	t.Helper()
	branch, err := entities.NewBranch(code, "Branch "+code, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewBranch: %v", err)
	}
	env.branches.put(branch)
	return branch
}

func seedInviteAdmin(t *testing.T, env *accountInviteTestEnv) *entities.Account {
	t.Helper()
	account, err := entities.NewAccount("admin@example.com", "Admin", nil, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(account)
	grant, err := entities.NewRoleGrant(account.ID, roleslug.Admin, nil, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	env.grants.grants = append(env.grants.grants, grant)
	return account
}

func TestAccountInviteCreateByAdmin(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "HCM-1")
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}

	view, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email:    "staff@example.com",
		Role:     roleslug.Staff,
		BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if view.Status != constants.InviteStatusPending || view.Role != roleslug.Staff {
		t.Fatalf("view = %+v", view)
	}
	if len(env.tokens.tokens) != 1 || env.tokens.tokens[view.ID] == "" {
		t.Fatalf("invite token was not cached: %+v", env.tokens.tokens)
	}
	if len(env.outbox.records) != 1 || env.outbox.records[0].Topic != eventTypeAccountInviteCreated {
		t.Fatalf("outbox = %+v", env.outbox.records)
	}
	if len(env.audit.entries) != 1 || env.audit.entries[0].Action != auditActionAccountInviteCreate {
		t.Fatalf("audit = %+v", env.audit.entries)
	}
}

func TestAccountInviteManagerScope(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	manager, _ := entities.NewAccount("manager@example.com", "Manager", nil, nil)
	env.accounts.put(manager)
	branchA := seedInviteBranch(t, env, "A-1")
	branchB := seedInviteBranch(t, env, "B-1")
	managerGrant, _ := entities.NewRoleGrant(manager.ID, roleslug.Manager, &branchA.ID, nil, nil)
	env.grants.grants = append(env.grants.grants, managerGrant)
	actor := Actor{AccountID: manager.ID, Roles: []roleslug.RoleSlug{roleslug.Manager}}

	if _, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: "staff@example.com", Role: roleslug.Staff, BranchID: branchA.ID,
	}); err != nil {
		t.Fatalf("manager invite own branch: %v", err)
	}
	_, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: "staff2@example.com", Role: roleslug.Staff, BranchID: branchB.ID,
	})
	wantStatus(t, err, http.StatusForbidden)

	_, err = env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: "manager2@example.com", Role: roleslug.Manager, BranchID: branchA.ID,
	})
	wantStatus(t, err, http.StatusForbidden)
}

func TestAccountInviteAcceptCreatesAccount(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "HCM-1")
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	view, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: "new.staff@example.com", Role: roleslug.Staff, BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	token := env.tokens.tokens[view.ID]

	acceptance, err := env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{
		Token:       token,
		DisplayName: sessionStringPtr("New Staff"),
		Password:    sessionStringPtr("NewPass1!"),
		Phone:       sessionStringPtr("+84901234567"),
	})
	if err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if !acceptance.AccountCreated || acceptance.Role != roleslug.Staff {
		t.Fatalf("acceptance = %+v", acceptance)
	}
	account, err := env.accounts.GetByID(context.Background(), acceptance.AccountID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if account.Email != "new.staff@example.com" || account.PasswordHash == nil {
		t.Fatalf("account = %+v", account)
	}
	invite, _ := env.invites.GetByID(context.Background(), view.ID)
	if invite.Status != constants.InviteStatusAccepted || invite.AcceptedBy == nil {
		t.Fatalf("invite = %+v", invite)
	}
	if _, ok := env.tokens.tokens[view.ID]; ok {
		t.Fatal("the cached invite token must be deleted after accept")
	}
}

func TestAccountInviteAcceptExistingAccountAndErrors(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "HCM-1")
	existing, _ := entities.NewAccount("existing@example.com", "Existing", nil, nil)
	env.accounts.put(existing)
	other, _ := entities.NewAccount("other@example.com", "Other", nil, nil)
	env.accounts.put(other)
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}

	view, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: existing.Email, Role: roleslug.Staff, BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	token := env.tokens.tokens[view.ID]

	_, err = env.useCase.Accept(context.Background(), other.ID, identitydto.AcceptAccountInviteRequest{Token: token})
	wantStatus(t, err, http.StatusForbidden)

	acceptance, err := env.useCase.Accept(context.Background(), existing.ID, identitydto.AcceptAccountInviteRequest{Token: token})
	if err != nil {
		t.Fatalf("Accept existing: %v", err)
	}
	if acceptance.AccountCreated || acceptance.AccountID != existing.ID {
		t.Fatalf("acceptance = %+v", acceptance)
	}

	_, err = env.useCase.Accept(context.Background(), existing.ID, identitydto.AcceptAccountInviteRequest{Token: token})
	wantStatus(t, err, http.StatusBadRequest)

	dup, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: existing.Email, Role: roleslug.Staff, BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("Create duplicate: %v", err)
	}
	_, err = env.useCase.Accept(context.Background(), existing.ID, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[dup.ID]})
	wantStatus(t, err, http.StatusConflict)
}

func TestAccountInviteManagerManageAndInviterAuthority(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "A-1")
	other := seedInviteBranch(t, env, "B-1")
	manager, _ := entities.NewAccount("manager@example.com", "Manager", nil, nil)
	env.accounts.put(manager)
	managerGrant, _ := entities.NewRoleGrant(manager.ID, roleslug.Manager, &branch.ID, nil, nil)
	env.grants.grants = append(env.grants.grants, managerGrant)

	adminActor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	view, err := env.useCase.Create(context.Background(), adminActor, identitydto.CreateAccountInviteRequest{
		Email: "staff@example.com", Role: roleslug.Staff, BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("admin create: %v", err)
	}
	managerActor := Actor{AccountID: manager.ID, Roles: []roleslug.RoleSlug{roleslug.Manager}}
	if _, err := env.useCase.Resend(context.Background(), managerActor, view.ID); statusCode(err) != http.StatusTooManyRequests {
		t.Fatalf("manager resend cooldown error = %v", err)
	}
	env.clock.Advance(2 * time.Minute)
	if _, err := env.useCase.Resend(context.Background(), managerActor, view.ID); err != nil {
		t.Fatalf("manager resend: %v", err)
	}
	if _, err := env.useCase.Revoke(context.Background(), managerActor, view.ID); err != nil {
		t.Fatalf("manager revoke: %v", err)
	}

	otherView, err := env.useCase.Create(context.Background(), adminActor, identitydto.CreateAccountInviteRequest{
		Email: "other@example.com", Role: roleslug.Staff, BranchID: other.ID,
	})
	if err != nil {
		t.Fatalf("create other: %v", err)
	}
	if _, err := env.useCase.Revoke(context.Background(), managerActor, otherView.ID); statusCode(err) != http.StatusForbidden {
		t.Fatalf("manager other branch error = %v", err)
	}

	// A Manager may create and accept their own Staff invite.
	managerView, err := env.useCase.Create(context.Background(), managerActor, identitydto.CreateAccountInviteRequest{
		Email: "managed@example.com", Role: roleslug.Staff, BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("manager create: %v", err)
	}
	acceptance, err := env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{
		Token:       env.tokens.tokens[managerView.ID],
		DisplayName: sessionStringPtr("Managed Staff"),
		Password:    sessionStringPtr("NewPass1!"),
		Phone:       sessionStringPtr("+84901234567"),
	})
	if err != nil || !acceptance.AccountCreated {
		t.Fatalf("manager invite accept = %+v, %v", acceptance, err)
	}
}

func TestAccountInviteAcceptRejectsExpiredDisabledAndUnauthorizedInviter(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "A-1")
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}

	expired, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{Email: "expired@example.com", Role: roleslug.Staff, BranchID: branch.ID})
	if err != nil {
		t.Fatalf("create expired: %v", err)
	}
	invite, _ := env.invites.GetByID(context.Background(), expired.ID)
	invite.ExpiresAt = env.clock.Now().Add(-time.Hour)
	_, err = env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[expired.ID]})
	wantStatus(t, err, http.StatusBadRequest)
	if _, err := env.useCase.Resend(context.Background(), actor, expired.ID); statusCode(err) != http.StatusConflict {
		t.Fatalf("resend expired error = %v", err)
	}

	disabledBranch, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{Email: "disabled@example.com", Role: roleslug.Staff, BranchID: branch.ID})
	if err != nil {
		t.Fatalf("create disabled: %v", err)
	}
	branch.Status = constants.BranchStatusDisabled
	token := env.tokens.tokens[disabledBranch.ID]
	_, err = env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{
		Token: token, DisplayName: sessionStringPtr("Disabled"), Password: sessionStringPtr("NewPass1!"), Phone: sessionStringPtr("+84901234567"),
	})
	wantStatus(t, err, http.StatusConflict)
	branch.Status = constants.BranchStatusActive

	unauthorized, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{Email: "unauth@example.com", Role: roleslug.Staff, BranchID: branch.ID})
	if err != nil {
		t.Fatalf("create unauthorized: %v", err)
	}
	env.grants.grants = nil
	unauthToken := env.tokens.tokens[unauthorized.ID]
	_, err = env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{
		Token: unauthToken, DisplayName: sessionStringPtr("Unauth"), Password: sessionStringPtr("NewPass1!"), Phone: sessionStringPtr("+84901234567"),
	})
	wantStatus(t, err, http.StatusForbidden)
}

func TestAccountInviteRevokeAlreadyRevoked(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "A-1")
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	view, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{Email: "revoke@example.com", Role: roleslug.Staff, BranchID: branch.ID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := env.useCase.Revoke(context.Background(), actor, view.ID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if _, err := env.useCase.Revoke(context.Background(), actor, view.ID); statusCode(err) != http.StatusConflict {
		t.Fatalf("second revoke error = %v", err)
	}
}

func TestAccountInviteAnonymousValidation(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "A-1")
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	view, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: "new@example.com", Role: roleslug.Staff, BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	_, err = env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]})
	wantStatus(t, err, http.StatusBadRequest)
	_, err = env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{
		Token:       env.tokens.tokens[view.ID],
		DisplayName: sessionStringPtr("X"),
		Password:    sessionStringPtr("weak"),
		Phone:       sessionStringPtr("bad"),
	})
	wantStatus(t, err, http.StatusBadRequest)
}

func TestAccountInviteErrorPaths(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "A-1")
	disabled := seedInviteBranch(t, env, "B-1")
	disabled.Status = constants.BranchStatusDisabled
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}

	_, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{Email: "x@example.com", Role: roleslug.Guardian, BranchID: branch.ID})
	wantStatus(t, err, http.StatusBadRequest)
	_, err = env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{Email: "x@example.com", Role: roleslug.Staff, BranchID: uuid.New()})
	wantStatus(t, err, http.StatusNotFound)
	_, err = env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{Email: "x@example.com", Role: roleslug.Staff, BranchID: disabled.ID})
	wantStatus(t, err, http.StatusConflict)
	manager, _ := entities.NewAccount("manager2@example.com", "Manager", nil, nil)
	env.accounts.put(manager)
	_, err = env.useCase.Create(context.Background(), Actor{AccountID: manager.ID, Roles: []roleslug.RoleSlug{roleslug.Manager}}, identitydto.CreateAccountInviteRequest{Email: "x@example.com", Role: roleslug.Staff, BranchID: branch.ID})
	wantStatus(t, err, http.StatusForbidden)

	if _, err := env.useCase.Revoke(context.Background(), actor, uuid.New()); statusCode(err) != http.StatusNotFound {
		t.Fatalf("revoke missing error = %v", err)
	}
	if _, err := env.useCase.Resend(context.Background(), actor, uuid.New()); statusCode(err) != http.StatusNotFound {
		t.Fatalf("resend missing error = %v", err)
	}
	if _, err := env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: "missing"}); statusCode(err) != http.StatusBadRequest {
		t.Fatalf("accept missing token error = %v", err)
	}

	existing, _ := entities.NewAccount("existing2@example.com", "Existing", nil, nil)
	env.accounts.put(existing)
	view, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{Email: existing.Email, Role: roleslug.Staff, BranchID: branch.ID})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	_, err = env.useCase.Accept(context.Background(), uuid.Nil, identitydto.AcceptAccountInviteRequest{
		Token:       env.tokens.tokens[view.ID],
		DisplayName: sessionStringPtr("New Staff"),
		Password:    sessionStringPtr("NewPass1!"),
		Phone:       sessionStringPtr("+84901234567"),
	})
	wantStatus(t, err, http.StatusConflict)
}

func statusCode(err error) int {
	if err == nil {
		return 0
	}
	appErr := apperror.From(err)
	if appErr == nil {
		return 0
	}
	return appErr.Status
}

func TestAccountInviteListScopesManager(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "A-1")
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	if _, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: "staff@example.com", Role: roleslug.Staff, BranchID: branch.ID,
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	page, err := env.useCase.List(context.Background(), actor, repositories.AccountInviteFilter{}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("admin list: %v", err)
	}
	if page.TotalItems != 1 {
		t.Fatalf("admin total = %d", page.TotalItems)
	}

	manager, _ := entities.NewAccount("manager@example.com", "Manager", nil, nil)
	env.accounts.put(manager)
	managerGrant, _ := entities.NewRoleGrant(manager.ID, roleslug.Manager, &branch.ID, nil, nil)
	env.grants.grants = append(env.grants.grants, managerGrant)
	managerActor := Actor{AccountID: manager.ID, Roles: []roleslug.RoleSlug{roleslug.Manager}}
	_, err = env.useCase.List(context.Background(), managerActor, repositories.AccountInviteFilter{}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	wantStatus(t, err, http.StatusForbidden)
	mgrPage, err := env.useCase.List(context.Background(), managerActor, repositories.AccountInviteFilter{BranchID: &branch.ID}, repositories.AdminPageRequest{Page: 1, Limit: 20})
	if err != nil {
		t.Fatalf("manager list: %v", err)
	}
	if mgrPage.TotalItems != 1 {
		t.Fatalf("manager total = %d", mgrPage.TotalItems)
	}
}

func TestAccountInviteResendAndRevoke(t *testing.T) {
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "HCM-1")
	actor := Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}
	view, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email: "staff@example.com", Role: roleslug.Staff, BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	token := env.tokens.tokens[view.ID]

	_, err = env.useCase.Resend(context.Background(), actor, view.ID)
	wantStatus(t, err, http.StatusTooManyRequests)
	env.clock.Advance(2 * time.Minute)
	resent, err := env.useCase.Resend(context.Background(), actor, view.ID)
	if err != nil {
		t.Fatalf("Resend: %v", err)
	}
	if !resent.ExpiresAt.After(view.ExpiresAt) {
		t.Fatalf("resend expiry = %v, want after %v", resent.ExpiresAt, view.ExpiresAt)
	}
	if env.tokens.tokens[view.ID] != token {
		t.Fatal("resend must keep the same cached token")
	}

	revoked, err := env.useCase.Revoke(context.Background(), actor, view.ID)
	if err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if revoked.Status != constants.InviteStatusRevoked {
		t.Fatalf("revoked = %+v", revoked)
	}
	if _, ok := env.tokens.tokens[view.ID]; ok {
		t.Fatal("revoke must delete the cached token")
	}
}
