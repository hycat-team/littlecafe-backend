package di

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/bootstrap"
	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/router"
	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
)

// newSharedConfig projects the Identity config onto the shared sections used by
// the shared infrastructure providers.
func newSharedConfig(cfg *commerceconfig.Config) *sharedconfig.Config { return &cfg.Config }

// newModuleRouters mounts the reviewed Identity routes on the API group.
func newModuleRouters(identity *router.AuthRouter, session *router.SessionRouter, password *router.PasswordRouter, roleBranch *router.RoleBranchRouter, child *router.ChildRouter, accountInvite *router.AccountInviteRouter) []bootstrap.ModuleRouter {
	return []bootstrap.ModuleRouter{identity, session, password, roleBranch, child, accountInvite}
}

// newModuleWorkers starts empty until an AsyncAPI event contract is approved.
func newModuleWorkers() []bootstrap.ModuleWorker { return nil }

// newGRPCRegistrars keeps the gRPC host healthy without publishing a fake RPC.
func newGRPCRegistrars() []bootstrap.GRPCServerRegistrar { return nil }
