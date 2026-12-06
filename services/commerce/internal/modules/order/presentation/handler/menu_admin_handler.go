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

// ListMenuItemsUseCase lists global menu items for Admin.
type ListMenuItemsUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, input orderdto.ListMenuItemsInput) (*orderdto.MenuItemPage, error)
}

// CreateMenuItemUseCase creates a global menu item.
type CreateMenuItemUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, input orderdto.CreateMenuItemInput) (*orderdto.MenuItemOutput, error)
}

// UpdateMenuItemUseCase patches a global menu item.
type UpdateMenuItemUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, id uuid.UUID, input orderdto.UpdateMenuItemInput) (*orderdto.MenuItemOutput, error)
}

// MenuItemTransitionUseCase publishes or archives a menu item.
type MenuItemTransitionUseCase interface {
	Execute(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.MenuItemOutput, error)
}

// MenuAdminHandler owns the global menu-item management operations.
type MenuAdminHandler struct {
	list    ListMenuItemsUseCase
	create  CreateMenuItemUseCase
	update  UpdateMenuItemUseCase
	publish MenuItemTransitionUseCase
	archive MenuItemTransitionUseCase
}

func NewMenuAdminHandler(
	list ListMenuItemsUseCase,
	create CreateMenuItemUseCase,
	update UpdateMenuItemUseCase,
	publish MenuItemTransitionUseCase,
	archive MenuItemTransitionUseCase,
) *MenuAdminHandler {
	return &MenuAdminHandler{list: list, create: create, update: update, publish: publish, archive: archive}
}

// ListMenuItems implements GET /order/menu-items.
func (h *MenuAdminHandler) ListMenuItems(c *gin.Context) error {
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	input, err := menuItemsInput(c)
	if err != nil {
		return err
	}
	page, err := h.list.Execute(c.Request.Context(), actor, input)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIMenuItemPage(page))
	return nil
}

// CreateMenuItem implements POST /order/menu-items.
func (h *MenuAdminHandler) CreateMenuItem(c *gin.Context) error {
	var body openapi.CreateMenuItemJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	input := orderdto.CreateMenuItemInput{Name: body.Name, Price: body.Price}
	if body.Available != nil {
		input.Available = *body.Available
	}
	out, err := h.create.Execute(c.Request.Context(), actor, input)
	if err != nil {
		return err
	}
	presentation.CreatedWithLocation(c, menuItemLocation(out.ID), presentation.Message(c, i18n.SuccessOK), toOpenAPIMenuItem(out))
	return nil
}

// UpdateMenuItem implements PATCH /order/menu-items/{menuItemId}.
func (h *MenuAdminHandler) UpdateMenuItem(c *gin.Context) error {
	menuItemID, err := validation.GetUUIDParam(c, "menuItemId")
	if err != nil {
		return err
	}
	var body openapi.UpdateMenuItemJSONRequestBody
	if err := validation.BindJSON(c, &body); err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	out, err := h.update.Execute(c.Request.Context(), actor, menuItemID, orderdto.UpdateMenuItemInput{
		Name:      body.Name,
		Price:     body.Price,
		Available: body.Available,
	})
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIMenuItem(out))
	return nil
}

// PublishMenuItem implements POST /order/menu-items/{menuItemId}/publish.
func (h *MenuAdminHandler) PublishMenuItem(c *gin.Context) error {
	return h.menuItemAction(c, h.publish.Execute)
}

// ArchiveMenuItem implements POST /order/menu-items/{menuItemId}/archive.
func (h *MenuAdminHandler) ArchiveMenuItem(c *gin.Context) error {
	return h.menuItemAction(c, h.archive.Execute)
}

func (h *MenuAdminHandler) menuItemAction(
	c *gin.Context,
	fn func(ctx context.Context, actor orderdto.Actor, id uuid.UUID) (*orderdto.MenuItemOutput, error),
) error {
	menuItemID, err := validation.GetUUIDParam(c, "menuItemId")
	if err != nil {
		return err
	}
	actor, err := menuActorFromContext(c)
	if err != nil {
		return err
	}
	out, err := fn(c.Request.Context(), actor, menuItemID)
	if err != nil {
		return err
	}
	presentation.Success(c, presentation.Message(c, i18n.SuccessOK), toOpenAPIMenuItem(out))
	return nil
}
