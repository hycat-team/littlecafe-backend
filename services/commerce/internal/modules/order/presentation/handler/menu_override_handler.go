package handler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/validation"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// ListOverridesUseCase lists branch overrides.
type ListOverridesUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, menuItemID, branchID uuid.UUID) (*orderdto.OverridePage, error)
}

// ProposeOverrideUseCase proposes a branch override.
type ProposeOverrideUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, input orderdto.ProposeOverrideInput) (*orderdto.OverrideOutput, error)
}

// OverrideTransitionUseCase approves or rejects an override.
type OverrideTransitionUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.OverrideOutput, error)
}

// MenuOverrideHandler owns branch price override operations.
type MenuOverrideHandler struct {
	list    ListOverridesUseCase
	propose ProposeOverrideUseCase
	approve OverrideTransitionUseCase
	reject  OverrideTransitionUseCase
}

func NewMenuOverrideHandler(
	list ListOverridesUseCase,
	propose ProposeOverrideUseCase,
	approve OverrideTransitionUseCase,
	reject OverrideTransitionUseCase,
) *MenuOverrideHandler {
	return &MenuOverrideHandler{list: list, propose: propose, approve: approve, reject: reject}
}

// ListBranchOverrides implements GET /order/menu-items/{menuItemId}/overrides.
func (h *MenuOverrideHandler) ListBranchOverrides(c *gin.Context) error {
	menuItemID, err := validation.GetUUIDParam(c, "menuItemId")
	if err != nil {
		return err
	}
	branchID, err := menuOverridesInput(c)
	if err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	page, err := h.list.Execute(c.Request.Context(), actor, menuItemID, branchID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIOverridePage(page))
	return nil
}

// ProposeOverride implements POST /order/menu-items/{menuItemId}/overrides.
func (h *MenuOverrideHandler) ProposeOverride(c *gin.Context) error {
	menuItemID, err := validation.GetUUIDParam(c, "menuItemId")
	if err != nil {
		return err
	}
	var body openapi.ProposeOverrideJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	out, err := h.propose.Execute(c.Request.Context(), actor, orderdto.ProposeOverrideInput{
		MenuItemID:  menuItemID,
		BranchID:    uuid.UUID(body.BranchId),
		Price:       body.Price,
		EffectiveAt: body.EffectiveAt,
	})
	if err != nil {
		return err
	}
	presentation.CreatedWithLocation(c, menuOverrideLocation(out.ID), presentation.Message(c, i18n.SuccessOK), toOpenAPIOverride(out))
	return nil
}

// ApproveOverride implements POST /order/menu-overrides/{overrideId}/approve.
func (h *MenuOverrideHandler) ApproveOverride(c *gin.Context) error {
	return h.overrideAction(c, h.approve.Execute)
}

// RejectOverride implements POST /order/menu-overrides/{overrideId}/reject.
func (h *MenuOverrideHandler) RejectOverride(c *gin.Context) error {
	return h.overrideAction(c, h.reject.Execute)
}

func (h *MenuOverrideHandler) overrideAction(
	c *gin.Context,
	fn func(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.OverrideOutput, error),
) error {
	overrideID, err := validation.GetUUIDParam(c, "overrideId")
	if err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	out, err := fn(c.Request.Context(), actor, overrideID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIOverride(out))
	return nil
}
