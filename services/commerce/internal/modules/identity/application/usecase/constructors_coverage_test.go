package usecase

import (
	"testing"
	"time"
)

func TestUseCaseConstructorsValidateEveryDependency(t *testing.T) {
	t.Run("account invite", func(t *testing.T) {
		env := newAccountInviteTestEnv(t)
		base := AccountInviteUseCaseDeps{
			UnitOfWork:     env.uow,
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
			InviteTTL:      time.Hour,
			ResendCooldown: time.Minute,
			Producer:       "test",
			Now:            env.clock.Now,
		}
		cases := map[string]func(*AccountInviteUseCaseDeps){
			"unit of work":  func(d *AccountInviteUseCaseDeps) { d.UnitOfWork = nil },
			"accounts":      func(d *AccountInviteUseCaseDeps) { d.Accounts = nil },
			"role grants":   func(d *AccountInviteUseCaseDeps) { d.RoleGrants = nil },
			"branches":      func(d *AccountInviteUseCaseDeps) { d.Branches = nil },
			"invites":       func(d *AccountInviteUseCaseDeps) { d.Invites = nil },
			"invite tokens": func(d *AccountInviteUseCaseDeps) { d.InviteTokens = nil },
			"cooldowns":     func(d *AccountInviteUseCaseDeps) { d.Cooldowns = nil },
			"passwords":     func(d *AccountInviteUseCaseDeps) { d.Passwords = nil },
			"outbox":        func(d *AccountInviteUseCaseDeps) { d.Outbox = nil },
			"audit":         func(d *AccountInviteUseCaseDeps) { d.Audit = nil },
			"invite ttl":    func(d *AccountInviteUseCaseDeps) { d.InviteTTL = 0 },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewAccountInviteUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("admin account", func(t *testing.T) {
		env := newAdminAccountTestEnv(t)
		base := AdminAccountUseCaseDeps{
			UnitOfWork:      env.uow,
			Accounts:        env.accounts,
			RoleGrants:      env.grants,
			Identities:      env.identities,
			RefreshSessions: env.sessions,
			Branches:        env.branches,
			Invalidator:     env.invalidator,
			Audit:           env.audit,
		}
		cases := map[string]func(*AdminAccountUseCaseDeps){
			"unit of work":     func(d *AdminAccountUseCaseDeps) { d.UnitOfWork = nil },
			"accounts":         func(d *AdminAccountUseCaseDeps) { d.Accounts = nil },
			"role grants":      func(d *AdminAccountUseCaseDeps) { d.RoleGrants = nil },
			"identities":       func(d *AdminAccountUseCaseDeps) { d.Identities = nil },
			"refresh sessions": func(d *AdminAccountUseCaseDeps) { d.RefreshSessions = nil },
			"branches":         func(d *AdminAccountUseCaseDeps) { d.Branches = nil },
			"audit":            func(d *AdminAccountUseCaseDeps) { d.Audit = nil },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewAdminAccountUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("branch", func(t *testing.T) {
		env := newRoleBranchTestEnv(t)
		base := BranchUseCaseDeps{
			UnitOfWork:  env.uow,
			Branches:    env.branchRepo,
			RoleGrants:  env.grants,
			Accounts:    env.accounts,
			Invalidator: env.invalidator,
			Audit:       env.audit,
		}
		cases := map[string]func(*BranchUseCaseDeps){
			"unit of work": func(d *BranchUseCaseDeps) { d.UnitOfWork = nil },
			"branches":     func(d *BranchUseCaseDeps) { d.Branches = nil },
			"role grants":  func(d *BranchUseCaseDeps) { d.RoleGrants = nil },
			"accounts":     func(d *BranchUseCaseDeps) { d.Accounts = nil },
			"audit":        func(d *BranchUseCaseDeps) { d.Audit = nil },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewBranchUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("child", func(t *testing.T) {
		env := newChildTestEnv(t)
		base := ChildUseCaseDeps{
			UnitOfWork: env.uow,
			Accounts:   env.accounts,
			Children:   env.childRepo,
			Links:      env.linkRepo,
			Audit:      env.audit,
			Now:        env.clock.Now,
		}
		cases := map[string]func(*ChildUseCaseDeps){
			"unit of work": func(d *ChildUseCaseDeps) { d.UnitOfWork = nil },
			"accounts":     func(d *ChildUseCaseDeps) { d.Accounts = nil },
			"children":     func(d *ChildUseCaseDeps) { d.Children = nil },
			"links":        func(d *ChildUseCaseDeps) { d.Links = nil },
			"audit":        func(d *ChildUseCaseDeps) { d.Audit = nil },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewChildUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("guardian link", func(t *testing.T) {
		env := newChildTestEnv(t)
		base := GuardianLinkUseCaseDeps{
			UnitOfWork: env.uow,
			Children:   env.childRepo,
			Links:      env.linkRepo,
			Invites:    env.invites,
			Audit:      env.audit,
			InviteTTL:  time.Hour,
			Now:        env.clock.Now,
		}
		cases := map[string]func(*GuardianLinkUseCaseDeps){
			"unit of work": func(d *GuardianLinkUseCaseDeps) { d.UnitOfWork = nil },
			"children":     func(d *GuardianLinkUseCaseDeps) { d.Children = nil },
			"links":        func(d *GuardianLinkUseCaseDeps) { d.Links = nil },
			"invites":      func(d *GuardianLinkUseCaseDeps) { d.Invites = nil },
			"audit":        func(d *GuardianLinkUseCaseDeps) { d.Audit = nil },
			"invite ttl":   func(d *GuardianLinkUseCaseDeps) { d.InviteTTL = 0 },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewGuardianLinkUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("role grant", func(t *testing.T) {
		env := newRoleBranchTestEnv(t)
		base := RoleGrantUseCaseDeps{
			UnitOfWork:  env.uow,
			Accounts:    env.accounts,
			RoleGrants:  env.grants,
			Branches:    env.branchRepo,
			Invalidator: env.invalidator,
			Audit:       env.audit,
		}
		cases := map[string]func(*RoleGrantUseCaseDeps){
			"unit of work": func(d *RoleGrantUseCaseDeps) { d.UnitOfWork = nil },
			"accounts":     func(d *RoleGrantUseCaseDeps) { d.Accounts = nil },
			"role grants":  func(d *RoleGrantUseCaseDeps) { d.RoleGrants = nil },
			"branches":     func(d *RoleGrantUseCaseDeps) { d.Branches = nil },
			"audit":        func(d *RoleGrantUseCaseDeps) { d.Audit = nil },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewRoleGrantUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("session", func(t *testing.T) {
		env := newSessionTestEnv(t)
		base := SessionUseCaseDeps{
			UnitOfWork:      env.uow,
			Accounts:        env.accounts,
			RoleGrants:      env.grants,
			RefreshSessions: env.sessions,
			Invalidator:     env.invalidator,
			Tokens:          env.tokens,
			Audit:           env.audit,
			Now:             env.clock.Now,
		}
		cases := map[string]func(*SessionUseCaseDeps){
			"unit of work":     func(d *SessionUseCaseDeps) { d.UnitOfWork = nil },
			"accounts":         func(d *SessionUseCaseDeps) { d.Accounts = nil },
			"role grants":      func(d *SessionUseCaseDeps) { d.RoleGrants = nil },
			"refresh sessions": func(d *SessionUseCaseDeps) { d.RefreshSessions = nil },
			"tokens":           func(d *SessionUseCaseDeps) { d.Tokens = nil },
			"audit":            func(d *SessionUseCaseDeps) { d.Audit = nil },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewSessionUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("password reset", func(t *testing.T) {
		env := newPasswordTestEnv(t)
		writer, err := NewPasswordWriter(PasswordWriterDeps{
			UnitOfWork:      env.uow,
			Accounts:        env.accounts,
			RefreshSessions: env.sessions,
			Invalidator:     env.invalidator,
			Now:             env.clock.Now,
		})
		if err != nil {
			t.Fatalf("NewPasswordWriter: %v", err)
		}
		base := PasswordResetUseCaseDeps{
			UnitOfWork:     env.uow,
			Accounts:       env.accounts,
			PasswordResets: env.resets,
			OTP:            env.otp,
			OTPGenerator:   env.otpGen,
			Passwords:      fakePasswordHasher{},
			Outbox:         env.outbox,
			Writer:         writer,
			ResetTokenTTL:  time.Hour,
			Producer:       "test",
			Now:            env.clock.Now,
		}
		cases := map[string]func(*PasswordResetUseCaseDeps){
			"unit of work":    func(d *PasswordResetUseCaseDeps) { d.UnitOfWork = nil },
			"accounts":        func(d *PasswordResetUseCaseDeps) { d.Accounts = nil },
			"password resets": func(d *PasswordResetUseCaseDeps) { d.PasswordResets = nil },
			"otp store":       func(d *PasswordResetUseCaseDeps) { d.OTP = nil },
			"otp generator":   func(d *PasswordResetUseCaseDeps) { d.OTPGenerator = nil },
			"passwords":       func(d *PasswordResetUseCaseDeps) { d.Passwords = nil },
			"outbox":          func(d *PasswordResetUseCaseDeps) { d.Outbox = nil },
			"writer":          func(d *PasswordResetUseCaseDeps) { d.Writer = nil },
			"reset token ttl": func(d *PasswordResetUseCaseDeps) { d.ResetTokenTTL = 0 },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewPasswordResetUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("password writer", func(t *testing.T) {
		env := newPasswordTestEnv(t)
		base := PasswordWriterDeps{
			UnitOfWork:      env.uow,
			Accounts:        env.accounts,
			RefreshSessions: env.sessions,
			Invalidator:     env.invalidator,
		}
		cases := map[string]func(*PasswordWriterDeps){
			"unit of work":     func(d *PasswordWriterDeps) { d.UnitOfWork = nil },
			"accounts":         func(d *PasswordWriterDeps) { d.Accounts = nil },
			"refresh sessions": func(d *PasswordWriterDeps) { d.RefreshSessions = nil },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewPasswordWriter(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})

	t.Run("change password", func(t *testing.T) {
		env := newPasswordTestEnv(t)
		writer, err := NewPasswordWriter(PasswordWriterDeps{
			UnitOfWork:      env.uow,
			Accounts:        env.accounts,
			RefreshSessions: env.sessions,
			Invalidator:     env.invalidator,
		})
		if err != nil {
			t.Fatalf("NewPasswordWriter: %v", err)
		}
		base := ChangePasswordUseCaseDeps{
			Accounts:  env.accounts,
			Passwords: fakePasswordHasher{},
			Writer:    writer,
		}
		cases := map[string]func(*ChangePasswordUseCaseDeps){
			"accounts":  func(d *ChangePasswordUseCaseDeps) { d.Accounts = nil },
			"passwords": func(d *ChangePasswordUseCaseDeps) { d.Passwords = nil },
			"writer":    func(d *ChangePasswordUseCaseDeps) { d.Writer = nil },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				deps := base
				mutate(&deps)
				if _, err := NewChangePasswordUseCase(deps); err == nil {
					t.Fatal("constructor accepted missing dependency")
				}
			})
		}
	})
}
