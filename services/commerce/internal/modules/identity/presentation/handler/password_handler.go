package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// PasswordResetUseCase is the forgot/reset slice consumed by the HTTP handler.
type PasswordResetUseCase interface {
	ForgotPassword(ctx context.Context, req identitydto.ForgotPasswordRequest) error
	ResendOTP(ctx context.Context, req identitydto.ResendForgotPasswordOTPRequest) error
	ConfirmOTP(ctx context.Context, req identitydto.ConfirmForgotPasswordOTPRequest) (*identitydto.ResetTokenResponse, error)
	ResetPassword(ctx context.Context, req identitydto.ResetPasswordRequest) error
}

// ChangePasswordUseCase is the authenticated change-password slice.
type ChangePasswordUseCase interface {
	ChangePassword(ctx context.Context, accountID uuid.UUID, req identitydto.ChangePasswordRequest) error
}

// PasswordHandler owns the US3 HTTP operations.
type PasswordHandler struct {
	reset  PasswordResetUseCase
	change ChangePasswordUseCase
}

// NewPasswordHandler builds the US3 handler.
func NewPasswordHandler(reset PasswordResetUseCase, change ChangePasswordUseCase) *PasswordHandler {
	return &PasswordHandler{reset: reset, change: change}
}

// ForgotPassword implements POST /identity/auth/forgot-password.
func (h *PasswordHandler) ForgotPassword(c *gin.Context) error {
	var body openapi.ForgotPasswordJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	if err := h.reset.ForgotPassword(c.Request.Context(), forgotPasswordRequestFromOpenAPI(body)); err != nil {
		return err
	}
	presentation.Accepted(c, presentation.Message(c, locales.SuccessPasswordResetRequested), nil)
	return nil
}

// ConfirmForgotPasswordOtp implements POST /identity/auth/forgot-password/confirm-otp.
func (h *PasswordHandler) ConfirmForgotPasswordOtp(c *gin.Context) error {
	var body openapi.ConfirmForgotPasswordOtpJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	token, err := h.reset.ConfirmOTP(c.Request.Context(), confirmForgotPasswordOTPRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessPasswordResetOTPConfirmed), toOpenAPIResetTokenResponse(*token))
	return nil
}

// ResendForgotPasswordOtp implements POST /identity/auth/forgot-password/resend-otp.
func (h *PasswordHandler) ResendForgotPasswordOtp(c *gin.Context) error {
	var body openapi.ResendForgotPasswordOtpJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	if err := h.reset.ResendOTP(c.Request.Context(), resendForgotPasswordOTPRequestFromOpenAPI(body)); err != nil {
		return err
	}
	presentation.Accepted(c, presentation.Message(c, locales.SuccessPasswordResetRequested), nil)
	return nil
}

// ResetPassword implements POST /identity/auth/reset-password.
func (h *PasswordHandler) ResetPassword(c *gin.Context) error {
	var body openapi.ResetPasswordJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	if err := h.reset.ResetPassword(c.Request.Context(), resetPasswordRequestFromOpenAPI(body)); err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessPasswordReset), nil)
	return nil
}

// ChangePassword implements POST /identity/auth/change-password.
func (h *PasswordHandler) ChangePassword(c *gin.Context) error {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	var body openapi.ChangePasswordJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	if err := h.change.ChangePassword(c.Request.Context(), accountID, changePasswordRequestFromOpenAPI(body)); err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessPasswordChanged), nil)
	return nil
}
