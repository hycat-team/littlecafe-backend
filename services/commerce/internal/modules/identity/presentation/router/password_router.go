// Package router mounts the Identity US3 password routes. Forgot/reset are
// public because they authenticate with the email OTP and one-time reset token;
// change-password requires an access token.
package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

// PasswordRouter mounts the password-reset and change-password routes.
type PasswordRouter struct {
	handler *handler.PasswordHandler
	auth    *middleware.AuthMiddleware
}

// NewPasswordRouter builds the US3 router.
func NewPasswordRouter(h *handler.PasswordHandler, auth *middleware.AuthMiddleware) *PasswordRouter {
	return &PasswordRouter{handler: h, auth: auth}
}

// Register implements bootstrap.ModuleRouter structurally.
func (r *PasswordRouter) Register(api *gin.RouterGroup) {
	identity := api.Group("/identity")

	identity.POST("/auth/forgot-password", presentation.WrapHandler(r.handler.ForgotPassword))
	identity.POST("/auth/forgot-password/confirm-otp", presentation.WrapHandler(r.handler.ConfirmForgotPasswordOtp))
	identity.POST("/auth/forgot-password/resend-otp", presentation.WrapHandler(r.handler.ResendForgotPasswordOtp))
	identity.POST("/auth/reset-password", presentation.WrapHandler(r.handler.ResetPassword))

	protected := identity.Group("")
	protected.Use(r.auth.Handle())
	protected.POST("/auth/change-password", presentation.WrapHandler(r.handler.ChangePassword))
}
