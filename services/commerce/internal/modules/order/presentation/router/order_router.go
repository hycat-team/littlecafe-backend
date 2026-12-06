// Package router mounts order HTTP routes with gateway identity and RBAC.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// Router mounts order operations.
type Router struct {
	handler *handler.Handler
	auth    middleware.Guard
	idem    *middleware.IdempotencyMiddleware
}

// NewRouter builds the order router.
func NewRouter(h *handler.Handler, auth middleware.Guard, idem *middleware.IdempotencyMiddleware) *Router {
	return &Router{handler: h, auth: auth, idem: idem}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *Router) Register(api *gin.RouterGroup) {
	order := api.Group("/order")

	order.GET("/orders",
		r.auth.Handle(),
		middleware.RolesAuthorize(roleslug.Guardian, roleslug.Staff, roleslug.Manager),
		presentation.WrapHandler(r.handler.ListOrders),
	)
	order.POST("/orders",
		r.auth.Handle(),
		middleware.RolesAuthorize(roleslug.Guardian),
		r.idem.Handle(),
		presentation.WrapHandler(r.handler.CreateOrder),
	)
	order.GET("/orders/:orderId",
		r.auth.Handle(),
		middleware.RolesAuthorize(roleslug.Guardian, roleslug.Staff, roleslug.Manager),
		presentation.WrapHandler(r.handler.GetOrder),
	)
	order.POST("/orders/:orderId/cancel",
		r.auth.Handle(),
		middleware.RolesAuthorize(roleslug.Guardian, roleslug.Staff, roleslug.Manager),
		r.idem.Handle(),
		presentation.WrapHandler(r.handler.CancelOrder),
	)
	order.POST("/orders/:orderId/accept",
		r.auth.Handle(),
		middleware.RolesAuthorize(roleslug.Staff),
		presentation.WrapHandler(r.handler.AcceptOrder),
	)
	order.POST("/orders/:orderId/serve",
		r.auth.Handle(),
		middleware.RolesAuthorize(roleslug.Staff),
		presentation.WrapHandler(r.handler.ServeOrder),
	)
	order.POST("/orders/:orderId/complete",
		r.auth.Handle(),
		middleware.RolesAuthorize(roleslug.Staff),
		presentation.WrapHandler(r.handler.CompleteOrder),
	)
	order.POST("/walk-in-orders",
		r.auth.Handle(),
		middleware.RolesAuthorize(roleslug.Staff),
		r.idem.Handle(),
		presentation.WrapHandler(r.handler.CreateWalkInOrder),
	)
}
