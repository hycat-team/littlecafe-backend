package di

import (
	"time"

	"github.com/google/wire"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
)

// identityUseCaseSet constructs the US1 use cases from the adapter bundle.
var identityUseCaseSet = wire.NewSet(
	newRegisterUseCase,
	newLoginUseCase,
	newGoogleUseCase,
	newMeUseCase,
	newSessionUseCase,
	newPasswordWriter,
	newPasswordResetUseCase,
	newChangePasswordUseCase,
	newRoleGrantUseCase,
	newBranchUseCase,
	newChildUseCase,
	newGuardianLinkUseCase,
	newAccountInviteUseCase,
	newAdminAccountUseCase,
)

const identityEventProducer = "commerce"

func newRegisterUseCase(cfg *commerceconfig.Config, deps *IdentityDeps) (*usecase.RegisterUseCase, error) {
	return usecase.NewRegisterUseCase(usecase.RegisterUseCaseDeps{
		UnitOfWork:      deps.UnitOfWork,
		Accounts:        deps.Accounts,
		RoleGrants:      deps.RoleGrants,
		RefreshSessions: deps.RefreshSessions,
		Registrations:   deps.Registrations,
		OTP:             deps.OTP,
		Outbox:          deps.Outbox,
		Passwords:       deps.Hasher,
		OTPGenerator:    deps.OTPGenerator,
		Tokens:          deps.Tokens,
		Audit:           deps.Audit,
		Policy:          identityOTPPolicy(cfg),
		Producer:        identityEventProducer,
	})
}

func newLoginUseCase(deps *IdentityDeps) (*usecase.LoginUseCase, error) {
	return usecase.NewLoginUseCase(usecase.LoginUseCaseDeps{
		UnitOfWork:      deps.UnitOfWork,
		Accounts:        deps.Accounts,
		RoleGrants:      deps.RoleGrants,
		RefreshSessions: deps.RefreshSessions,
		Passwords:       deps.Hasher,
		Tokens:          deps.Tokens,
		Audit:           deps.Audit,
	})
}

func newGoogleUseCase(cfg *commerceconfig.Config, deps *IdentityDeps) (*usecase.GoogleUseCase, error) {
	return usecase.NewGoogleUseCase(usecase.GoogleUseCaseDeps{
		UnitOfWork:      deps.UnitOfWork,
		Accounts:        deps.Accounts,
		Identities:      deps.AccountIdentities,
		RoleGrants:      deps.RoleGrants,
		RefreshSessions: deps.RefreshSessions,
		Registrations:   deps.Registrations,
		OTP:             deps.OTP,
		OTPGenerator:    deps.OTPGenerator,
		Tokens:          deps.Tokens,
		OAuth:           deps.OAuth,
		Outbox:          deps.Outbox,
		Audit:           deps.Audit,
		RedirectURIs:    cfg.Google.RedirectURIAllowlist,
		OTPPolicy:       identityOTPPolicy(cfg),
		Producer:        identityEventProducer,
	})
}

func newSessionUseCase(cfg *commerceconfig.Config, deps *IdentityDeps) (*usecase.SessionUseCase, error) {
	return usecase.NewSessionUseCase(usecase.SessionUseCaseDeps{
		UnitOfWork:      deps.UnitOfWork,
		Accounts:        deps.Accounts,
		RoleGrants:      deps.RoleGrants,
		RefreshSessions: deps.RefreshSessions,
		AuthState:       deps.AuthState,
		Tokens:          deps.Tokens,
		Blacklist:       deps.Blacklist,
		Audit:           deps.Audit,
		AccessTokenTTL:  time.Duration(cfg.Identity.AccessTokenTTLSeconds) * time.Second,
	})
}

func newPasswordWriter(deps *IdentityDeps) (*usecase.PasswordWriter, error) {
	return usecase.NewPasswordWriter(usecase.PasswordWriterDeps{
		UnitOfWork:      deps.UnitOfWork,
		Accounts:        deps.Accounts,
		RefreshSessions: deps.RefreshSessions,
		AuthState:       deps.AuthState,
	})
}

func newPasswordResetUseCase(cfg *commerceconfig.Config, deps *IdentityDeps, writer *usecase.PasswordWriter) (*usecase.PasswordResetUseCase, error) {
	return usecase.NewPasswordResetUseCase(usecase.PasswordResetUseCaseDeps{
		UnitOfWork:     deps.UnitOfWork,
		Accounts:       deps.Accounts,
		PasswordResets: deps.PasswordResets,
		OTP:            deps.OTP,
		OTPGenerator:   deps.OTPGenerator,
		Passwords:      deps.Hasher,
		Outbox:         deps.Outbox,
		Writer:         writer,
		Policy:         identityOTPPolicy(cfg),
		ResetTokenTTL:  time.Duration(cfg.Identity.PasswordReset.TokenTTLSeconds) * time.Second,
		Producer:       identityEventProducer,
	})
}

func newChangePasswordUseCase(deps *IdentityDeps, writer *usecase.PasswordWriter) (*usecase.ChangePasswordUseCase, error) {
	return usecase.NewChangePasswordUseCase(usecase.ChangePasswordUseCaseDeps{
		Accounts:  deps.Accounts,
		Passwords: deps.Hasher,
		Writer:    writer,
	})
}

func newRoleGrantUseCase(deps *IdentityDeps) (*usecase.RoleGrantUseCase, error) {
	return usecase.NewRoleGrantUseCase(usecase.RoleGrantUseCaseDeps{
		UnitOfWork: deps.UnitOfWork,
		Accounts:   deps.Accounts,
		RoleGrants: deps.RoleGrants,
		Branches:   deps.Branches,
		AuthState:  deps.AuthState,
		Audit:      deps.Audit,
	})
}

func newBranchUseCase(deps *IdentityDeps) (*usecase.BranchUseCase, error) {
	return usecase.NewBranchUseCase(usecase.BranchUseCaseDeps{
		UnitOfWork: deps.UnitOfWork,
		Branches:   deps.Branches,
		RoleGrants: deps.RoleGrants,
		Accounts:   deps.Accounts,
		AuthState:  deps.AuthState,
		Audit:      deps.Audit,
	})
}

func newChildUseCase(deps *IdentityDeps) (*usecase.ChildUseCase, error) {
	return usecase.NewChildUseCase(usecase.ChildUseCaseDeps{
		UnitOfWork: deps.UnitOfWork,
		Accounts:   deps.Accounts,
		Children:   deps.ChildProfiles,
		Links:      deps.GuardianLinks,
		Audit:      deps.Audit,
	})
}

func newGuardianLinkUseCase(cfg *commerceconfig.Config, deps *IdentityDeps) (*usecase.GuardianLinkUseCase, error) {
	return usecase.NewGuardianLinkUseCase(usecase.GuardianLinkUseCaseDeps{
		UnitOfWork: deps.UnitOfWork,
		Children:   deps.ChildProfiles,
		Links:      deps.GuardianLinks,
		Invites:    deps.GuardianInvites,
		Audit:      deps.Audit,
		InviteTTL:  time.Duration(cfg.Identity.Invite.GuardianTTLHours) * time.Hour,
	})
}

func newAccountInviteUseCase(cfg *commerceconfig.Config, deps *IdentityDeps) (*usecase.AccountInviteUseCase, error) {
	return usecase.NewAccountInviteUseCase(usecase.AccountInviteUseCaseDeps{
		UnitOfWork:     deps.UnitOfWork,
		Accounts:       deps.Accounts,
		RoleGrants:     deps.RoleGrants,
		Branches:       deps.Branches,
		Invites:        deps.AccountInvites,
		InviteTokens:   deps.InviteTokens,
		Cooldowns:      deps.Cooldowns,
		AuthState:      deps.AuthState,
		Passwords:      deps.Hasher,
		Outbox:         deps.Outbox,
		Audit:          deps.Audit,
		InviteTTL:      time.Duration(cfg.Identity.Invite.AccountTTLHours) * time.Hour,
		ResendCooldown: time.Duration(cfg.Identity.Invite.AccountResendCooldownSeconds) * time.Second,
		Producer:       identityEventProducer,
	})
}

func newAdminAccountUseCase(deps *IdentityDeps) (*usecase.AdminAccountUseCase, error) {
	return usecase.NewAdminAccountUseCase(usecase.AdminAccountUseCaseDeps{
		UnitOfWork:      deps.UnitOfWork,
		Accounts:        deps.Accounts,
		RoleGrants:      deps.RoleGrants,
		Identities:      deps.AccountIdentities,
		RefreshSessions: deps.RefreshSessions,
		Branches:        deps.Branches,
		AuthState:       deps.AuthState,
		Audit:           deps.Audit,
	})
}

func newMeUseCase(deps *IdentityDeps) (*usecase.MeUseCase, error) {
	return usecase.NewMeUseCase(usecase.MeUseCaseDeps{
		Accounts:   deps.Accounts,
		RoleGrants: deps.RoleGrants,
		Branches:   deps.Branches,
	})
}

func identityOTPPolicy(cfg *commerceconfig.Config) ports.OTPPolicy {
	return ports.OTPPolicy{
		Length:         cfg.Identity.OTP.Length,
		TTL:            time.Duration(cfg.Identity.OTP.TTLSeconds) * time.Second,
		ResendCooldown: time.Duration(cfg.Identity.OTP.ResendCooldownSeconds) * time.Second,
		MaxAttempts:    cfg.Identity.OTP.MaxAttempts,
	}
}
