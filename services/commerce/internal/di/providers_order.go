package di

import (
	"time"

	"github.com/google/wire"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	orderports "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderusecase "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/usecase"
	orderrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	orderadapters "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/infrastructure/adapters"
	orderpersistence "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/infrastructure/persistence"
	orderhandler "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/handler"
	orderrouter "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/router"
	sharedidempotency "github.com/hycat-team/littlecafe-backend/shared/application/interface/idempotency"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// OrderProviderSet supplies the order module's persistence, ports, use cases,
// handler and HTTP router.
var OrderProviderSet = wire.NewSet(
	orderpersistence.NewOrderRepository,
	wire.Bind(new(orderrepositories.OrderRepository), new(*orderpersistence.OrderRepositoryImpl)),
	orderadapters.NewUnavailablePorts,
	wire.Bind(new(orderports.MenuReader), new(*orderadapters.UnavailablePorts)),
	wire.Bind(new(orderports.RefundPort), new(*orderadapters.UnavailablePorts)),
	wire.Bind(new(orderports.AssignmentChecker), new(*orderadapters.UnavailablePorts)),
	orderusecase.NewCreateOrderUseCase,
	orderusecase.NewGetOrderUseCase,
	orderusecase.NewListOrdersUseCase,
	orderusecase.NewCancelOrderUseCase,
	orderusecase.NewOrderFulfillmentUseCase,
	orderusecase.NewCreateWalkInOrderUseCase,
	newOrderHandler,
	newOrderIdempotencyMiddleware,
	orderrouter.NewRouter,
)

// newOrderHandler adapts the concrete use cases to the handler's narrow ports.
func newOrderHandler(
	create *orderusecase.CreateOrderUseCase,
	get *orderusecase.GetOrderUseCase,
	list *orderusecase.ListOrdersUseCase,
	cancel *orderusecase.CancelOrderUseCase,
	fulfill *orderusecase.OrderFulfillmentUseCase,
	walkIn *orderusecase.CreateWalkInOrderUseCase,
) *orderhandler.Handler {
	return orderhandler.NewHandler(create, get, list, cancel, fulfill, walkIn)
}

func newOrderIdempotencyMiddleware(
	cfg *commerceconfig.Config,
	store sharedidempotency.Store,
) *middleware.IdempotencyMiddleware {
	return middleware.NewIdempotencyMiddleware(store, time.Duration(cfg.Idempotency.TTLHours)*time.Hour, cfg.App.Env)
}
