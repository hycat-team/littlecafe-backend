package usecase

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
)

type passwordTestEnv struct {
	reset       *PasswordResetUseCase
	change      *ChangePasswordUseCase
	clock       *testClock
	accounts    *fakeAccountRepository
	sessions    *fakeRefreshSessionRepository
	resets      *fakePasswordResetStore
	otp         *fakeOTPStore
	otpGen      *fakeOTPGenerator
	outbox      *fakeOutboxRepository
	invalidator *fakeAuthStateInvalidator
	uow         *fakeUnitOfWork
}

func newPasswordTestEnv(t *testing.T, codes ...string) *passwordTestEnv {
	t.Helper()

	clock := newTestClock()
	uow := &fakeUnitOfWork{}
	policy := ports.OTPPolicy{
		Length:         6,
		TTL:            15 * time.Minute,
		ResendCooldown: time.Minute,
		MaxAttempts:    5,
	}
	env := &passwordTestEnv{
		clock:       clock,
		accounts:    newFakeAccountRepository(),
		sessions:    newFakeRefreshSessionRepository(uow),
		resets:      newFakePasswordResetStore(),
		otp:         newFakeOTPStore(clock, policy),
		otpGen:      newFakeOTPGenerator(codes...),
		outbox:      newFakeOutboxRepository(uow),
		invalidator: newFakeAuthStateInvalidator(),
		uow:         uow,
	}

	writer, err := NewPasswordWriter(PasswordWriterDeps{
		UnitOfWork:      uow,
		Accounts:        env.accounts,
		RefreshSessions: env.sessions,
		Invalidator:     env.invalidator,
		Now:             clock.Now,
	})
	if err != nil {
		t.Fatalf("NewPasswordWriter: %v", err)
	}
	reset, err := NewPasswordResetUseCase(PasswordResetUseCaseDeps{
		UnitOfWork:     uow,
		Accounts:       env.accounts,
		PasswordResets: env.resets,
		OTP:            env.otp,
		OTPGenerator:   env.otpGen,
		Passwords:      fakePasswordHasher{},
		Outbox:         env.outbox,
		Writer:         writer,
		Policy:         policy,
		ResetTokenTTL:  15 * time.Minute,
		Producer:       "commerce",
		Now:            clock.Now,
	})
	if err != nil {
		t.Fatalf("NewPasswordResetUseCase: %v", err)
	}
	change, err := NewChangePasswordUseCase(ChangePasswordUseCaseDeps{
		Accounts:  env.accounts,
		Passwords: fakePasswordHasher{},
		Writer:    writer,
	})
	if err != nil {
		t.Fatalf("NewChangePasswordUseCase: %v", err)
	}
	env.reset = reset
	env.change = change
	return env
}

func seedPasswordAccount(t *testing.T, env *passwordTestEnv, passwordHash *string) *entities.Account {
	t.Helper()

	account, err := entities.NewAccount("guardian@example.com", "Guardian One", passwordHash, nil)
	if err != nil {
		t.Fatalf("NewAccount: %v", err)
	}
	env.accounts.put(account)
	return account
}

func seedPasswordSession(t *testing.T, env *passwordTestEnv, accountID uuid.UUID, token string) *entities.RefreshSession {
	t.Helper()

	session, err := entities.NewRefreshSession(accountID, uuid.New(), token+"-digest", env.clock.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatalf("NewRefreshSession: %v", err)
	}
	if err := env.sessions.Create(context.Background(), session); err != nil {
		t.Fatalf("create session: %v", err)
	}
	return session
}

func TestForgotPasswordWritesOTPAndOutbox(t *testing.T) {
	env := newPasswordTestEnv(t, "123456")
	account := seedPasswordAccount(t, env, nil)

	if err := env.reset.ForgotPassword(context.Background(), identitydto.ForgotPasswordRequest{Email: "Guardian@Example.com"}); err != nil {
		t.Fatalf("ForgotPassword: %v", err)
	}

	code, err := env.otp.GetCode(context.Background(), ports.OTPPurposePasswordReset, account.ID)
	if err != nil {
		t.Fatalf("GetCode: %v", err)
	}
	if code != "123456" {
		t.Fatalf("otp = %q, want 123456", code)
	}
	if len(env.outbox.records) != 1 {
		t.Fatalf("outbox records = %d, want 1", len(env.outbox.records))
	}
	if env.outbox.records[0].Topic != eventTypePasswordResetOTPRequested {
		t.Fatalf("outbox topic = %q", env.outbox.records[0].Topic)
	}
	if !env.outbox.createdInTx[0] {
		t.Fatal("outbox must be written inside the unit of work")
	}

	var envelope struct {
		EventType string `json:"eventType"`
		Payload   struct {
			AccountID uuid.UUID `json:"accountId"`
			OTP       string    `json:"otp"`
			ExpiresAt time.Time `json:"expiresAt"`
		} `json:"payload"`
	}
	if err := json.Unmarshal(env.outbox.records[0].Payload, &envelope); err != nil {
		t.Fatalf("decode outbox payload: %v", err)
	}
	if envelope.EventType != eventTypePasswordResetOTPRequested || envelope.Payload.AccountID != account.ID || envelope.Payload.OTP != "123456" {
		t.Fatalf("outbox payload = %+v", envelope)
	}

	err = env.reset.ForgotPassword(context.Background(), identitydto.ForgotPasswordRequest{Email: "guardian@example.com"})
	wantStatus(t, err, http.StatusTooManyRequests)
}

func TestForgotPasswordUnknownOrDisabledIsSilent(t *testing.T) {
	env := newPasswordTestEnv(t, "123456")

	if err := env.reset.ForgotPassword(context.Background(), identitydto.ForgotPasswordRequest{Email: "missing@example.com"}); err != nil {
		t.Fatalf("unknown email must return nil: %v", err)
	}
	if len(env.outbox.records) != 0 {
		t.Fatal("unknown email must not write an outbox record")
	}

	disabled := seedPasswordAccount(t, env, nil)
	disabled.Status = constants.AccountStatusDisabled
	if err := env.reset.ForgotPassword(context.Background(), identitydto.ForgotPasswordRequest{Email: disabled.Email}); err != nil {
		t.Fatalf("disabled account must return nil: %v", err)
	}
	if len(env.outbox.records) != 0 {
		t.Fatal("disabled account must not write an outbox record")
	}
}

func TestConfirmPasswordResetOTP(t *testing.T) {
	env := newPasswordTestEnv(t)
	account := seedPasswordAccount(t, env, nil)
	if err := env.otp.Issue(context.Background(), ports.OTPPurposePasswordReset, account.ID, "123456"); err != nil {
		t.Fatalf("issue otp: %v", err)
	}

	token, err := env.reset.ConfirmOTP(context.Background(), identitydto.ConfirmForgotPasswordOTPRequest{
		Email:   account.Email,
		OTPCode: "123456",
	})
	if err != nil {
		t.Fatalf("ConfirmOTP: %v", err)
	}
	if token.ResetToken == "" || token.ExpiresInSeconds != 900 {
		t.Fatalf("reset token response = %+v", token)
	}
	if env.resets.tokens[token.ResetToken] != account.ID {
		t.Fatalf("reset token was not saved for the account")
	}
	if _, err := env.otp.GetCode(context.Background(), ports.OTPPurposePasswordReset, account.ID); err == nil {
		t.Fatal("the OTP must be cleared after confirmation")
	}
}

func TestConfirmPasswordResetOTPRejectsWrongOrUnknown(t *testing.T) {
	env := newPasswordTestEnv(t)
	account := seedPasswordAccount(t, env, nil)
	if err := env.otp.Issue(context.Background(), ports.OTPPurposePasswordReset, account.ID, "123456"); err != nil {
		t.Fatalf("issue otp: %v", err)
	}

	_, err := env.reset.ConfirmOTP(context.Background(), identitydto.ConfirmForgotPasswordOTPRequest{
		Email:   account.Email,
		OTPCode: "654321",
	})
	wantStatus(t, err, http.StatusBadRequest)
	if attempts, _ := env.otp.Attempts(context.Background(), ports.OTPPurposePasswordReset, account.ID); attempts != 1 {
		t.Fatalf("attempts = %d, want 1", attempts)
	}

	_, err = env.reset.ConfirmOTP(context.Background(), identitydto.ConfirmForgotPasswordOTPRequest{
		Email:   "missing@example.com",
		OTPCode: "123456",
	})
	wantStatus(t, err, http.StatusBadRequest)
}

func TestResetPasswordConsumesTokenAndKeepsSessionsByDefault(t *testing.T) {
	env := newPasswordTestEnv(t)
	oldHash := fakePasswordPrefix + "OldPass1!"
	account := seedPasswordAccount(t, env, &oldHash)
	first := seedPasswordSession(t, env, account.ID, "refresh-a")
	second := seedPasswordSession(t, env, account.ID, "refresh-b")
	if err := env.resets.SaveToken(context.Background(), "reset-token", account.ID); err != nil {
		t.Fatalf("save reset token: %v", err)
	}

	err := env.reset.ResetPassword(context.Background(), identitydto.ResetPasswordRequest{
		ResetToken:       "reset-token",
		NewPassword:      "NewPass1!",
		LogoutAllDevices: false,
	})
	if err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	if account.PasswordHash == nil || *account.PasswordHash != fakePasswordPrefix+"NewPass1!" {
		t.Fatalf("password hash = %v", account.PasswordHash)
	}
	if account.TokenVersion != 0 {
		t.Fatalf("token version = %d, want 0 (logoutAllDevices=false must not bump)", account.TokenVersion)
	}
	if first.RevokedAt != nil || second.RevokedAt != nil {
		t.Fatal("logoutAllDevices=false must keep refresh sessions")
	}
	if len(env.invalidator.ids) != 1 || env.invalidator.ids[0] != account.ID {
		t.Fatalf("auth state deletes = %v", env.invalidator.ids)
	}

	err = env.reset.ResetPassword(context.Background(), identitydto.ResetPasswordRequest{
		ResetToken:       "reset-token",
		NewPassword:      "Another1!",
		LogoutAllDevices: false,
	})
	wantStatus(t, err, http.StatusBadRequest)
}

func TestResetPasswordLogoutAllRevokesSessions(t *testing.T) {
	env := newPasswordTestEnv(t)
	oldHash := fakePasswordPrefix + "OldPass1!"
	account := seedPasswordAccount(t, env, &oldHash)
	first := seedPasswordSession(t, env, account.ID, "refresh-a")
	second := seedPasswordSession(t, env, account.ID, "refresh-b")
	if err := env.resets.SaveToken(context.Background(), "reset-token", account.ID); err != nil {
		t.Fatalf("save reset token: %v", err)
	}

	err := env.reset.ResetPassword(context.Background(), identitydto.ResetPasswordRequest{
		ResetToken:       "reset-token",
		NewPassword:      "NewPass1!",
		LogoutAllDevices: true,
	})
	if err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	if first.RevokedAt == nil || second.RevokedAt == nil {
		t.Fatal("logoutAllDevices=true must revoke every refresh session")
	}
	if account.TokenVersion != 1 {
		t.Fatalf("token version = %d, want 1 (logoutAllDevices=true must bump)", account.TokenVersion)
	}
}

func TestChangePasswordRequiresCurrentPassword(t *testing.T) {
	env := newPasswordTestEnv(t)
	currentHash := fakePasswordPrefix + "OldPass1!"
	account := seedPasswordAccount(t, env, &currentHash)

	err := env.change.ChangePassword(context.Background(), account.ID, identitydto.ChangePasswordRequest{
		CurrentPassword: sessionStringPtr("Wrong1!"),
		NewPassword:     "NewPass1!",
	})
	wantStatus(t, err, http.StatusBadRequest)

	err = env.change.ChangePassword(context.Background(), account.ID, identitydto.ChangePasswordRequest{
		NewPassword: "NewPass1!",
	})
	wantStatus(t, err, http.StatusBadRequest)

	err = env.change.ChangePassword(context.Background(), account.ID, identitydto.ChangePasswordRequest{
		CurrentPassword: sessionStringPtr("OldPass1!"),
		NewPassword:     "NewPass1!",
	})
	if err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if account.PasswordHash == nil || *account.PasswordHash != fakePasswordPrefix+"NewPass1!" {
		t.Fatalf("password hash = %v", account.PasswordHash)
	}
}

func TestChangePasswordGoogleOnlySetsFirstPassword(t *testing.T) {
	env := newPasswordTestEnv(t)
	account := seedPasswordAccount(t, env, nil)

	err := env.change.ChangePassword(context.Background(), account.ID, identitydto.ChangePasswordRequest{
		NewPassword: "NewPass1!",
	})
	if err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if account.PasswordHash == nil || *account.PasswordHash != fakePasswordPrefix+"NewPass1!" {
		t.Fatalf("password hash = %v", account.PasswordHash)
	}
}

func TestPasswordResetErrorBranches(t *testing.T) {
	env := newPasswordTestEnv(t)
	account := seedPasswordAccount(t, env, nil)

	for _, code := range []string{"", "abc", "12345"} {
		_, err := env.reset.ConfirmOTP(context.Background(), identitydto.ConfirmForgotPasswordOTPRequest{Email: account.Email, OTPCode: code})
		wantStatus(t, err, http.StatusBadRequest)
	}
	_, err := env.reset.ConfirmOTP(context.Background(), identitydto.ConfirmForgotPasswordOTPRequest{Email: "missing@example.com", OTPCode: "123456"})
	wantStatus(t, err, http.StatusBadRequest)

	if err := env.reset.ResetPassword(context.Background(), identitydto.ResetPasswordRequest{ResetToken: "bad", NewPassword: "weak"}); statusOf(err) != http.StatusBadRequest {
		t.Fatalf("weak password error = %v", err)
	}
	if err := env.reset.ResetPassword(context.Background(), identitydto.ResetPasswordRequest{ResetToken: "bad", NewPassword: "NewPass1!"}); statusOf(err) != http.StatusBadRequest {
		t.Fatalf("bad token error = %v", err)
	}
	if err := env.resets.SaveToken(context.Background(), "disabled-token", account.ID); err != nil {
		t.Fatalf("save token: %v", err)
	}
	account.Status = constants.AccountStatusDisabled
	if err := env.reset.ResetPassword(context.Background(), identitydto.ResetPasswordRequest{ResetToken: "disabled-token", NewPassword: "NewPass1!"}); statusOf(err) != http.StatusBadRequest {
		t.Fatalf("disabled reset error = %v", err)
	}
}

func statusOf(err error) int {
	if err == nil {
		return 0
	}
	appErr := apperror.From(err)
	if appErr == nil {
		return 0
	}
	return appErr.Status
}

func TestPasswordValidation(t *testing.T) {
	cases := map[string]bool{
		"short":                  false,
		"alllowercase1!":         false,
		"ALLUPPERCASE1!":         false,
		"NoNumber!":              false,
		"NoSpecial1":             false,
		"ValidPass1!":            true,
		strings.Repeat("A", 129): false,
	}
	for password, valid := range cases {
		err := validateNewPassword(password)
		if got := err == nil; got != valid {
			t.Fatalf("password %q valid = %v, want %v (%v)", password, got, valid, err)
		}
	}
}
