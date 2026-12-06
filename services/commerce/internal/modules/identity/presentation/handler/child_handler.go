package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/locales"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// ChildUseCase is the child slice consumed by the HTTP handler.
type ChildUseCase interface {
	List(ctx context.Context, guardianID uuid.UUID, cursor string, limit int) (*identitydto.ChildPage, error)
	Create(ctx context.Context, guardianID uuid.UUID, req identitydto.CreateChildRequest) (*identitydto.ChildView, error)
	Get(ctx context.Context, guardianID, childID uuid.UUID) (*identitydto.ChildView, error)
	Update(ctx context.Context, guardianID, childID uuid.UUID, req identitydto.UpdateChildRequest) (*identitydto.ChildView, error)
}

// GuardianLinkUseCase is the invite/link slice consumed by the HTTP handler.
type GuardianLinkUseCase interface {
	CreateInvite(ctx context.Context, guardianID, childID uuid.UUID) (*identitydto.GuardianInviteView, error)
	AcceptInvite(ctx context.Context, guardianID uuid.UUID, code string) (*identitydto.GuardianLinkView, error)
	RevokeLink(ctx context.Context, actor usecase.Actor, childID, linkID uuid.UUID) error
}

// ChildHandler owns the US5 HTTP operations.
type ChildHandler struct {
	children ChildUseCase
	links    GuardianLinkUseCase
}

// NewChildHandler builds the US5 handler.
func NewChildHandler(children ChildUseCase, links GuardianLinkUseCase) *ChildHandler {
	return &ChildHandler{children: children, links: links}
}

// ListChildren implements GET /identity/children.
func (h *ChildHandler) ListChildren(c *gin.Context) error {
	guardianID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	cursor, limit, err := queryCursorPage(c)
	if err != nil {
		return err
	}
	result, err := h.children.List(c.Request.Context(), guardianID, cursor, limit)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessChildren), toOpenAPIChildPage(*result))
	return nil
}

// CreateChild implements POST /identity/children.
func (h *ChildHandler) CreateChild(c *gin.Context) error {
	guardianID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	var body openapi.CreateChildJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	view, err := h.children.Create(c.Request.Context(), guardianID, createChildRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	location := "/api/v1/identity/children/" + view.ID.String()
	presentation.CreatedWithLocation(c, location, presentation.Message(c, locales.SuccessChildCreated), toOpenAPIChildDetail(*view))
	return nil
}

// GetChild implements GET /identity/children/{childId}.
func (h *ChildHandler) GetChild(c *gin.Context) error {
	guardianID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	childID, err := validation.GetUUIDParam(c, "childId")
	if err != nil {
		return err
	}
	view, err := h.children.Get(c.Request.Context(), guardianID, childID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessChild), toOpenAPIChildDetail(*view))
	return nil
}

// UpdateChild implements PATCH /identity/children/{childId}.
func (h *ChildHandler) UpdateChild(c *gin.Context) error {
	guardianID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	childID, err := validation.GetUUIDParam(c, "childId")
	if err != nil {
		return err
	}
	var body openapi.UpdateChildJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	view, err := h.children.Update(c.Request.Context(), guardianID, childID, updateChildRequestFromOpenAPI(body))
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessChildUpdated), toOpenAPIChildDetail(*view))
	return nil
}

// CreateGuardianInvite implements POST /identity/children/{childId}/guardian-invites.
func (h *ChildHandler) CreateGuardianInvite(c *gin.Context) error {
	guardianID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	childID, err := validation.GetUUIDParam(c, "childId")
	if err != nil {
		return err
	}
	invite, err := h.links.CreateInvite(c.Request.Context(), guardianID, childID)
	if err != nil {
		return err
	}
	presentation.Created(c, presentation.Message(c, locales.SuccessGuardianInviteCreated), toOpenAPIGuardianInvite(*invite))
	return nil
}

// AcceptGuardianInvite implements POST /identity/guardian-invites/accept.
func (h *ChildHandler) AcceptGuardianInvite(c *gin.Context) error {
	guardianID, err := contextutils.GetUserId(c)
	if err != nil {
		return err
	}
	var body openapi.AcceptGuardianInviteJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	link, err := h.links.AcceptInvite(c.Request.Context(), guardianID, acceptGuardianInviteRequestFromOpenAPI(body).Code)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, locales.SuccessGuardianInviteAccepted), toOpenAPIGuardianLink(*link))
	return nil
}

// RevokeGuardianLink implements DELETE /identity/children/{childId}/guardian-links/{linkId}.
func (h *ChildHandler) RevokeGuardianLink(c *gin.Context) error {
	actor, err := actorFromContext(c)
	if err != nil {
		return err
	}
	childID, err := validation.GetUUIDParam(c, "childId")
	if err != nil {
		return err
	}
	linkID, err := validation.GetUUIDParam(c, "linkId")
	if err != nil {
		return err
	}
	if err := h.links.RevokeLink(c.Request.Context(), actor, childID, linkID); err != nil {
		return err
	}
	presentation.NoContent(c)
	return nil
}
