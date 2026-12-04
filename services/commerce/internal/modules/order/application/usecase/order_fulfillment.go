package usecase

import (
	"context"
	"errors"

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

// OrderFulfillmentUseCase moves a paid order through preparation, serving and
// completion under a Staff assignment.
type OrderFulfillmentUseCase struct {
	orders     repositories.OrderRepository
	assignment ports.AssignmentChecker
	audit      audit.Recorder
}

// NewOrderFulfillmentUseCase wires the fulfillment use case.
func NewOrderFulfillmentUseCase(
	orders repositories.OrderRepository,
	assignment ports.AssignmentChecker,
	recorder audit.Recorder,
) *OrderFulfillmentUseCase {
	return &OrderFulfillmentUseCase{orders: orders, assignment: assignment, audit: recorder}
}

// Accept moves PAID to PREPARING.
func (uc *OrderFulfillmentUseCase) Accept(ctx context.Context, actor dto.Actor, orderID uuid.UUID) (*dto.OrderOutput, error) {
	return uc.transition(ctx, actor, orderID, orderconstants.OrderStatusPaid, orderconstants.OrderStatusPreparing)
}

// Serve moves PREPARING to SERVED.
func (uc *OrderFulfillmentUseCase) Serve(ctx context.Context, actor dto.Actor, orderID uuid.UUID) (*dto.OrderOutput, error) {
	return uc.transition(ctx, actor, orderID, orderconstants.OrderStatusPreparing, orderconstants.OrderStatusServed)
}

// Complete moves SERVED to COMPLETED.
func (uc *OrderFulfillmentUseCase) Complete(ctx context.Context, actor dto.Actor, orderID uuid.UUID) (*dto.OrderOutput, error) {
	return uc.transition(ctx, actor, orderID, orderconstants.OrderStatusServed, orderconstants.OrderStatusCompleted)
}

func (uc *OrderFulfillmentUseCase) transition(
	ctx context.Context,
	actor dto.Actor,
	orderID uuid.UUID,
	from orderconstants.OrderStatus,
	to orderconstants.OrderStatus,
) (*dto.OrderOutput, error) {
	order, err := uc.orders.GetByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ordererrors.ErrNotFound()
		}
		return nil, err
	}
	if !canOperateBranch(actor, order.BranchID) {
		return nil, ordererrors.ErrForbidden()
	}
	assigned, err := uc.assignment.IsAssigned(ctx, actor.AccountID, order.BranchID)
	if err != nil {
		return nil, err
	}
	if !assigned {
		return nil, ordererrors.ErrForbidden()
	}
	if order.Status != from {
		return nil, ordererrors.ErrInvalidState()
	}

	updated, err := uc.orders.UpdateStatusIfCurrent(ctx, order.ID, from, to, nil)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ordererrors.ErrInvalidState()
	}
	order.Status = to
	action := "order.preparing"
	switch to {
	case orderconstants.OrderStatusServed:
		action = "order.served"
	case orderconstants.OrderStatusCompleted:
		action = "order.completed"
	}
	if err := recordAudit(ctx, uc.audit, actor.AccountID, action, order.ID.String(), map[string]any{
		"branchId": order.BranchID.String(),
		"status":   string(to),
	}); err != nil {
		return nil, err
	}
	return mapper.ToOrderOutput(order), nil
}
