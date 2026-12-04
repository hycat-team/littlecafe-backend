package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
)

func TestGetOrderOwnership(t *testing.T) {
	t.Parallel()
	ownerID, otherID, branchID, orderID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	order := &entities.Order{
		BranchID: branchID, AccountID: &ownerID,
		Status: orderconstants.OrderStatusPaid,
	}
	order.ID = orderID
	repo.orders[orderID] = order
	uc := NewGetOrderUseCase(repo)

	out, err := uc.Execute(context.Background(), guardianActor(ownerID), orderID)
	if err != nil || out.ID != orderID {
		t.Fatalf("owner get = %+v, err = %v", out, err)
	}
	if _, err := uc.Execute(context.Background(), guardianActor(otherID), orderID); err == nil {
		t.Fatal("other guardian must not read the order")
	}
}
