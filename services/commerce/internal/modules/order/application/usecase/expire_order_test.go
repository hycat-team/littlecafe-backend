package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

func TestExpireOrderReleasesPickupSlot(t *testing.T) {
	t.Parallel()
	orderID, slotID := uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	menu := &fakeMenu{}
	order := &entities.Order{
		Status:       orderconstants.OrderStatusPendingPayment,
		PickupSlotID: &slotID,
	}
	order.ID = orderID
	repo.orders[orderID] = order

	if err := NewExpireOrderUseCase(repo, menu, nil).Execute(context.Background(), orderID); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if order.Status != orderconstants.OrderStatusCancelled {
		t.Fatalf("status = %s, want CANCELLED", order.Status)
	}
	if len(menu.released) != 1 || menu.released[0] != orderID {
		t.Fatalf("released = %+v, want order release", menu.released)
	}
}

func TestExpireOrderSkipsNonPending(t *testing.T) {
	t.Parallel()
	orderID := uuid.New()
	repo := newFakeOrderRepo()
	order := &entities.Order{Status: orderconstants.OrderStatusPaid}
	order.ID = orderID
	repo.orders[orderID] = order

	if err := NewExpireOrderUseCase(repo, &fakeMenu{}, nil).Execute(context.Background(), orderID); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if order.Status != orderconstants.OrderStatusPaid {
		t.Fatalf("status = %s, want PAID unchanged", order.Status)
	}
}
