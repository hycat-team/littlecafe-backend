package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestListOrdersScopesByGuardianAndBranch(t *testing.T) {
	t.Parallel()
	guardianID, otherID, branchID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	ownID, otherOrderID := uuid.New(), uuid.New()
	own := &entities.Order{
		BranchID: branchID, AccountID: &guardianID,
		Status: orderconstants.OrderStatusPendingPayment,
	}
	own.ID = ownID
	repo.orders[ownID] = own
	otherOrder := &entities.Order{
		BranchID: branchID, AccountID: &otherID,
		Status: orderconstants.OrderStatusPendingPayment,
	}
	otherOrder.ID = otherOrderID
	repo.orders[otherOrderID] = otherOrder
	uc := NewListOrdersUseCase(repo)

	page, err := uc.Execute(context.Background(), guardianActor(guardianID), dto.ListOrdersInput{})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != ownID {
		t.Fatalf("guardian page = %+v, want only own order", page.Items)
	}

	staffPage, err := uc.Execute(context.Background(), branchActor(uuid.New(), branchID, roleslug.Staff), dto.ListOrdersInput{})
	if err != nil {
		t.Fatalf("staff Execute() error = %v", err)
	}
	if len(staffPage.Items) != 2 {
		t.Fatalf("staff page size = %d, want 2", len(staffPage.Items))
	}
}

func TestListOrdersRejectsOtherBranch(t *testing.T) {
	t.Parallel()
	repo := newFakeOrderRepo()
	uc := NewListOrdersUseCase(repo)
	otherBranch := uuid.New()

	_, err := uc.Execute(
		context.Background(),
		branchActor(uuid.New(), uuid.New(), roleslug.Manager),
		dto.ListOrdersInput{BranchID: &otherBranch},
	)
	if err == nil {
		t.Fatal("Execute() error = nil, want cross-branch denial")
	}
}
