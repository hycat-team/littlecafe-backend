package usecase

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

// CreateWalkInOrderUseCase creates a staff order at the counter.
type CreateWalkInOrderUseCase struct {
	orders     repositories.OrderRepository
	menu       ports.MenuReader
	assignment ports.AssignmentChecker
	uow        sharedrepositories.IUnitOfWork
	audit      audit.Recorder
}

// NewCreateWalkInOrderUseCase wires the walk-in use case.
func NewCreateWalkInOrderUseCase(
	orders repositories.OrderRepository,
	menu ports.MenuReader,
	assignment ports.AssignmentChecker,
	uow sharedrepositories.IUnitOfWork,
	recorder audit.Recorder,
) *CreateWalkInOrderUseCase {
	return &CreateWalkInOrderUseCase{orders: orders, menu: menu, assignment: assignment, uow: uow, audit: recorder}
}

// Execute creates an account-less WALK_IN order for an assigned Staff member.
func (uc *CreateWalkInOrderUseCase) Execute(ctx context.Context, actor dto.Actor, input dto.CreateOrderInput) (*dto.OrderOutput, error) {
	if actor.AccountID == uuid.Nil || input.BranchID == uuid.Nil {
		return nil, ordererrors.ErrForbidden()
	}
	if !canOperateBranch(actor, input.BranchID) {
		return nil, ordererrors.ErrForbidden()
	}
	assigned, err := uc.assignment.IsAssigned(ctx, actor.AccountID, input.BranchID)
	if err != nil {
		return nil, err
	}
	if !assigned {
		return nil, ordererrors.ErrForbidden()
	}
	if !input.PaymentMethod.IsValid() {
		return nil, ordererrors.ErrInvalidInput("validation.oneof")
	}

	order, err := buildPricedOrder(ctx, uc.menu, input.BranchID, orderconstants.ServiceModeWalkIn, input.Items)
	if err != nil {
		return nil, err
	}
	order.AccountID = nil
	order.PaymentMethod = &input.PaymentMethod

	if err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if err := uc.orders.Create(txCtx, order); err != nil {
			return err
		}
		return recordAudit(txCtx, uc.audit, actor.AccountID, "order.walkin_created", order.ID.String(), map[string]any{
			"branchId": order.BranchID.String(),
			"total":    order.Total,
		})
	}); err != nil {
		return nil, err
	}
	return mapper.ToOrderOutput(order), nil
}
