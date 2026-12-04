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

// ConfirmPaymentUseCase applies a verified payment/cash result to an order.
type ConfirmPaymentUseCase struct {
	orders repositories.OrderRepository
	audit  audit.Recorder
}

// NewConfirmPaymentUseCase wires the payment-confirmation use case.
func NewConfirmPaymentUseCase(orders repositories.OrderRepository, recorder audit.Recorder) *ConfirmPaymentUseCase {
	return &ConfirmPaymentUseCase{orders: orders, audit: recorder}
}

// Execute moves PENDING_PAYMENT to PAID. Repeating the same result is a no-op.
func (uc *ConfirmPaymentUseCase) Execute(ctx context.Context, orderID uuid.UUID, result ports.PaymentResult) (*dto.OrderOutput, error) {
	if !result.Method.IsValid() || result.Reference == "" {
		return nil, ordererrors.ErrInvalidInput("validation.required")
	}
	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ordererrors.ErrNotFound()
		}
		return nil, err
	}

	if order.Status == orderconstants.OrderStatusPaid {
		if order.PaymentReference != nil && *order.PaymentReference == result.Reference {
			return mapper.ToOrderOutput(order), nil
		}
		return nil, ordererrors.ErrInvalidState()
	}
	if order.Status != orderconstants.OrderStatusPendingPayment {
		return nil, ordererrors.ErrInvalidState()
	}

	paidAt := result.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now()
	}
	updated, err := uc.orders.UpdateStatusIfCurrent(
		ctx, order.ID, orderconstants.OrderStatusPendingPayment, orderconstants.OrderStatusPaid,
		map[string]any{
			"paid_at":           paidAt,
			"payment_method":    result.Method,
			"payment_reference": result.Reference,
		},
	)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ordererrors.ErrInvalidState()
	}

	order.Status = orderconstants.OrderStatusPaid
	order.PaidAt = &paidAt
	order.PaymentMethod = &result.Method
	order.PaymentReference = &result.Reference
	if err := recordAudit(ctx, uc.audit, uuid.Nil, "order.paid", order.ID.String(), map[string]any{
		"method":    string(result.Method),
		"reference": result.Reference,
	}); err != nil {
		return nil, err
	}
	return mapper.ToOrderOutput(order), nil
}
