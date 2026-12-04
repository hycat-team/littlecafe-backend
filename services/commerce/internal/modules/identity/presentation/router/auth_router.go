// Package router mounts the Identity US1 HTTP routes. Public and protected
// groups are registered separately so the auth middleware only guards the
// operations that require a bearer token.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// AuthRouter mounts the US1 auth and self-service profile routes.
type AuthRouter struct {
	handler *handler.Handler
	auth    *middleware.AuthMiddleware
}

// NewAuthRouter builds the US1 router.
func NewAuthRouter(h *handler.Handler, auth *middleware.AuthMiddleware) *AuthRouter {
	return &AuthRouter{handler: h, auth: auth}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *AuthRouter) Register(api *gin.RouterGroup) {
	identity := api.Group("/identity")

	identity.POST("/auth/register", presentation.WrapHandler(r.handler.RegisterGuardian))
	identity.GET("/auth/registrations/:registrationId", presentation.WrapHandler(r.handler.GetRegistrationStatus))
	identity.POST("/auth/register/confirm-otp", presentation.WrapHandler(r.handler.ConfirmRegistrationOtp))
	identity.POST("/auth/register/resend-otp", presentation.WrapHandler(r.handler.ResendRegistrationOtp))
	identity.POST("/auth/login", presentation.WrapHandler(r.handler.Login))
	identity.POST("/auth/google/exchange", presentation.WrapHandler(r.handler.GoogleExchange))

	protected := identity.Group("")
	protected.Use(r.auth.Handle())
	protected.POST("/auth/google/link", presentation.WrapHandler(r.handler.LinkGoogle))
	protected.POST("/auth/google/unlink/request", presentation.WrapHandler(r.handler.RequestGoogleUnlink))
	protected.POST("/auth/google/unlink/confirm", presentation.WrapHandler(r.handler.ConfirmGoogleUnlink))
	protected.GET("/accounts/me", presentation.WrapHandler(r.handler.GetMyAccount))
	protected.PATCH("/accounts/me", presentation.WrapHandler(r.handler.UpdateMyAccount))
}
