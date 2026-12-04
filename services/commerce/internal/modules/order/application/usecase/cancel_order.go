package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// CancelOrderUseCase cancels an order before preparation starts and requests a
// refund through the external payment/refund contract when eligible.
type CancelOrderUseCase struct {
	orders repositories.OrderRepository
	refund ports.RefundPort
	menu   ports.MenuReader
	audit  audit.Recorder
}

// NewCancelOrderUseCase wires the cancel-order use case.
func NewCancelOrderUseCase(
	orders repositories.OrderRepository,
	refund ports.RefundPort,
	menu ports.MenuReader,
	recorder audit.Recorder,
) *CancelOrderUseCase {
	return &CancelOrderUseCase{orders: orders, refund: refund, menu: menu, audit: recorder}
}

// Execute applies the cancellation rules and returns the updated order.
func (uc *CancelOrderUseCase) Execute(ctx context.Context, actor dto.Actor, orderID uuid.UUID) (*dto.OrderOutput, error) {
	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ordererrors.ErrNotFound()
		}
		return nil, err
	}
	if !canViewOrder(actor, order) {
		return nil, ordererrors.ErrNotFound()
	}
	if !order.Status.CanCancel() {
		return nil, ordererrors.ErrNotCancellable()
	}

	now := time.Now()
	fields := map[string]any{"cancelled_at": now}
	switch order.Status {
	case orderconstants.OrderStatusPendingPayment:
		// No refund for an unpaid order.
	case orderconstants.OrderStatusPaid:
		if _, err := uc.refund.RequestRefund(ctx, ports.RefundRequest{
			OrderID:   order.ID,
			AccountID: order.AccountID,
			Amount:    order.Total,
			Reason:    "cancelled before preparation",
		}); err != nil {
			return nil, err
		}
		fields["refund_requested_at"] = now
	default:
		return nil, ordererrors.ErrInvalidState()
	}

	updated, err := uc.orders.UpdateStatusIfCurrent(
		ctx, order.ID, order.Status, orderconstants.OrderStatusCancelled, fields,
	)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ordererrors.ErrInvalidState()
	}

	order.Status = orderconstants.OrderStatusCancelled
	order.CancelledAt = &now
	if requested, ok := fields["refund_requested_at"].(time.Time); ok {
		order.RefundRequestedAt = &requested
	}
	if order.PickupSlotID != nil {
		if err := uc.menu.ReleasePickupSlot(ctx, order.ID); err != nil {
			return nil, err
		}
	}
	if err := recordAudit(ctx, uc.audit, actor.AccountID, "order.cancelled", order.ID.String(), map[string]any{
		"refundRequested": order.RefundRequestedAt != nil,
		"total":           order.Total,
	}); err != nil {
		return nil, err
	}
	return mapper.ToOrderOutput(order), nil
}
