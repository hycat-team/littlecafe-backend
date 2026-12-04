package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

func TestCancelUnpaidOrderWithoutRefund(t *testing.T) {
	t.Parallel()
	accountID, branchID, orderID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	refund := &fakeRefund{}
	order := &entities.Order{
		BranchID: branchID, AccountID: &accountID,
		Status: orderconstants.OrderStatusPendingPayment, Total: 50000,
	}
	order.ID = orderID
	repo.orders[orderID] = order
	uc := NewCancelOrderUseCase(repo, refund, &fakeMenu{}, nil)

	out, err := uc.Execute(context.Background(), guardianActor(accountID), orderID)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if out.Status != orderconstants.OrderStatusCancelled {
		t.Fatalf("status = %s, want CANCELLED", out.Status)
	}
	if refund.called {
		t.Fatal("refund must not be requested for an unpaid order")
	}
}

func TestCancelPaidOrderRequestsRefund(t *testing.T) {
	t.Parallel()
	accountID, branchID, orderID, slotID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	refund := &fakeRefund{}
	menu := &fakeMenu{}
	order := &entities.Order{
		BranchID: branchID, AccountID: &accountID,
		Status: orderconstants.OrderStatusPaid, Total: 50000,
		PickupSlotID: &slotID,
	}
	order.ID = orderID
	repo.orders[orderID] = order
	uc := NewCancelOrderUseCase(repo, refund, menu, nil)

	out, err := uc.Execute(context.Background(), guardianActor(accountID), orderID)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if out.Status != orderconstants.OrderStatusCancelled || out.RefundRequestedAt == nil {
		t.Fatalf("order = %+v, want CANCELLED with refund requested", out)
	}
	if !refund.called {
		t.Fatal("refund must be requested for a paid order")
	}
	if len(menu.released) != 1 || menu.released[0] != orderID {
		t.Fatalf("released = %+v, want order release", menu.released)
	}
}

func TestCancelPreparingOrderRejected(t *testing.T) {
	t.Parallel()
	accountID, branchID, orderID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	refund := &fakeRefund{}
	order := &entities.Order{
		BranchID: branchID, AccountID: &accountID,
		Status: orderconstants.OrderStatusPreparing, Total: 50000,
	}
	order.ID = orderID
	repo.orders[orderID] = order
	uc := NewCancelOrderUseCase(repo, refund, &fakeMenu{}, nil)

	if _, err := uc.Execute(context.Background(), guardianActor(accountID), orderID); err == nil {
		t.Fatal("Execute() error = nil, want invalid state")
	}
	if refund.called {
		t.Fatal("refund must not be requested after preparation starts")
	}
}
