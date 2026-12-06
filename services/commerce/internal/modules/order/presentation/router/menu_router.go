// Package router mounts Menu catalog HTTP routes with gateway identity and RBAC.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// MenuRouter mounts the public menu reads and the protected Menu admin routes.
type MenuRouter struct {
	public    *handler.MenuPublicHandler
	admin     *handler.MenuAdminHandler
	overrides *handler.MenuOverrideHandler
	slots     *handler.MenuPickupSlotHandler
	auth      middleware.Guard
	idem      *middleware.IdempotencyMiddleware
}

func NewMenuRouter(
	public *handler.MenuPublicHandler,
	admin *handler.MenuAdminHandler,
	overrides *handler.MenuOverrideHandler,
	slots *handler.MenuPickupSlotHandler,
	auth middleware.Guard,
	idem *middleware.IdempotencyMiddleware,
) *MenuRouter {
	return &MenuRouter{public: public, admin: admin, overrides: overrides, slots: slots, auth: auth, idem: idem}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *MenuRouter) Register(api *gin.RouterGroup) {
	order := api.Group("/order")

	order.GET("/menu", presentation.WrapHandler(r.public.ListMenu))
	order.GET("/pickup-slots", presentation.WrapHandler(r.public.ListPickupSlots))

	secured := order.Group("")
	secured.Use(r.auth.Handle())

	secured.GET("/menu-items",
		middleware.RolesAuthorize(roleslug.Admin),
		presentation.WrapHandler(r.admin.ListMenuItems),
	)
	secured.POST("/menu-items",
		middleware.RolesAuthorize(roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.admin.CreateMenuItem),
	)
	secured.PATCH("/menu-items/:menuItemId",
		middleware.RolesAuthorize(roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.admin.UpdateMenuItem),
	)
	secured.POST("/menu-items/:menuItemId/publish",
		middleware.RolesAuthorize(roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.admin.PublishMenuItem),
	)
	secured.POST("/menu-items/:menuItemId/archive",
		middleware.RolesAuthorize(roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.admin.ArchiveMenuItem),
	)

	secured.GET("/menu-items/:menuItemId/overrides",
		middleware.RolesAuthorize(roleslug.Admin, roleslug.Manager),
		presentation.WrapHandler(r.overrides.ListBranchOverrides),
	)
	secured.POST("/menu-items/:menuItemId/overrides",
		middleware.RolesAuthorize(roleslug.Manager),
		r.idem.Handle(),
		presentation.WrapHandler(r.overrides.ProposeOverride),
	)
	secured.POST("/menu-overrides/:overrideId/approve",
		middleware.RolesAuthorize(roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.overrides.ApproveOverride),
	)
	secured.POST("/menu-overrides/:overrideId/reject",
		middleware.RolesAuthorize(roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.overrides.RejectOverride),
	)

	secured.POST("/pickup-slots",
		middleware.RolesAuthorize(roleslug.Manager, roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.slots.CreatePickupSlot),
	)
	secured.PATCH("/pickup-slots/:slotId",
		middleware.RolesAuthorize(roleslug.Manager, roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.slots.UpdatePickupSlot),
	)
	secured.POST("/pickup-slots/:slotId/publish",
		middleware.RolesAuthorize(roleslug.Manager, roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.slots.PublishPickupSlot),
	)
	secured.POST("/pickup-slots/:slotId/archive",
		middleware.RolesAuthorize(roleslug.Manager, roleslug.Admin),
		r.idem.Handle(),
		presentation.WrapHandler(r.slots.ArchivePickupSlot),
	)
}
