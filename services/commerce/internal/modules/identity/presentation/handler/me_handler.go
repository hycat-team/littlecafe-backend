package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// GetMyAccount implements GET /identity/accounts/me.
func (h *Handler) GetMyAccount(c *gin.Context) error {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	profile, err := h.me.GetProfile(c.Request.Context(), accountID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIAccountProfile(*profile))
	return nil
}

// UpdateMyAccount implements PATCH /identity/accounts/me.
func (h *Handler) UpdateMyAccount(c *gin.Context) error {
	accountID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	var body openapi.UpdateMyAccountJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	profile, err := h.me.UpdateProfile(c.Request.Context(), accountID, updateProfileRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessProfileUpdated), toOpenAPIAccountProfile(*profile))
	return nil
}
