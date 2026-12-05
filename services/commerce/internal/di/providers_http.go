package di

import (
	"crypto/ecdsa"

	"github.com/google/wire"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security"
	identitygrpc "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/grpc"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/router"
	sharedauth "github.com/hycat-team/littlecafe-backend/shared/application/auth"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/logger"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// IdentityProviderSet supplies everything the Identity module needs. The HTTP
// layer is included so Wire validates the handler/router graph and mounts the
// US1 routes.
var IdentityProviderSet = wire.NewSet(
	identityAdapterSet,
	identityUseCaseSet,
	identityHTTPProviderSet,
)

// identityHTTPProviderSet composes the US1 use cases into handlers and the
// module router.
var identityHTTPProviderSet = wire.NewSet(
	newAuthCookieWriter,
	newIdentityHandler,
	newSigningPublicKey,
	newAuthStateChecker,
	newAuthMiddleware,
	router.NewAuthRouter,
	newSessionHandler,
	router.NewSessionRouter,
	newPasswordHandler,
	router.NewPasswordRouter,
	newRoleHandler,
	newBranchHandler,
	router.NewRoleBranchRouter,
	newChildHandler,
	router.NewChildRouter,
	newAccountInviteHandler,
	router.NewAccountInviteRouter,
	newAdminAccountHandler,
	router.NewAdminAccountRouter,
	newAuthStateProvider,
	newInternalAuthStateHandler,
	router.NewInternalRouter,
	newIdentityGRPCServer,
)

func newAuthCookieWriter(cfg *commerceconfig.Config) *handler.AuthCookieWriter {
	return handler.NewAuthCookieWriter(cfg.Identity.Cookie)
}

// newIdentityHandler registers the Identity locale bundle once at boot and
// builds the US1 handler.
func newIdentityHandler(
	register *usecase.RegisterUseCase,
	login *usecase.LoginUseCase,
	google *usecase.GoogleUseCase,
	me *usecase.MeUseCase,
	cookies *handler.AuthCookieWriter,
) *handler.Handler {
	locales.MustRegisterDefault()
	return handler.NewHandler(register, login, google, me, cookies)
}

func newSessionHandler(sessions *usecase.SessionUseCase, cookies *handler.AuthCookieWriter) *handler.SessionHandler {
	return handler.NewSessionHandler(sessions, cookies)
}

func newPasswordHandler(reset *usecase.PasswordResetUseCase, change *usecase.ChangePasswordUseCase) *handler.PasswordHandler {
	return handler.NewPasswordHandler(reset, change)
}

func newRoleHandler(roles *usecase.RoleGrantUseCase) *handler.RoleHandler {
	return handler.NewRoleHandler(roles)
}

func newBranchHandler(branches *usecase.BranchUseCase) *handler.BranchHandler {
	return handler.NewBranchHandler(branches)
}

func newChildHandler(children *usecase.ChildUseCase, links *usecase.GuardianLinkUseCase) *handler.ChildHandler {
	return handler.NewChildHandler(children, links)
}

func newAccountInviteHandler(invites *usecase.AccountInviteUseCase) *handler.AccountInviteHandler {
	return handler.NewAccountInviteHandler(invites)
}

func newAdminAccountHandler(accounts *usecase.AdminAccountUseCase) *handler.AdminAccountHandler {
	return handler.NewAdminAccountHandler(accounts)
}

func newIdentityGRPCServer(cfg *commerceconfig.Config, deps *IdentityDeps, publicKey *ecdsa.PublicKey) (*identitygrpc.Server, error) {
	return identitygrpc.NewServer(identitygrpc.ServerDeps{
		Accounts:      deps.Accounts,
		Branches:      deps.Branches,
		Links:         deps.GuardianLinks,
		Children:      deps.ChildProfiles,
		Invites:       deps.AccountInvites,
		Registrations: deps.Registrations,
		PublicKey:     publicKey,
		Issuer:        cfg.Jwt.Issuer,
		Audience:      cfg.Jwt.Audience,
	})
}

func newSigningPublicKey(cfg *commerceconfig.Config) (*ecdsa.PublicKey, error) {
	return jwtutils.LoadECDSAPublicKey(cfg.Jwt.PublicKeyFile)
}

func newAuthStateChecker(deps *IdentityDeps) sharedauth.StateChecker {
	return security.NewAuthStateChecker(deps.AuthState, deps.Accounts)
}

func newAuthMiddleware(cfg *commerceconfig.Config, publicKey *ecdsa.PublicKey, checker sharedauth.StateChecker) *middleware.AuthMiddleware {
	return middleware.NewAuthMiddlewareWithStateChecker(publicKey, cfg.Jwt.Issuer, cfg.Jwt.Audience, checker)
}

func newAuthStateProvider(deps *IdentityDeps, log logger.Interface) *security.AuthStateProvider {
	return security.NewAuthStateProvider(deps.AuthState, deps.Accounts, log)
}

func newInternalAuthStateHandler(provider *security.AuthStateProvider) *handler.InternalAuthStateHandler {
	return handler.NewInternalAuthStateHandler(provider)
}
