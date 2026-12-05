package di

import (
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/bootstrap"
	platformconfig "github.com/hycat-team/littlecafe-backend/services/platform/internal/config"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/presentation/worker"
	sharedusecase "github.com/hycat-team/littlecafe-backend/shared/application/usecase"
	sharedconfig "github.com/hycat-team/littlecafe-backend/shared/config"
)

// newSharedConfig projects the Notification config onto the shared sections
// used by the shared infrastructure providers.
func newSharedConfig(cfg *platformconfig.Config) *sharedconfig.Config { return &cfg.Config }

// newOutboxHandlerRegistry has no local outbox handlers in this service.
func newOutboxHandlerRegistry() *sharedusecase.OutboxHandlerRegistry {
	return sharedusecase.NewOutboxHandlerRegistry()
}

// newModuleRouters starts empty until a reviewed business contract is implemented.
func newModuleRouters() []bootstrap.ModuleRouter { return nil }

// newModuleWorkers builds the module workers. The Notification consumer is
// registered in a later phase; taking its dependencies now keeps the Wire graph
// complete and ready for that registration.
func newModuleWorkers(identity *worker.IdentityNotificationWorker) []bootstrap.ModuleWorker {
	return []bootstrap.ModuleWorker{identity}
}

// newGRPCRegistrars keeps the gRPC host healthy without publishing a fake RPC.
func newGRPCRegistrars() []bootstrap.GRPCServerRegistrar { return nil }
