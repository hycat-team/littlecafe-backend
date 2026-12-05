package di

import (
	"crypto/ecdsa"
	"time"

	"github.com/google/wire"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	identitycaching "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/caching"
	identitymessaging "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/messaging"
	identityoauth "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/oauth"
	identitypersistence "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/persistence"
	identitysecurity "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security"
	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	sharedusecase "github.com/hycat-team/littlecafe-backend/shared/application/usecase"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

// IdentityDeps groups the Identity module's persistence, cache, security and
// audit adapters consumed by the US1 use cases.
type IdentityDeps struct {
	Accounts          domainrepositories.AccountRepository
	AccountIdentities domainrepositories.AccountIdentityRepository
	AccountInvites    domainrepositories.AccountInviteRepository
	Branches          domainrepositories.BranchRepository
	ChildProfiles     domainrepositories.ChildProfileRepository
	GuardianLinks     domainrepositories.GuardianLinkRepository
	RoleGrants        domainrepositories.RoleGrantRepository
	RefreshSessions   domainrepositories.RefreshSessionRepository

	AuthState       ports.AuthStateStore
	OTP             ports.OTPStore
	Registrations   ports.RegistrationStore
	PasswordResets  ports.PasswordResetStore
	GuardianInvites ports.GuardianInviteStore
	InviteTokens    ports.AccountInviteTokenStore
	Cooldowns       ports.CooldownStore

	Tokens       ports.TokenService
	Hasher       ports.PasswordHasher
	OTPGenerator ports.OTPGenerator
	OAuth        ports.OAuthProvider
	Invalidator  ports.AuthStateInvalidator

	UnitOfWork sharedrepos.IUnitOfWork
	Outbox     sharedrepos.OutboxRepository
	Audit      appaudit.Recorder
}

// identityAdapterSet supplies the persistence, cache, security and audit
// adapters. Cache TTLs are converted here so Wire never resolves a bare
// time.Duration.
var identityAdapterSet = wire.NewSet(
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
	newGuardianInviteStore,
	newInviteTokenStore,
	newCooldownStore,
	identitysecurity.NewPasswordHasher,
	identitysecurity.NewOTPGenerator,
	newGoogleOAuthProvider,
	newSigningPrivateKey,
	newTokenService,
	newAuthStateInvalidator,
	newAuthStateInvalidationHandler,
	wire.Struct(new(IdentityDeps), "*"),
)

func newAuthStateInvalidator(outbox sharedrepos.OutboxRepository) ports.AuthStateInvalidator {
	return identitymessaging.NewAuthStateInvalidator(outbox)
}

func newAuthStateInvalidationHandler(authState ports.AuthStateStore) sharedusecase.OutboxHandler {
	return identitymessaging.NewAuthStateInvalidationHandler(authState)
}

func newAuthStateStore(cache sharedcaching.ICacheService, cfg *commerceconfig.Config) ports.AuthStateStore {
	ttl := time.Duration(cfg.Identity.RefreshTokenTTLSeconds) * time.Second
	return identitycaching.NewAuthStateRedis(cache, ttl)
}

func newOTPStore(cache sharedcaching.ICacheService, cfg *commerceconfig.Config) ports.OTPStore {
	return identitycaching.NewOTPRedisStore(cache, identityOTPPolicy(cfg))
}

func newRegistrationStore(cache sharedcaching.ICacheService, cfg *commerceconfig.Config) ports.RegistrationStore {
	ttl := time.Duration(cfg.Identity.Registration.TTLSeconds) * time.Second
	return identitycaching.NewRegistrationRedisStore(cache, ttl)
}

func newPasswordResetStore(cache sharedcaching.ICacheService, cfg *commerceconfig.Config) ports.PasswordResetStore {
	ttl := time.Duration(cfg.Identity.PasswordReset.TokenTTLSeconds) * time.Second
	return identitycaching.NewPasswordResetRedisStore(cache, ttl)
}

func newGuardianInviteStore(cache sharedcaching.ICacheService) ports.GuardianInviteStore {
	return identitycaching.NewGuardianInviteRedisStore(cache)
}

func newInviteTokenStore(cache sharedcaching.ICacheService) ports.AccountInviteTokenStore {
	return identitycaching.NewInviteTokenRedisStore(cache)
}

func newCooldownStore(cache sharedcaching.ICacheService) ports.CooldownStore {
	return identitycaching.NewCooldownRedisStore(cache)
}

func newGoogleOAuthProvider(cfg *commerceconfig.Config) ports.OAuthProvider {
	return identityoauth.NewGoogleProvider(cfg)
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
