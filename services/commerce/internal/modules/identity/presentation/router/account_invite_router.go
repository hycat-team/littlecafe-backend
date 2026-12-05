// Package router mounts the Identity US6 account-invite routes.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// AccountInviteRouter mounts Staff/Manager invite operations.
type AccountInviteRouter struct {
	handler *handler.AccountInviteHandler
	auth    *middleware.AuthMiddleware
}

// NewAccountInviteRouter builds the US6 router.
func NewAccountInviteRouter(h *handler.AccountInviteHandler, auth *middleware.AuthMiddleware) *AccountInviteRouter {
	return &AccountInviteRouter{handler: h, auth: auth}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *AccountInviteRouter) Register(api *gin.RouterGroup) {
	identity := api.Group("/identity")

	// Accept works for an anonymous invitee (creates an account) or an
	// authenticated account whose email matches the invite.
	accept := identity.Group("")
	accept.Use(r.auth.OptionalHandle())
	accept.POST("/account-invites/accept", presentation.WrapHandler(r.handler.AcceptAccountInvite))

	manage := identity.Group("")
	manage.Use(r.auth.Handle(), middleware.RolesAuthorize(roleslug.Admin, roleslug.Manager))
	manage.GET("/account-invites", presentation.WrapHandler(r.handler.ListAccountInvites))
	manage.POST("/account-invites", presentation.WrapHandler(r.handler.CreateAccountInvite))
	manage.POST("/account-invites/:inviteId/revoke", presentation.WrapHandler(r.handler.RevokeAccountInvite))
	manage.POST("/account-invites/:inviteId/resend", presentation.WrapHandler(r.handler.ResendAccountInvite))
}
