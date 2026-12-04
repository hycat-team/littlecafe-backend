package di

import (
	"crypto/ecdsa"
	"time"

	"github.com/google/wire"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	identitycaching "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/caching"
	identitypersistence "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/persistence"
	identitysecurity "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

// IdentityDeps groups the Identity module's persistence, cache and token
// adapters. Use cases and handlers join this struct when they are implemented;
// for now it makes Wire construct and validate the foundational graph.
type IdentityDeps struct {
	Accounts          domainrepositories.AccountRepository
	AccountIdentities domainrepositories.AccountIdentityRepository
	AccountInvites    domainrepositories.AccountInviteRepository
	Branches          domainrepositories.BranchRepository
	ChildProfiles     domainrepositories.ChildProfileRepository
	GuardianLinks     domainrepositories.GuardianLinkRepository
	RoleGrants        domainrepositories.RoleGrantRepository
	RefreshSessions   domainrepositories.RefreshSessionRepository

	AuthState      ports.AuthStateStore
	OTP            ports.OTPStore
	Registrations  ports.RegistrationStore
	PasswordResets ports.PasswordResetStore

	Tokens ports.TokenService
}

// IdentityProviderSet supplies everything IdentityDeps needs. Cache TTLs are
// converted here so Wire never has to resolve a bare time.Duration.
var IdentityProviderSet = wire.NewSet(
	identitypersistence.NewAccountRepository,
	identitypersistence.NewAccountIdentityRepository,
	identitypersistence.NewAccountInviteRepository,
	identitypersistence.NewBranchRepository,
	identitypersistence.NewChildProfileRepository,
	identitypersistence.NewGuardianLinkRepository,
	identitypersistence.NewRoleGrantRepository,
	identitypersistence.NewRefreshSessionRepository,
	newAuthStateStore,
	newOTPStore,
	newRegistrationStore,
	newPasswordResetStore,
	newSigningPrivateKey,
	newTokenService,
	newIdentityDeps,
)

func newAuthStateStore(cache sharedcaching.ICacheService, cfg *commerceconfig.Config) ports.AuthStateStore {
	ttl := time.Duration(cfg.Identity.AuthStateCacheTTLSeconds) * time.Second
	return identitycaching.NewAuthStateRedis(cache, ttl)
}

func newOTPStore(cache sharedcaching.ICacheService, cfg *commerceconfig.Config) ports.OTPStore {
	return identitycaching.NewOTPRedisStore(cache, ports.OTPPolicy{
		Length:         cfg.Identity.OTP.Length,
		TTL:            time.Duration(cfg.Identity.OTP.TTLSeconds) * time.Second,
		ResendCooldown: time.Duration(cfg.Identity.OTP.ResendCooldownSeconds) * time.Second,
		MaxAttempts:    cfg.Identity.OTP.MaxAttempts,
	})
}

func newRegistrationStore(cache sharedcaching.ICacheService, cfg *commerceconfig.Config) ports.RegistrationStore {
	ttl := time.Duration(cfg.Identity.Registration.TTLSeconds) * time.Second
	return identitycaching.NewRegistrationRedisStore(cache, ttl)
}

func newPasswordResetStore(cache sharedcaching.ICacheService, cfg *commerceconfig.Config) ports.PasswordResetStore {
	ttl := time.Duration(cfg.Identity.PasswordReset.TokenTTLSeconds) * time.Second
	return identitycaching.NewPasswordResetRedisStore(cache, ttl)
}

// newSigningPrivateKey loads the ES256 key that only Commerce holds.
func newSigningPrivateKey(cfg *commerceconfig.Config) (*ecdsa.PrivateKey, error) {
	return identitysecurity.LoadECDSAPrivateKey(cfg.Signing.PrivateKeyFile)
}

// newTokenService builds the signer from the shared jwt section plus the
// Identity token TTLs.
func newTokenService(cfg *commerceconfig.Config, privateKey *ecdsa.PrivateKey) (ports.TokenService, error) {
	return identitysecurity.NewTokenService(identitysecurity.TokenServiceOptions{
		PrivateKey:      privateKey,
		Issuer:          cfg.Jwt.Issuer,
		Audience:        cfg.Jwt.Audience,
		AccessTokenTTL:  time.Duration(cfg.Identity.AccessTokenTTLSeconds) * time.Second,
		RefreshTokenTTL: time.Duration(cfg.Identity.RefreshTokenTTLSeconds) * time.Second,
	})
}

func newIdentityDeps(
	accounts domainrepositories.AccountRepository,
	accountIdentities domainrepositories.AccountIdentityRepository,
	accountInvites domainrepositories.AccountInviteRepository,
	branches domainrepositories.BranchRepository,
	childProfiles domainrepositories.ChildProfileRepository,
	guardianLinks domainrepositories.GuardianLinkRepository,
	roleGrants domainrepositories.RoleGrantRepository,
	refreshSessions domainrepositories.RefreshSessionRepository,
	authState ports.AuthStateStore,
	otp ports.OTPStore,
	registrations ports.RegistrationStore,
	passwordResets ports.PasswordResetStore,
	tokens ports.TokenService,
) *IdentityDeps {
	return &IdentityDeps{
		Accounts:          accounts,
		AccountIdentities: accountIdentities,
		AccountInvites:    accountInvites,
		Branches:          branches,
		ChildProfiles:     childProfiles,
		GuardianLinks:     guardianLinks,
		RoleGrants:        roleGrants,
		RefreshSessions:   refreshSessions,
		AuthState:         authState,
		OTP:               otp,
		Registrations:     registrations,
		PasswordResets:    passwordResets,
		Tokens:            tokens,
	}
}
