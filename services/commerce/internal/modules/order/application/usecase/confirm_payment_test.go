package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

func TestConfirmPaymentMovesPendingToPaid(t *testing.T) {
	t.Parallel()
	orderID, branchID, accountID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	order := &entities.Order{
		BranchID: branchID, AccountID: &accountID,
		Status: orderconstants.OrderStatusPendingPayment, Total: 50000,
	}
	order.ID = orderID
	repo.orders[orderID] = order
	uc := NewConfirmPaymentUseCase(repo, nil)
	result := ports.PaymentResult{
		Reference: "cash-ref-1",
		Method:    orderconstants.PaymentMethodCash,
		PaidAt:    time.Now(),
	}

	out, err := uc.Execute(context.Background(), orderID, result)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if out.Status != orderconstants.OrderStatusPaid || out.PaymentReference == nil || *out.PaymentReference != "cash-ref-1" {
		t.Fatalf("order = %+v, want PAID with reference", out)
	}

	again, err := uc.Execute(context.Background(), orderID, result)
	if err != nil || again.Status != orderconstants.OrderStatusPaid {
		t.Fatalf("idempotent Execute() = %+v, err = %v", again, err)
	}
}

func TestConfirmPaymentRejectsNonPending(t *testing.T) {
	t.Parallel()
	orderID := uuid.New()
	repo := newFakeOrderRepo()
	order := &entities.Order{Status: orderconstants.OrderStatusPreparing}
	order.ID = orderID
	repo.orders[orderID] = order
	uc := NewConfirmPaymentUseCase(repo, nil)

	_, err := uc.Execute(context.Background(), orderID, ports.PaymentResult{
		Reference: "ref", Method: orderconstants.PaymentMethodWallet, PaidAt: time.Now(),
	})
	if err == nil {
		t.Fatal("Execute() error = nil, want invalid state")
	}
}
