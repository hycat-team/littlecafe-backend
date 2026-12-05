// Package router mounts the Identity US5 child and GuardianLink routes.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// ChildRouter mounts child and GuardianLink operations.
type ChildRouter struct {
	handler *handler.ChildHandler
	auth    *middleware.AuthMiddleware
}

// NewChildRouter builds the US5 router.
func NewChildRouter(h *handler.ChildHandler, auth *middleware.AuthMiddleware) *ChildRouter {
	return &ChildRouter{handler: h, auth: auth}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *ChildRouter) Register(api *gin.RouterGroup) {
	identity := api.Group("/identity")

	guardian := identity.Group("")
	guardian.Use(r.auth.Handle(), middleware.RolesAuthorize(roleslug.Guardian))
	guardian.GET("/children", presentation.WrapHandler(r.handler.ListChildren))
	guardian.POST("/children", presentation.WrapHandler(r.handler.CreateChild))
	guardian.GET("/children/:childId", presentation.WrapHandler(r.handler.GetChild))
	guardian.PATCH("/children/:childId", presentation.WrapHandler(r.handler.UpdateChild))
	guardian.POST("/children/:childId/guardian-invites", presentation.WrapHandler(r.handler.CreateGuardianInvite))
	guardian.POST("/guardian-invites/accept", presentation.WrapHandler(r.handler.AcceptGuardianInvite))

	// Admin may revoke a link by ID but has no child read endpoint.
	linkAdmin := identity.Group("")
	linkAdmin.Use(r.auth.Handle(), middleware.RolesAuthorize(roleslug.Guardian, roleslug.Admin))
	linkAdmin.DELETE("/children/:childId/guardian-links/:linkId", presentation.WrapHandler(r.handler.RevokeGuardianLink))
}
