package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestManagerCanReadBranchOrderAndReconciliationFields(t *testing.T) {
	t.Parallel()
	managerID, branchID, orderID := uuid.New(), uuid.New(), uuid.New()
	paidAt := time.Now().Add(-time.Hour)
	ref := "pay-ref-1"
	repo := newFakeOrderRepo()
	order := &entities.Order{
		BranchID:         branchID,
		Status:           orderconstants.OrderStatusPaid,
		PaymentReference: &ref,
		PaidAt:           &paidAt,
	}
	order.ID = orderID
	repo.orders[orderID] = order

	manager := branchActor(managerID, branchID, roleslug.Manager)
	out, err := NewGetOrderUseCase(repo).Execute(context.Background(), manager, orderID)
	if err != nil {
		t.Fatalf("manager get error = %v", err)
	}
	if out.PaymentReference == nil || *out.PaymentReference != ref || out.PaidAt == nil {
		t.Fatalf("reconciliation fields missing: %+v", out)
	}

	page, err := NewListOrdersUseCase(repo).Execute(context.Background(), manager, dto.ListOrdersInput{})
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("manager list = %+v, err = %v", page, err)
	}

	otherManager := branchActor(uuid.New(), uuid.New(), roleslug.Manager)
	if _, err := NewGetOrderUseCase(repo).Execute(context.Background(), otherManager, orderID); err == nil {
		t.Fatal("other-branch manager must not read the order")
	}
}
