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

func TestListOrdersMultiRoleUsesBranchScopeWhenFiltered(t *testing.T) {
	t.Parallel()
	actorID, otherID, branchA, branchB := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()

	ownID, branchOrderID := uuid.New(), uuid.New()
	own := &entities.Order{
		BranchID: branchB, AccountID: &actorID,
		Status: orderconstants.OrderStatusPendingPayment,
	}
	own.ID = ownID
	repo.orders[ownID] = own
	branchOrder := &entities.Order{
		BranchID: branchA, AccountID: &otherID,
		Status: orderconstants.OrderStatusPendingPayment,
	}
	branchOrder.ID = branchOrderID
	repo.orders[branchOrderID] = branchOrder

	actor := dto.Actor{
		AccountID: actorID,
		Grants: []dto.RoleGrant{
			{Role: roleslug.Guardian},
			{Role: roleslug.Manager, BranchID: &branchA},
		},
	}
	uc := NewListOrdersUseCase(repo)

	page, err := uc.Execute(context.Background(), actor, dto.ListOrdersInput{})
	if err != nil {
		t.Fatalf("Execute() without branch filter error = %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != ownID {
		t.Fatalf("multi-role page without branch filter = %+v, want only own order", page.Items)
	}

	page, err = uc.Execute(context.Background(), actor, dto.ListOrdersInput{BranchID: &branchA})
	if err != nil {
		t.Fatalf("Execute() with granted branch error = %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != branchOrderID {
		t.Fatalf("multi-role page with branch filter = %+v, want branch order", page.Items)
	}

	if _, err := uc.Execute(context.Background(), actor, dto.ListOrdersInput{BranchID: &branchB}); err == nil {
		t.Fatal("Execute() with ungranted branch error = nil, want cross-branch denial")
	}
}
