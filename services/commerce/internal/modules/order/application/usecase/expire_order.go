package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
)

// ExpireOrderUseCase cancels an unpaid order and releases its pickup slot.
type ExpireOrderUseCase struct {
	orders repositories.OrderRepository
	menu   ports.MenuReader
	audit  audit.Recorder
}

func NewExpireOrderUseCase(orders repositories.OrderRepository, menu ports.MenuReader, recorder audit.Recorder) *ExpireOrderUseCase {
	return &ExpireOrderUseCase{orders: orders, menu: menu, audit: recorder}
}

// Execute is idempotent: an order already past PENDING_PAYMENT is left unchanged.
func (uc *ExpireOrderUseCase) Execute(ctx context.Context, orderID uuid.UUID) error {
	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ordererrors.ErrNotFound()
		}
		return err
	}
	if order.Status != orderconstants.OrderStatusPendingPayment {
		return nil
	}
	now := time.Now()
	updated, err := uc.orders.UpdateStatusIfCurrent(
		ctx, order.ID, orderconstants.OrderStatusPendingPayment, orderconstants.OrderStatusCancelled,
		map[string]any{"cancelled_at": now},
	)
	if err != nil {
		return err
	}
	if !updated {
		return nil
	}
	if order.PickupSlotID != nil {
		if err := uc.menu.ReleasePickupSlot(ctx, order.ID); err != nil {
			return err
		}
	}
	return recordAudit(ctx, uc.audit, uuid.Nil, "order.expired", order.ID.String(), nil)
}
