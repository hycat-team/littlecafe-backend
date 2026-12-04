package mapper

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

// ToOrderOutput maps an order entity to its read model.
func ToOrderOutput(order *entities.Order) *dto.OrderOutput {
	if order == nil {
		return nil
	}
	out := &dto.OrderOutput{
		ID:                  order.ID,
		BranchID:            order.BranchID,
		AccountID:           order.AccountID,
		ServiceMode:         order.ServiceMode,
		Status:              order.Status,
		Subtotal:            order.Subtotal,
		Total:               order.Total,
		PickupSlotID:        order.PickupSlotID,
		PickupSlotStart:     order.PickupSlotStart,
		PickupSlotEnd:       order.PickupSlotEnd,
		PickupReservationID: order.PickupReservationID,
		PaymentMethod:       order.PaymentMethod,
		PaymentReference:    order.PaymentReference,
		PaidAt:              order.PaidAt,
		CancelledAt:         order.CancelledAt,
		RefundRequestedAt:   order.RefundRequestedAt,
		RefundedAt:          order.RefundedAt,
		CreatedAt:           order.CreatedAt,
		UpdatedAt:           order.UpdatedAt,
	}
	out.Lines = make([]dto.OrderLineOutput, 0, len(order.Lines))
	for i := range order.Lines {
		line := order.Lines[i]
		out.Lines = append(out.Lines, dto.OrderLineOutput{
			ID:         line.ID,
			MenuItemID: line.MenuItemID,
			ItemName:   line.ItemNameSnapshot,
			UnitPrice:  line.UnitPriceSnapshot,
			Quantity:   line.Quantity,
			LineTotal:  line.LineTotal,
		})
	}
	return out
}

// ToOrderOutputs maps a slice of order entities to read models.
func ToOrderOutputs(orders []*entities.Order) []*dto.OrderOutput {
	out := make([]*dto.OrderOutput, 0, len(orders))
	for _, order := range orders {
		out = append(out, ToOrderOutput(order))
	}
	return out
}
