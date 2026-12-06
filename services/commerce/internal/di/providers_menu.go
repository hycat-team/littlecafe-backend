package di

import (
	"time"

	"github.com/google/wire"

	commerceconfig "github.com/hycat-team/littlecafe-backend/services/commerce/internal/config"
	orderusecase "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/usecase"
	orderrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	orderadapters "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/infrastructure/adapters"
	orderpersistence "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/infrastructure/persistence"
	orderhandler "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/handler"
	orderrouter "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/router"
	orderworker "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/worker"
	sharedidempotency "github.com/hycat-team/littlecafe-backend/shared/application/interface/idempotency"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// MenuProviderSet supplies the Menu catalog persistence, use cases, HTTP
// handlers, router and expiry worker.
var MenuProviderSet = wire.NewSet(
	orderpersistence.NewMenuRepository,
	wire.Bind(new(orderrepositories.MenuRepository), new(*orderpersistence.MenuRepositoryImpl)),
	orderpersistence.NewPickupSlotRepository,
	wire.Bind(new(orderrepositories.PickupSlotRepository), new(*orderpersistence.PickupSlotRepositoryImpl)),
	orderadapters.NewBranchReaderAdapter,
	orderusecase.NewListMenuUseCase,
	orderusecase.NewListPickupSlotsUseCase,
	orderusecase.NewListMenuItemsUseCase,
	orderusecase.NewCreateMenuItemUseCase,
	orderusecase.NewUpdateMenuItemUseCase,
	orderusecase.NewPublishMenuItemUseCase,
	orderusecase.NewArchiveMenuItemUseCase,
	orderusecase.NewListOverridesUseCase,
	orderusecase.NewProposeOverrideUseCase,
	orderusecase.NewApproveOverrideUseCase,
	orderusecase.NewRejectOverrideUseCase,
	orderusecase.NewCreatePickupSlotUseCase,
	orderusecase.NewUpdatePickupSlotUseCase,
	orderusecase.NewPublishPickupSlotUseCase,
	orderusecase.NewArchivePickupSlotUseCase,
	newMenuPublicHandler,
	newMenuAdminHandler,
	newMenuOverrideHandler,
	newMenuPickupSlotHandler,
	newMenuIdempotencyMiddleware,
	orderrouter.NewMenuRouter,
	orderworker.NewPickupSlotExpiryWorker,
)

func newMenuPublicHandler(
	listMenu *orderusecase.ListMenuUseCase,
	listSlots *orderusecase.ListPickupSlotsUseCase,
) *orderhandler.MenuPublicHandler {
	return orderhandler.NewMenuPublicHandler(listMenu, listSlots)
}

func newMenuAdminHandler(
	list *orderusecase.ListMenuItemsUseCase,
	create *orderusecase.CreateMenuItemUseCase,
	update *orderusecase.UpdateMenuItemUseCase,
	publish *orderusecase.PublishMenuItemUseCase,
	archive *orderusecase.ArchiveMenuItemUseCase,
) *orderhandler.MenuAdminHandler {
	return orderhandler.NewMenuAdminHandler(list, create, update, publish, archive)
}

func newMenuOverrideHandler(
	list *orderusecase.ListOverridesUseCase,
	propose *orderusecase.ProposeOverrideUseCase,
	approve *orderusecase.ApproveOverrideUseCase,
	reject *orderusecase.RejectOverrideUseCase,
) *orderhandler.MenuOverrideHandler {
	return orderhandler.NewMenuOverrideHandler(list, propose, approve, reject)
}

func newMenuPickupSlotHandler(
	create *orderusecase.CreatePickupSlotUseCase,
	update *orderusecase.UpdatePickupSlotUseCase,
	publish *orderusecase.PublishPickupSlotUseCase,
	archive *orderusecase.ArchivePickupSlotUseCase,
) *orderhandler.MenuPickupSlotHandler {
	return orderhandler.NewMenuPickupSlotHandler(create, update, publish, archive)
}

func newMenuIdempotencyMiddleware(
	cfg *commerceconfig.Config,
	store sharedidempotency.Store,
) *middleware.IdempotencyMiddleware {
	return middleware.NewIdempotencyMiddleware(store, time.Duration(cfg.Idempotency.TTLHours)*time.Hour, cfg.App.Env)
}
