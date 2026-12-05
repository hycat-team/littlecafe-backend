// Package router mounts the Identity US7 admin account routes.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// AdminAccountRouter mounts Admin-only account administration.
type AdminAccountRouter struct {
	handler *handler.AdminAccountHandler
	auth    *middleware.AuthMiddleware
}

// NewAdminAccountRouter builds the US7 router.
func NewAdminAccountRouter(h *handler.AdminAccountHandler, auth *middleware.AuthMiddleware) *AdminAccountRouter {
	return &AdminAccountRouter{handler: h, auth: auth}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *AdminAccountRouter) Register(api *gin.RouterGroup) {
	identity := api.Group("/identity")
	admin := identity.Group("")
	admin.Use(r.auth.Handle(), middleware.RolesAuthorize(roleslug.Admin))
	admin.GET("/accounts", presentation.WrapHandler(r.handler.ListAccounts))
	admin.GET("/accounts/:accountId", presentation.WrapHandler(r.handler.GetAccount))
	admin.POST("/accounts/:accountId/disable", presentation.WrapHandler(r.handler.DisableAccount))
	admin.POST("/accounts/:accountId/enable", presentation.WrapHandler(r.handler.EnableAccount))
	admin.POST("/accounts/:accountId/revoke-sessions", presentation.WrapHandler(r.handler.RevokeAccountSessions))
}
