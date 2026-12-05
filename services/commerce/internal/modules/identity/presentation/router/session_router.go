// Package router mounts the Identity US2 session routes. Refresh is public
// because it authenticates with the opaque refresh token; logout and logout-all
// require a valid access token.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// SessionRouter mounts refresh/logout/logout-all.
type SessionRouter struct {
	handler *handler.SessionHandler
	auth    *middleware.AuthMiddleware
}

// NewSessionRouter builds the US2 router.
func NewSessionRouter(h *handler.SessionHandler, auth *middleware.AuthMiddleware) *SessionRouter {
	return &SessionRouter{handler: h, auth: auth}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *SessionRouter) Register(api *gin.RouterGroup) {
	identity := api.Group("/identity")

	identity.POST("/auth/refresh", presentation.WrapHandler(r.handler.Refresh))

	protected := identity.Group("")
	protected.Use(r.auth.Handle())
	protected.POST("/auth/logout", presentation.WrapHandler(r.handler.Logout))
	protected.POST("/auth/logout-all", presentation.WrapHandler(r.handler.LogoutAll))
}
