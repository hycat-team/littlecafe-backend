package handler

import (
	"context"

	"github.com/gin-gonic/gin"

	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// ListMenuUseCase is the public effective-menu read slice.
type ListMenuUseCase interface {
	Execute(ctx context.Context, input orderdto.ListMenuInput) (*orderdto.MenuPage, error)
}

// ListPickupSlotsUseCase is the public pickup-slot read slice.
type ListPickupSlotsUseCase interface {
	Execute(ctx context.Context, input orderdto.ListPickupSlotsInput) (*orderdto.PickupSlotPage, error)
}

// MenuPublicHandler owns the public menu and pickup-slot reads.
type MenuPublicHandler struct {
	listMenu  ListMenuUseCase
	listSlots ListPickupSlotsUseCase
}

func NewMenuPublicHandler(listMenu ListMenuUseCase, listSlots ListPickupSlotsUseCase) *MenuPublicHandler {
	return &MenuPublicHandler{listMenu: listMenu, listSlots: listSlots}
}

// ListMenu implements GET /order/menu.
func (h *MenuPublicHandler) ListMenu(c *gin.Context) error {
	input, err := menuListInput(c)
	if err != nil {
		return err
	}
	page, err := h.listMenu.Execute(c.Request.Context(), input)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIMenuPage(page))
	return nil
}

// ListPickupSlots implements GET /order/pickup-slots.
func (h *MenuPublicHandler) ListPickupSlots(c *gin.Context) error {
	input, err := menuPickupSlotsInput(c)
	if err != nil {
		return err
	}
	page, err := h.listSlots.Execute(c.Request.Context(), input)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIPickupSlotPage(page))
	return nil
}
