package di

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/bootstrap"
	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	identitygrpc "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/grpc"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/router"
	sharedusecase "github.com/hycat-team/littlecafe-backend/shared/application/usecase"
	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
	sharedworker "github.com/hycat-team/littlecafe-backend/shared/presentation/worker"
)

// newSharedConfig projects the Identity config onto the shared sections used by
// the shared infrastructure providers.
func newSharedConfig(cfg *commerceconfig.Config) *sharedconfig.Config { return &cfg.Config }

// newOutboxHandlerRegistry registers local outbox commands. Identity uses it
// to DEL the auth-state cache after a token-version/status mutation.
func newOutboxHandlerRegistry(handler sharedusecase.OutboxHandler) *sharedusecase.OutboxHandlerRegistry {
	return sharedusecase.NewOutboxHandlerRegistry(handler)
}

// newModuleRouters mounts the reviewed Identity routes on the API group.
func newModuleRouters(identity *router.AuthRouter, session *router.SessionRouter, password *router.PasswordRouter, roleBranch *router.RoleBranchRouter, child *router.ChildRouter, accountInvite *router.AccountInviteRouter, adminAccount *router.AdminAccountRouter, internal *router.InternalRouter) []bootstrap.ModuleRouter {
	return []bootstrap.ModuleRouter{identity, session, password, roleBranch, child, accountInvite, adminAccount, internal}
}

// newModuleWorkers starts the shared audit retention worker.
func newModuleWorkers(retention *sharedworker.AuditRetentionWorker) []bootstrap.ModuleWorker {
	return []bootstrap.ModuleWorker{retention}
}

// newGRPCRegistrars publishes the Identity read contract over gRPC.
func newGRPCRegistrars(identity *identitygrpc.Server) []bootstrap.GRPCServerRegistrar {
	return []bootstrap.GRPCServerRegistrar{identity}
}
