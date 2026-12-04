package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// buildPricedOrder reads the published menu and builds an order with a price
// snapshot. It does not persist.
func buildPricedOrder(
	ctx context.Context,
	menu ports.MenuReader,
	branchID uuid.UUID,
	mode orderconstants.ServiceMode,
	items []dto.CreateOrderItemInput,
) (*entities.Order, error) {
	if len(items) == 0 {
		return nil, ordererrors.ErrInvalidInput("validation.required")
	}
	menuItems, err := menu.GetEffectiveMenu(ctx, branchID, requestedItemIDs(items))
	if err != nil {
		return nil, err
	}
	prices := make(map[uuid.UUID]ports.EffectiveMenuItem, len(menuItems))
	for _, item := range menuItems {
		prices[item.ID] = item
	}

	orderID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	order := &entities.Order{
		BranchID:    branchID,
		ServiceMode: mode,
		Status:      orderconstants.OrderStatusPendingPayment,
		Lines:       make([]entities.OrderLine, 0, len(items)),
	}
	order.ID = orderID

	var subtotal int64
	for _, requested := range items {
		if requested.Quantity <= 0 {
			return nil, ordererrors.ErrInvalidInput("validation.gt")
		}
		item, ok := prices[requested.MenuItemID]
		if !ok || !item.Available {
			return nil, ordererrors.ErrMenuItemUnavailable()
		}
		lineID, lineErr := uuid.NewV7()
		if lineErr != nil {
			return nil, lineErr
		}
		lineTotal := item.EffectivePrice * int64(requested.Quantity)
		subtotal += lineTotal
		order.Lines = append(order.Lines, entities.OrderLine{
			OrderID:           orderID,
			MenuItemID:        item.ID,
			ItemNameSnapshot:  item.Name,
			UnitPriceSnapshot: item.EffectivePrice,
			Quantity:          requested.Quantity,
			LineTotal:         lineTotal,
			BaseEntity:        sharedentities.BaseEntity{ID: lineID},
		})
	}
	order.Subtotal = subtotal
	order.Total = subtotal
	return order, nil
}

func requestedItemIDs(items []dto.CreateOrderItemInput) []uuid.UUID {
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.MenuItemID)
	}
	return ids
}
