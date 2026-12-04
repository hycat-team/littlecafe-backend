package di

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/bootstrap"
	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
)

// newSharedConfig projects the Identity config onto the shared sections used by
// the shared infrastructure providers.
func newSharedConfig(cfg *commerceconfig.Config) *sharedconfig.Config { return &cfg.Config }

// newModuleRouters starts empty until a reviewed business contract is
// implemented. The Identity dependency graph is requested so Wire builds and
// validates it before handlers and routes exist.
func newModuleRouters(_ *IdentityDeps) []bootstrap.ModuleRouter { return nil }

// newModuleWorkers starts empty until an AsyncAPI event contract is approved.
func newModuleWorkers() []bootstrap.ModuleWorker { return nil }

// newGRPCRegistrars keeps the gRPC host healthy without publishing a fake RPC.
func newGRPCRegistrars() []bootstrap.GRPCServerRegistrar { return nil }
