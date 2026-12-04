package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// RegisterGuardian implements POST /identity/auth/register.
func (h *Handler) RegisterGuardian(c *gin.Context) error {
	var body openapi.RegisterGuardianJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	accepted, err := h.register.Register(c.Request.Context(), registerRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.AcceptedWithLocation(c, accepted.Location(), presentation.Message(c, locales.SuccessRegistrationAccepted), toOpenAPIRegisterAccepted(*accepted))
	return nil
}

// ConfirmRegistrationOtp implements POST /identity/auth/register/confirm-otp.
func (h *Handler) ConfirmRegistrationOtp(c *gin.Context) error {
	var body openapi.ConfirmRegistrationOtpJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	token, err := h.register.ConfirmOTP(c.Request.Context(), confirmRegistrationOTPRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	h.writeToken(c, *token, locales.SuccessOTPConfirmed)
	return nil
}

// ResendRegistrationOtp implements POST /identity/auth/register/resend-otp.
func (h *Handler) ResendRegistrationOtp(c *gin.Context) error {
	var body openapi.ResendRegistrationOtpJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	accepted, err := h.register.ResendOTP(c.Request.Context(), resendRegistrationOTPRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.AcceptedWithLocation(c, accepted.Location(), presentation.Message(c, locales.SuccessRegistrationAccepted), toOpenAPIRegisterAccepted(*accepted))
	return nil
}

// GetRegistrationStatus implements GET /identity/auth/registrations/{registrationId}.
func (h *Handler) GetRegistrationStatus(c *gin.Context) error {
	registrationID, err := validation.GetUUIDParam(c, "registrationId")
	if err != nil {
		return err
	}
	status, err := h.register.Status(c.Request.Context(), registrationID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessRegistrationStatus), toOpenAPIRegistrationStatus(*status))
	return nil
}

// Login implements POST /identity/auth/login.
func (h *Handler) Login(c *gin.Context) error {
	var body openapi.LoginJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	token, err := h.login.Login(c.Request.Context(), loginRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	h.writeToken(c, *token, locales.SuccessLogin)
	return nil
}

// GoogleExchange implements POST /identity/auth/google/exchange.
func (h *Handler) GoogleExchange(c *gin.Context) error {
	var body openapi.GoogleExchangeJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	token, err := h.google.Exchange(c.Request.Context(), googleExchangeRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	h.writeToken(c, *token, locales.SuccessLogin)
	return nil
}

// LinkGoogle implements POST /identity/auth/google/link.
func (h *Handler) LinkGoogle(c *gin.Context) error {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	var body openapi.LinkGoogleJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	profile, err := h.google.Link(c.Request.Context(), accountID, googleExchangeRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessGoogleLinked), toOpenAPIAccountProfile(*profile))
	return nil
}

// RequestGoogleUnlink implements POST /identity/auth/google/unlink/request.
func (h *Handler) RequestGoogleUnlink(c *gin.Context) error {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	if err := h.google.RequestUnlink(c.Request.Context(), accountID); err != nil {
		return err
	}
	presentation.Accepted(c, presentation.Message(c, locales.SuccessGoogleUnlinkRequested), nil)
	return nil
}

// ConfirmGoogleUnlink implements POST /identity/auth/google/unlink/confirm.
func (h *Handler) ConfirmGoogleUnlink(c *gin.Context) error {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	var body openapi.ConfirmGoogleUnlinkJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	if err := h.google.ConfirmUnlink(c.Request.Context(), accountID, googleUnlinkConfirmRequestFromOpenAPI(body)); err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessGoogleUnlinked), nil)
	return nil
}
