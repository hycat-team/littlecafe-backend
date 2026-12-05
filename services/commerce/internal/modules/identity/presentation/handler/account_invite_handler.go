package handler

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// AccountInviteUseCase is the invite slice consumed by the HTTP handler.
type AccountInviteUseCase interface {
	Create(ctx context.Context, actor usecase.Actor, req identitydto.CreateAccountInviteRequest) (*identitydto.AccountInviteView, error)
	List(ctx context.Context, actor usecase.Actor, filter repositories.AccountInviteFilter, page repositories.AdminPageRequest) (*identitydto.AccountInvitePage, error)
	Revoke(ctx context.Context, actor usecase.Actor, inviteID uuid.UUID) (*identitydto.AccountInviteView, error)
	Resend(ctx context.Context, actor usecase.Actor, inviteID uuid.UUID) (*identitydto.AccountInviteView, error)
	Accept(ctx context.Context, actorID uuid.UUID, req identitydto.AcceptAccountInviteRequest) (*identitydto.AccountInviteAcceptance, error)
}

// AccountInviteHandler owns the US6 HTTP operations.
type AccountInviteHandler struct {
	invites AccountInviteUseCase
}

// NewAccountInviteHandler builds the US6 handler.
func NewAccountInviteHandler(invites AccountInviteUseCase) *AccountInviteHandler {
	return &AccountInviteHandler{invites: invites}
}

// ListAccountInvites implements GET /identity/account-invites.
func (h *AccountInviteHandler) ListAccountInvites(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	page, err := queryAdminPage(c)
	if err != nil {
		return err
	}
	branchID, err := queryOptionalUUID(c, "branchId")
	if err != nil {
		return err
	}
	status, err := queryOptionalInviteStatus(c)
	if err != nil {
		return err
	}
	filter := repositories.AccountInviteFilter{
		Status:   status,
		BranchID: branchID,
		Email:    strings.TrimSpace(c.Query("email")),
	}
	if status == constants.InviteStatusExpired {
		filter.Status = ""
		filter.Expired = true
	}
	result, err := h.invites.List(c.Request.Context(), actor, filter, page)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessAccountInvites), toOpenAPIAccountInvitePage(*result))
	return nil
}

// CreateAccountInvite implements POST /identity/account-invites.
func (h *AccountInviteHandler) CreateAccountInvite(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	var body openapi.CreateAccountInviteJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	view, err := h.invites.Create(c.Request.Context(), actor, createAccountInviteRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.Created(c, presentation.Message(c, locales.SuccessAccountInviteCreated), toOpenAPIAccountInvite(*view))
	return nil
}

// RevokeAccountInvite implements POST /identity/account-invites/{inviteId}/revoke.
func (h *AccountInviteHandler) RevokeAccountInvite(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	inviteID, err := validation.GetUUIDParam(c, "inviteId")
	if err != nil {
		return err
	}
	view, err := h.invites.Revoke(c.Request.Context(), actor, inviteID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessAccountInviteRevoked), toOpenAPIAccountInvite(*view))
	return nil
}

// ResendAccountInvite implements POST /identity/account-invites/{inviteId}/resend.
func (h *AccountInviteHandler) ResendAccountInvite(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	inviteID, err := validation.GetUUIDParam(c, "inviteId")
	if err != nil {
		return err
	}
	view, err := h.invites.Resend(c.Request.Context(), actor, inviteID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessAccountInviteResent), toOpenAPIAccountInvite(*view))
	return nil
}

// AcceptAccountInvite implements POST /identity/account-invites/accept. It works
// with or without a bearer session; the use case requires the identity fields
// only for anonymous acceptance.
func (h *AccountInviteHandler) AcceptAccountInvite(c *gin.Context) error {
	var body openapi.AcceptAccountInviteJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	acceptance, err := h.invites.Accept(c.Request.Context(), contextutils.GetUserIdOptional(c), acceptAccountInviteRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessAccountInviteAccepted), toOpenAPIAccountInviteAcceptance(*acceptance))
	return nil
}

func queryOptionalInviteStatus(c *gin.Context) (constants.InviteStatus, error) {
	raw := strings.TrimSpace(c.Query("status"))
	if raw == "" {
		return "", nil
	}
	status := constants.InviteStatus(strings.ToUpper(raw))
	if !status.IsValid() {
		return "", apperror.NewBadRequest(i18n.ValidationParamInvalid, "status")
	}
	return status, nil
}
