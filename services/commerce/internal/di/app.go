package di

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/bootstrap"
	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	identitygrpc "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/grpc"
	identityrouter "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/router"
	orderrouter "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/router"
	orderworker "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/worker"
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

// newModuleRouters mounts the reviewed Identity and Menu routes on the API
// group.
func newModuleRouters(identity *identityrouter.AuthRouter, session *identityrouter.SessionRouter, password *identityrouter.PasswordRouter, roleBranch *identityrouter.RoleBranchRouter, child *identityrouter.ChildRouter, accountInvite *identityrouter.AccountInviteRouter, adminAccount *identityrouter.AdminAccountRouter, internal *identityrouter.InternalRouter, menu *orderrouter.MenuRouter) []bootstrap.ModuleRouter {
	return []bootstrap.ModuleRouter{identity, session, password, roleBranch, child, accountInvite, adminAccount, internal, menu}
}

// newModuleWorkers starts the shared audit retention worker and the menu
// pickup-slot expiry worker.
func newModuleWorkers(retention *sharedworker.AuditRetentionWorker, pickupExpiry *orderworker.PickupSlotExpiryWorker) []bootstrap.ModuleWorker {
	return []bootstrap.ModuleWorker{retention, pickupExpiry}
}

// newGRPCRegistrars publishes the Identity read contract over gRPC.
func newGRPCRegistrars(identity *identitygrpc.Server) []bootstrap.GRPCServerRegistrar {
	return []bootstrap.GRPCServerRegistrar{identity}
}
