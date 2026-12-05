package di

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/bootstrap"
	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	identitygrpc "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/grpc"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/router"
	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
)

// newSharedConfig projects the Identity config onto the shared sections used by
// the shared infrastructure providers.
func newSharedConfig(cfg *commerceconfig.Config) *sharedconfig.Config { return &cfg.Config }

// newModuleRouters mounts the reviewed Identity routes on the API group.
func newModuleRouters(identity *router.AuthRouter, session *router.SessionRouter, password *router.PasswordRouter, roleBranch *router.RoleBranchRouter, child *router.ChildRouter, accountInvite *router.AccountInviteRouter, adminAccount *router.AdminAccountRouter) []bootstrap.ModuleRouter {
	return []bootstrap.ModuleRouter{identity, session, password, roleBranch, child, accountInvite, adminAccount}
}

// newModuleWorkers starts empty until an AsyncAPI event contract is approved.
func newModuleWorkers() []bootstrap.ModuleWorker { return nil }

// newGRPCRegistrars publishes the Identity read contract over gRPC.
func newGRPCRegistrars(identity *identitygrpc.Server) []bootstrap.GRPCServerRegistrar {
	return []bootstrap.GRPCServerRegistrar{identity}
}
