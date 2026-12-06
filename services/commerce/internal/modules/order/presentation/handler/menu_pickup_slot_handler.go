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

// CreatePickupSlotUseCase creates a pickup slot.
type CreatePickupSlotUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, input orderdto.CreatePickupSlotInput) (*orderdto.PickupSlotOutput, error)
}

// UpdatePickupSlotUseCase patches a pickup slot.
type UpdatePickupSlotUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, id uuid.UUID, input orderdto.UpdatePickupSlotInput) (*orderdto.PickupSlotOutput, error)
}

// PickupSlotTransitionUseCase publishes or archives a pickup slot.
type PickupSlotTransitionUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.PickupSlotOutput, error)
}

// MenuPickupSlotHandler owns pickup-slot management operations.
type MenuPickupSlotHandler struct {
	create  CreatePickupSlotUseCase
	update  UpdatePickupSlotUseCase
	publish PickupSlotTransitionUseCase
	archive PickupSlotTransitionUseCase
}

func NewMenuPickupSlotHandler(
	create CreatePickupSlotUseCase,
	update UpdatePickupSlotUseCase,
	publish PickupSlotTransitionUseCase,
	archive PickupSlotTransitionUseCase,
) *MenuPickupSlotHandler {
	return &MenuPickupSlotHandler{create: create, update: update, publish: publish, archive: archive}
}

// CreatePickupSlot implements POST /order/pickup-slots.
func (h *MenuPickupSlotHandler) CreatePickupSlot(c *gin.Context) error {
	var body openapi.CreatePickupSlotJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	out, err := h.create.Execute(c.Request.Context(), actor, orderdto.CreatePickupSlotInput{
		BranchID: uuid.UUID(body.BranchId),
		StartAt:  body.StartAt,
		EndAt:    body.EndAt,
		Capacity: body.Capacity,
	})
	if err != nil {
		return err
	}
	presentation.CreatedWithLocation(c, menuPickupSlotLocation(out.ID), presentation.Message(c, i18n.SuccessOK), toOpenAPIPickupSlot(out))
	return nil
}

// UpdatePickupSlot implements PATCH /order/pickup-slots/{slotId}.
func (h *MenuPickupSlotHandler) UpdatePickupSlot(c *gin.Context) error {
	slotID, err := validation.GetUUIDParam(c, "slotId")
	if err != nil {
		return err
	}
	var body openapi.UpdatePickupSlotJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	out, err := h.update.Execute(c.Request.Context(), actor, slotID, orderdto.UpdatePickupSlotInput{
		StartAt:  body.StartAt,
		EndAt:    body.EndAt,
		Capacity: body.Capacity,
	})
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIPickupSlot(out))
	return nil
}

// PublishPickupSlot implements POST /order/pickup-slots/{slotId}/publish.
func (h *MenuPickupSlotHandler) PublishPickupSlot(c *gin.Context) error {
	return h.slotAction(c, h.publish.Execute)
}

// ArchivePickupSlot implements POST /order/pickup-slots/{slotId}/archive.
func (h *MenuPickupSlotHandler) ArchivePickupSlot(c *gin.Context) error {
	return h.slotAction(c, h.archive.Execute)
}

func (h *MenuPickupSlotHandler) slotAction(
	c *gin.Context,
	fn func(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.PickupSlotOutput, error),
) error {
	slotID, err := validation.GetUUIDParam(c, "slotId")
	if err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	out, err := fn(c.Request.Context(), actor, slotID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIPickupSlot(out))
	return nil
}
