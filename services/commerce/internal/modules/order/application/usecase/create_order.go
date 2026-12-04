package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

const defaultPickupReservationTTL = 15 * time.Minute

// CreateOrderUseCase creates a Guardian order with a price snapshot.
type CreateOrderUseCase struct {
	orders repositories.OrderRepository
	menu   ports.MenuReader
	uow    sharedrepositories.IUnitOfWork
	audit  audit.Recorder
}

// NewCreateOrderUseCase wires the create-order use case.
func NewCreateOrderUseCase(
	orders repositories.OrderRepository,
	menu ports.MenuReader,
	uow sharedrepositories.IUnitOfWork,
	recorder audit.Recorder,
) *CreateOrderUseCase {
	return &CreateOrderUseCase{orders: orders, menu: menu, uow: uow, audit: recorder}
}

// Execute validates the request, snapshots prices and persists the order.
func (uc *CreateOrderUseCase) Execute(ctx context.Context, actor dto.Actor, input dto.CreateOrderInput) (*dto.OrderOutput, error) {
	if !actor.HasRole(roleslug.Guardian) || actor.AccountID == uuid.Nil {
		return nil, ordererrors.ErrForbidden()
	}
	if input.BranchID == uuid.Nil {
		return nil, ordererrors.ErrInvalidInput("validation.param.missing")
	}
	if !input.ServiceMode.IsValid() || input.ServiceMode.IsWalkIn() {
		return nil, ordererrors.ErrInvalidInput("validation.oneof")
	}
	if !input.PaymentMethod.IsValid() {
		return nil, ordererrors.ErrInvalidInput("validation.oneof")
	}
	var slotInfo *ports.PickupSlotInfo
	if input.ServiceMode.RequiresPickupSlot() {
		if input.PickupSlotID == nil || *input.PickupSlotID == uuid.Nil {
			return nil, ordererrors.ErrInvalidInput("validation.required")
		}
		slot, slotErr := uc.menu.GetPickupSlot(ctx, *input.PickupSlotID)
		if slotErr != nil {
			return nil, slotErr
		}
		if slot.BranchID != input.BranchID || !slot.Available {
			return nil, ordererrors.ErrPickupSlotUnavailable()
		}
		slotInfo = &slot
	}

	order, err := buildPricedOrder(ctx, uc.menu, input.BranchID, input.ServiceMode, input.Items)
	if err != nil {
		return nil, err
	}
	order.AccountID = &actor.AccountID
	order.PaymentMethod = &input.PaymentMethod
	if slotInfo != nil {
		order.PickupSlotID = input.PickupSlotID
		order.PickupSlotStart = &slotInfo.StartAt
		order.PickupSlotEnd = &slotInfo.EndAt
	}

	if err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if input.PickupSlotID != nil {
			reservationID, reserveErr := uc.menu.ReservePickupSlot(
				txCtx, *input.PickupSlotID, order.ID, defaultPickupReservationTTL,
			)
			if reserveErr != nil {
				return reserveErr
			}
			order.PickupReservationID = &reservationID
		}
		if err := uc.orders.Create(txCtx, order); err != nil {
			return err
		}
		return recordAudit(txCtx, uc.audit, actor.AccountID, "order.created", order.ID.String(), map[string]any{
			"branchId": order.BranchID.String(),
			"total":    order.Total,
		})
	}); err != nil {
		return nil, err
	}
	return mapper.ToOrderOutput(order), nil
}
