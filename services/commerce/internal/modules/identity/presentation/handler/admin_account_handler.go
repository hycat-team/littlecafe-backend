package handler

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// AdminAccountUseCase is the admin account slice consumed by the handler.
type AdminAccountUseCase interface {
	List(ctx context.Context, filter identitydto.AdminAccountFilter, page repositories.AdminPageRequest) (*identitydto.AdminAccountPage, error)
	Get(ctx context.Context, accountID uuid.UUID) (*identitydto.AdminAccountView, error)
	Disable(ctx context.Context, actorID, accountID uuid.UUID) (*identitydto.AdminAccountView, error)
	Enable(ctx context.Context, actorID, accountID uuid.UUID) (*identitydto.AdminAccountView, error)
	RevokeSessions(ctx context.Context, actorID, accountID uuid.UUID) error
}

// AdminAccountHandler owns the US7 HTTP operations.
type AdminAccountHandler struct {
	accounts AdminAccountUseCase
}

// NewAdminAccountHandler builds the US7 handler.
func NewAdminAccountHandler(accounts AdminAccountUseCase) *AdminAccountHandler {
	return &AdminAccountHandler{accounts: accounts}
}

// ListAccounts implements GET /identity/accounts.
func (h *AdminAccountHandler) ListAccounts(c *gin.Context) error {
	page, err := queryAdminPage(c)
	if err != nil {
		return err
	}
	status, err := queryOptionalAccountStatus(c)
	if err != nil {
		return err
	}
	role, err := queryOptionalRole(c, "role")
	if err != nil {
		return err
	}
	branchID, err := queryOptionalUUID(c, "branchId")
	if err != nil {
		return err
	}
	result, err := h.accounts.List(c.Request.Context(), identitydto.AdminAccountFilter{
		Email:    strings.TrimSpace(c.Query("email")),
		Status:   status,
		Role:     role,
		BranchID: branchID,
	}, page)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessAccounts), toOpenAPIAccountPage(*result))
	return nil
}

// GetAccount implements GET /identity/accounts/{accountId}.
func (h *AdminAccountHandler) GetAccount(c *gin.Context) error {
	accountID, err := validation.GetUUIDParam(c, "accountId")
	if err != nil {
		return err
	}
	view, err := h.accounts.Get(c.Request.Context(), accountID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessAccount), toOpenAPIAccountDetail(*view))
	return nil
}

// DisableAccount implements POST /identity/accounts/{accountId}/disable.
func (h *AdminAccountHandler) DisableAccount(c *gin.Context) error {
	actorID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	accountID, err := validation.GetUUIDParam(c, "accountId")
	if err != nil {
		return err
	}
	view, err := h.accounts.Disable(c.Request.Context(), actorID, accountID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessAccountDisabled), toOpenAPIAccountDetail(*view))
	return nil
}

// EnableAccount implements POST /identity/accounts/{accountId}/enable.
func (h *AdminAccountHandler) EnableAccount(c *gin.Context) error {
	actorID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	accountID, err := validation.GetUUIDParam(c, "accountId")
	if err != nil {
		return err
	}
	view, err := h.accounts.Enable(c.Request.Context(), actorID, accountID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessAccountEnabled), toOpenAPIAccountDetail(*view))
	return nil
}

// RevokeAccountSessions implements POST /identity/accounts/{accountId}/revoke-sessions.
func (h *AdminAccountHandler) RevokeAccountSessions(c *gin.Context) error {
	actorID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	accountID, err := validation.GetUUIDParam(c, "accountId")
	if err != nil {
		return err
	}
	if err := h.accounts.RevokeSessions(c.Request.Context(), actorID, accountID); err != nil {
		return err
	}
	presentation.NoContent(c)
	return nil
}

func queryOptionalAccountStatus(c *gin.Context) (constants.AccountStatus, error) {
	raw := strings.TrimSpace(c.Query("status"))
	if raw == "" {
		return "", nil
	}
	status := constants.AccountStatus(strings.ToUpper(raw))
	if !status.IsValid() {
		return "", apperror.NewBadRequest(i18n.ValidationParamInvalid, "status")
	}
	return status, nil
}
