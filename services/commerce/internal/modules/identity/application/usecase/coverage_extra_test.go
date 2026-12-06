package usecase

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func newInviteFixture(t *testing.T) (*accountInviteTestEnv, Actor, *entities.Branch) {
	t.Helper()
	env := newAccountInviteTestEnv(t)
	admin := seedInviteAdmin(t, env)
	branch := seedInviteBranch(t, env, "HCM-1")
	return env, Actor{AccountID: admin.ID, Roles: []roleslug.RoleSlug{roleslug.Admin}}, branch
}

func createInviteForTest(t *testing.T, env *accountInviteTestEnv, actor Actor, branch *entities.Branch, email string) *identitydto.AccountInviteView {
	t.Helper()
	view, err := env.useCase.Create(context.Background(), actor, identitydto.CreateAccountInviteRequest{
		Email:    email,
		Role:     roleslug.Staff,
		BranchID: branch.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	return view
}

func TestAccountInviteCreateErrorPaths(t *testing.T) {
	ctx := context.Background()

	t.Run("unit of work", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		env.uow.err = errFakeNotFound
		if _, err := env.useCase.Create(ctx, actor, identitydto.CreateAccountInviteRequest{Email: "uow@example.com", Role: roleslug.Staff, BranchID: branch.ID}); err == nil {
			t.Fatal("Create must fail when the unit of work fails")
		}
		if len(env.tokens.tokens) != 0 {
			t.Fatal("failed Create must delete the cached invite token")
		}
	})

	t.Run("outbox", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		env.outbox.createErr = errFakeNotFound
		if _, err := env.useCase.Create(ctx, actor, identitydto.CreateAccountInviteRequest{Email: "outbox@example.com", Role: roleslug.Staff, BranchID: branch.ID}); err == nil {
			t.Fatal("Create must fail when the outbox write fails")
		}
	})

	t.Run("audit", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		env.audit.err = errFakeNotFound
		if _, err := env.useCase.Create(ctx, actor, identitydto.CreateAccountInviteRequest{Email: "audit@example.com", Role: roleslug.Staff, BranchID: branch.ID}); err == nil {
			t.Fatal("Create must fail when the audit write fails")
		}
	})

	t.Run("token store", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		env.tokens.saveErr = errFakeNotFound
		if _, err := env.useCase.Create(ctx, actor, identitydto.CreateAccountInviteRequest{Email: "token@example.com", Role: roleslug.Staff, BranchID: branch.ID}); err == nil {
			t.Fatal("Create must fail when the token store fails")
		}
	})

	t.Run("branch repository", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		env.branches.getByIDErr = errFakeNotFound
		if _, err := env.useCase.Create(ctx, actor, identitydto.CreateAccountInviteRequest{Email: "branch@example.com", Role: roleslug.Staff, BranchID: branch.ID}); err == nil {
			t.Fatal("Create must fail when the branch lookup fails")
		}
	})

	t.Run("manager grant lookup", func(t *testing.T) {
		env, _, branch := newInviteFixture(t)
		manager, err := entities.NewAccount("manager@example.com", "Manager", nil, nil)
		if err != nil {
			t.Fatalf("NewAccount: %v", err)
		}
		env.accounts.put(manager)
		env.grants.getActiveErr = errFakeNotFound
		actor := Actor{AccountID: manager.ID, Roles: []roleslug.RoleSlug{roleslug.Manager}}
		if _, err := env.useCase.Create(ctx, actor, identitydto.CreateAccountInviteRequest{Email: "manager@example.com", Role: roleslug.Staff, BranchID: branch.ID}); err == nil {
			t.Fatal("Create must fail when the manager grant lookup fails")
		}
	})

	t.Run("invite repository", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		env.invites.createErr = errFakeNotFound
		if _, err := env.useCase.Create(ctx, actor, identitydto.CreateAccountInviteRequest{Email: "repo@example.com", Role: roleslug.Staff, BranchID: branch.ID}); err == nil {
			t.Fatal("Create must fail when the invite repository fails")
		}
	})
}

func TestAccountInviteRevokeAndResendErrorPaths(t *testing.T) {
	ctx := context.Background()

	t.Run("revoke unit of work", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "revoke-uow@example.com")
		env.uow.err = errFakeNotFound
		if _, err := env.useCase.Revoke(ctx, actor, view.ID); err == nil {
			t.Fatal("Revoke must fail when the unit of work fails")
		}
	})

	t.Run("revoke audit", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "revoke-audit@example.com")
		env.audit.err = errFakeNotFound
		if _, err := env.useCase.Revoke(ctx, actor, view.ID); err == nil {
			t.Fatal("Revoke must fail when the audit write fails")
		}
	})

	t.Run("revoke repository", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "revoke-repo@example.com")
		env.invites.revokeErr = errFakeNotFound
		if _, err := env.useCase.Revoke(ctx, actor, view.ID); err == nil {
			t.Fatal("Revoke must fail when the invite repository fails")
		}
	})

	t.Run("revoke lookup", func(t *testing.T) {
		env, actor, _ := newInviteFixture(t)
		env.invites.getByIDErr = errFakeNotFound
		if _, err := env.useCase.Revoke(ctx, actor, uuid.New()); err == nil {
			t.Fatal("Revoke must fail when the invite lookup fails")
		}
	})

	t.Run("resend unit of work", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "resend-uow@example.com")
		env.clock.Advance(2 * time.Minute)
		env.uow.err = errFakeNotFound
		if _, err := env.useCase.Resend(ctx, actor, view.ID); err == nil {
			t.Fatal("Resend must fail when the unit of work fails")
		}
	})

	t.Run("resend audit", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "resend-audit@example.com")
		env.clock.Advance(2 * time.Minute)
		env.audit.err = errFakeNotFound
		if _, err := env.useCase.Resend(ctx, actor, view.ID); err == nil {
			t.Fatal("Resend must fail when the audit write fails")
		}
	})

	t.Run("resend cooldown", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "resend-cooldown@example.com")
		env.cooldowns.inCooldownErr = errFakeNotFound
		if _, err := env.useCase.Resend(ctx, actor, view.ID); err == nil {
			t.Fatal("Resend must fail when the cooldown store fails")
		}
	})

	t.Run("resend token store", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "resend-token@example.com")
		env.clock.Advance(2 * time.Minute)
		env.tokens.getErr = errFakeNotFound
		if _, err := env.useCase.Resend(ctx, actor, view.ID); err == nil {
			t.Fatal("Resend must fail when the token store fails")
		}
	})

	t.Run("resend repository", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "resend-repo@example.com")
		env.clock.Advance(2 * time.Minute)
		env.invites.resendErr = errFakeNotFound
		if _, err := env.useCase.Resend(ctx, actor, view.ID); err == nil {
			t.Fatal("Resend must fail when the invite repository fails")
		}
	})

	t.Run("resend lookup", func(t *testing.T) {
		env, actor, _ := newInviteFixture(t)
		env.invites.getByIDErr = errFakeNotFound
		if _, err := env.useCase.Resend(ctx, actor, uuid.New()); err == nil {
			t.Fatal("Resend must fail when the invite lookup fails")
		}
	})

	t.Run("list repository", func(t *testing.T) {
		env, actor, _ := newInviteFixture(t)
		env.invites.listErr = errFakeNotFound
		if _, err := env.useCase.List(ctx, actor, repositories.AccountInviteFilter{}, repositories.AdminPageRequest{Page: 1, Limit: 20}); err == nil {
			t.Fatal("List must fail when the invite repository fails")
		}
	})
}

func TestAccountInviteAcceptErrorPaths(t *testing.T) {
	ctx := context.Background()

	t.Run("unit of work", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-uow@example.com")
		env.uow.err = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when the unit of work fails")
		}
	})

	t.Run("audit", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-audit@example.com")
		env.audit.err = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when the audit write fails")
		}
	})

	t.Run("invalidator", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-invalidator@example.com")
		env.invalidator.err = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when auth-state invalidation fails")
		}
	})

	t.Run("token lookup", func(t *testing.T) {
		env, _, _ := newInviteFixture(t)
		env.invites.getByTokenErr = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: "token"}); err == nil {
			t.Fatal("Accept must fail when the invite lookup fails")
		}
	})

	t.Run("account lookup", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-account@example.com")
		env.accounts.getByEmailErr = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when the account lookup fails")
		}
	})

	t.Run("account create", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-create@example.com")
		env.accounts.createErr = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when account creation fails")
		}
	})

	t.Run("role grant lookup", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-grant@example.com")
		env.grants.existsErr = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when the grant lookup fails")
		}
	})

	t.Run("role grant create", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-grant-create@example.com")
		env.grants.createErr = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when grant creation fails")
		}
	})

	t.Run("invite accept", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-invite@example.com")
		env.invites.acceptErr = errFakeNotFound
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when the invite accept update fails")
		}
	})

	t.Run("password hash", func(t *testing.T) {
		env, actor, branch := newInviteFixture(t)
		view := createInviteForTest(t, env, actor, branch, "accept-hash@example.com")
		env.useCase.passwords = fakePasswordHasher{err: errFakeNotFound}
		if _, err := env.useCase.Accept(ctx, uuid.Nil, identitydto.AcceptAccountInviteRequest{Token: env.tokens.tokens[view.ID]}); err == nil {
			t.Fatal("Accept must fail when password hashing fails")
		}
	})
}

func TestPasswordResetErrorPaths(t *testing.T) {
	ctx := context.Background()

	t.Run("resend success and cooldown", func(t *testing.T) {
		env := newPasswordTestEnv(t, "123456")
		account := seedPasswordAccount(t, env, nil)
		if err := env.reset.ResendOTP(ctx, identitydto.ResendForgotPasswordOTPRequest{Email: account.Email}); err != nil {
			t.Fatalf("ResendOTP: %v", err)
		}
		err := env.reset.ResendOTP(ctx, identitydto.ResendForgotPasswordOTPRequest{Email: account.Email})
		wantStatus(t, err, http.StatusTooManyRequests)
	})

	t.Run("request otp errors", func(t *testing.T) {
		env := newPasswordTestEnv(t, "123456")
		account := seedPasswordAccount(t, env, nil)
		env.otpGen.err = errFakeNotFound
		if err := env.reset.ForgotPassword(ctx, identitydto.ForgotPasswordRequest{Email: account.Email}); err == nil {
			t.Fatal("ForgotPassword must fail when OTP generation fails")
		}
		env.otpGen.err = nil
		env.otp.issueErr = errFakeNotFound
		if err := env.reset.ForgotPassword(ctx, identitydto.ForgotPasswordRequest{Email: account.Email}); err == nil {
			t.Fatal("ForgotPassword must fail when OTP storage fails")
		}
		env.otp.issueErr = nil
		env.outbox.createErr = errFakeNotFound
		if err := env.reset.ForgotPassword(ctx, identitydto.ForgotPasswordRequest{Email: account.Email}); err == nil {
			t.Fatal("ForgotPassword must fail when the outbox write fails")
		}
		if _, err := env.otp.GetCode(ctx, ports.OTPPurposePasswordReset, account.ID); err == nil {
			t.Fatal("failed event write must clear the issued OTP")
		}
	})

	t.Run("confirm errors", func(t *testing.T) {
		env := newPasswordTestEnv(t)
		account := seedPasswordAccount(t, env, nil)
		if err := env.otp.Issue(ctx, ports.OTPPurposePasswordReset, account.ID, "123456"); err != nil {
			t.Fatalf("issue otp: %v", err)
		}
		env.otp.getErr = errFakeNotFound
		if _, err := env.reset.ConfirmOTP(ctx, identitydto.ConfirmForgotPasswordOTPRequest{Email: account.Email, OTPCode: "123456"}); err == nil {
			t.Fatal("ConfirmOTP must fail when the OTP store fails")
		}
		env.otp.getErr = nil
		env.otp.recordFailureErr = errFakeNotFound
		if _, err := env.reset.ConfirmOTP(ctx, identitydto.ConfirmForgotPasswordOTPRequest{Email: account.Email, OTPCode: "654321"}); err == nil {
			t.Fatal("ConfirmOTP must fail when recording a failed attempt fails")
		}
		env.otp.recordFailureErr = nil
		env.otp.clearErr = errFakeNotFound
		if _, err := env.reset.ConfirmOTP(ctx, identitydto.ConfirmForgotPasswordOTPRequest{Email: account.Email, OTPCode: "123456"}); err == nil {
			t.Fatal("ConfirmOTP must fail when clearing the OTP fails")
		}
		env.otp.clearErr = nil
		env.resets.saveErr = errFakeNotFound
		if _, err := env.reset.ConfirmOTP(ctx, identitydto.ConfirmForgotPasswordOTPRequest{Email: account.Email, OTPCode: "123456"}); err == nil {
			t.Fatal("ConfirmOTP must fail when saving the reset token fails")
		}
	})

	t.Run("reset errors", func(t *testing.T) {
		env := newPasswordTestEnv(t)
		account := seedPasswordAccount(t, env, nil)
		env.resets.takeErr = errFakeNotFound
		if err := env.reset.ResetPassword(ctx, identitydto.ResetPasswordRequest{ResetToken: "token", NewPassword: "NewPass1!"}); err == nil {
			t.Fatal("ResetPassword must fail when the reset token store fails")
		}
		env.resets.takeErr = nil
		env.accounts.getByIDErr = errFakeNotFound
		if err := env.resets.SaveToken(ctx, "token", account.ID); err != nil {
			t.Fatalf("SaveToken: %v", err)
		}
		if err := env.reset.ResetPassword(ctx, identitydto.ResetPasswordRequest{ResetToken: "token", NewPassword: "NewPass1!"}); err == nil {
			t.Fatal("ResetPassword must fail when the account lookup fails")
		}
	})

	t.Run("writer errors", func(t *testing.T) {
		env := newPasswordTestEnv(t)
		current := fakePasswordPrefix + "OldPass1!"
		account := seedPasswordAccount(t, env, &current)
		env.uow.err = errFakeNotFound
		if err := env.change.ChangePassword(ctx, account.ID, identitydto.ChangePasswordRequest{CurrentPassword: sessionStringPtr("OldPass1!"), NewPassword: "NewPass1!"}); err == nil {
			t.Fatal("ChangePassword must fail when the unit of work fails")
		}
		env.uow.err = nil
		env.invalidator.err = errFakeNotFound
		if err := env.change.ChangePassword(ctx, account.ID, identitydto.ChangePasswordRequest{CurrentPassword: sessionStringPtr("OldPass1!"), NewPassword: "NewPass1!"}); err == nil {
			t.Fatal("ChangePassword must fail when auth-state invalidation fails")
		}
	})
}

func TestGuardianAndChildErrorPaths(t *testing.T) {
	ctx := context.Background()

	t.Run("guardian accept transaction and audit", func(t *testing.T) {
		env := newChildTestEnv(t)
		guardianA := seedChildGuardian(t, env, "a@example.com", sessionStringPtr("+84901234567"))
		guardianB := seedChildGuardian(t, env, "b@example.com", sessionStringPtr("+84907654321"))
		child, err := env.children.Create(ctx, guardianA.ID, validChildRequest())
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		invite, err := env.links.CreateInvite(ctx, guardianA.ID, child.ID)
		if err != nil {
			t.Fatalf("CreateInvite: %v", err)
		}
		env.uow.err = errFakeNotFound
		if _, err := env.links.AcceptInvite(ctx, guardianB.ID, invite.Code); err == nil {
			t.Fatal("AcceptInvite must fail when the unit of work fails")
		}
		env.uow.err = nil
		env.clock.Advance(2 * time.Minute)
		invite, err = env.links.CreateInvite(ctx, guardianA.ID, child.ID)
		if err != nil {
			t.Fatalf("second CreateInvite: %v", err)
		}
		env.audit.err = errFakeNotFound
		if _, err := env.links.AcceptInvite(ctx, guardianB.ID, invite.Code); err == nil {
			t.Fatal("AcceptInvite must fail when the audit write fails")
		}
	})

	t.Run("guardian invite errors", func(t *testing.T) {
		env := newChildTestEnv(t)
		guardian := seedChildGuardian(t, env, "g@example.com", sessionStringPtr("+84901234567"))
		child, err := env.children.Create(ctx, guardian.ID, validChildRequest())
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		env.invites.inCooldownErr = errFakeNotFound
		if _, err := env.links.CreateInvite(ctx, guardian.ID, child.ID); err == nil {
			t.Fatal("CreateInvite must fail when the cooldown store fails")
		}
		env.invites.inCooldownErr = nil
		env.invites.saveErr = errFakeNotFound
		if _, err := env.links.CreateInvite(ctx, guardian.ID, child.ID); err == nil {
			t.Fatal("CreateInvite must fail when the invite store fails")
		}
		env.invites.saveErr = nil
		env.childRepo.getByIDErr = errFakeNotFound
		if _, err := env.links.CreateInvite(ctx, guardian.ID, child.ID); err == nil {
			t.Fatal("CreateInvite must fail when the child lookup fails")
		}
	})

	t.Run("guardian accept lookup errors", func(t *testing.T) {
		env := newChildTestEnv(t)
		guardian := seedChildGuardian(t, env, "g@example.com", sessionStringPtr("+84901234567"))
		child, err := env.children.Create(ctx, guardian.ID, validChildRequest())
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		env.invites.takeErr = errFakeNotFound
		if _, err := env.links.AcceptInvite(ctx, guardian.ID, "code"); err == nil {
			t.Fatal("AcceptInvite must fail when the invite lookup fails")
		}
		env.invites.takeErr = nil
		invite, err := env.links.CreateInvite(ctx, guardian.ID, child.ID)
		if err != nil {
			t.Fatalf("CreateInvite: %v", err)
		}
		env.linkRepo.existsErr = errFakeNotFound
		if _, err := env.links.AcceptInvite(ctx, guardian.ID, invite.Code); err == nil {
			t.Fatal("AcceptInvite must fail when the link lookup fails")
		}
	})

	t.Run("guardian revoke errors", func(t *testing.T) {
		env := newChildTestEnv(t)
		guardian := seedChildGuardian(t, env, "g@example.com", sessionStringPtr("+84901234567"))
		child, err := env.children.Create(ctx, guardian.ID, validChildRequest())
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		links, err := env.linkRepo.ListActiveByChild(ctx, child.ID)
		if err != nil || len(links) == 0 {
			t.Fatalf("active links: %v %v", links, err)
		}
		actor := Actor{AccountID: guardian.ID, Roles: []roleslug.RoleSlug{roleslug.Guardian}}
		env.linkRepo.getByIDErr = errFakeNotFound
		if err := env.links.RevokeLink(ctx, actor, child.ID, links[0].ID); err == nil {
			t.Fatal("RevokeLink must fail when the link lookup fails")
		}
		env.linkRepo.getByIDErr = nil
		env.uow.err = errFakeNotFound
		if err := env.links.RevokeLink(ctx, actor, child.ID, links[0].ID); err == nil {
			t.Fatal("RevokeLink must fail when the unit of work fails")
		}
		env.uow.err = nil
		env.audit.err = errFakeNotFound
		if err := env.links.RevokeLink(ctx, actor, child.ID, links[0].ID); err == nil {
			t.Fatal("RevokeLink must fail when the audit write fails")
		}
	})

	t.Run("child transaction and repository errors", func(t *testing.T) {
		env := newChildTestEnv(t)
		guardian := seedChildGuardian(t, env, "g@example.com", sessionStringPtr("+84901234567"))
		env.uow.err = errFakeNotFound
		if _, err := env.children.Create(ctx, guardian.ID, validChildRequest()); err == nil {
			t.Fatal("Create must fail when the unit of work fails")
		}
		env.uow.err = nil
		env.audit.err = errFakeNotFound
		if _, err := env.children.Create(ctx, guardian.ID, validChildRequest()); err == nil {
			t.Fatal("Create must fail when the audit write fails")
		}
		env.audit.err = nil
		env.childRepo.createErr = errFakeNotFound
		if _, err := env.children.Create(ctx, guardian.ID, validChildRequest()); err == nil {
			t.Fatal("Create must fail when the child repository fails")
		}
		env.childRepo.createErr = nil
		env.childRepo.listErr = errFakeNotFound
		if _, err := env.children.List(ctx, guardian.ID, "", 20); err == nil {
			t.Fatal("List must fail when the child repository fails")
		}
		env.childRepo.listErr = nil
		child, err := env.children.Create(ctx, guardian.ID, validChildRequest())
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		env.childRepo.updateErr = errFakeNotFound
		if _, err := env.children.Update(ctx, guardian.ID, child.ID, identitydto.UpdateChildRequest{}); err == nil {
			t.Fatal("Update must fail when the child repository fails")
		}
		env.childRepo.updateErr = nil
		env.linkRepo.listByChildErr = errFakeNotFound
		if _, err := env.children.Get(ctx, guardian.ID, child.ID); err == nil {
			t.Fatal("Get must fail when the link list fails")
		}
	})

	t.Run("child validation", func(t *testing.T) {
		env := newChildTestEnv(t)
		guardian := seedChildGuardian(t, env, "g@example.com", sessionStringPtr("+84901234567"))
		if _, err := env.children.Create(ctx, guardian.ID, identitydto.CreateChildRequest{Nickname: "", DateOfBirth: time.Now().Add(-time.Hour), Gender: constants.GenderFemale}); err == nil {
			t.Fatal("Create must reject an empty nickname")
		}
		if _, err := env.children.Create(ctx, guardian.ID, identitydto.CreateChildRequest{Nickname: "Kid", DateOfBirth: time.Now().Add(-time.Hour), Gender: constants.Gender("INVALID")}); err == nil {
			t.Fatal("Create must reject an invalid gender")
		}
	})
}
