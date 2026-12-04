package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/repositories"
)

// GetOrderUseCase loads one order visible to the actor.
type GetOrderUseCase struct {
	orders repositories.OrderRepository
}

// NewGetOrderUseCase wires the get-order use case.
func NewGetOrderUseCase(orders repositories.OrderRepository) *GetOrderUseCase {
	return &GetOrderUseCase{orders: orders}
}

// Execute returns the order or a not-found error when it is absent or hidden.
func (uc *GetOrderUseCase) Execute(ctx context.Context, actor dto.Actor, orderID uuid.UUID) (*dto.OrderOutput, error) {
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
	return mapper.ToOrderOutput(order), nil
}
