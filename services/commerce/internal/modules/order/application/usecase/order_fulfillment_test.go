package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestFulfillmentTransitions(t *testing.T) {
	t.Parallel()
	staffID, branchID, orderID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	order := &entities.Order{
		BranchID: branchID, Status: orderconstants.OrderStatusPaid, Total: 50000,
	}
	order.ID = orderID
	repo.orders[orderID] = order
	uc := NewOrderFulfillmentUseCase(repo, &fakeAssignment{assigned: true}, nil)
	actor := branchActor(staffID, branchID, roleslug.Staff)

	out, err := uc.Accept(context.Background(), actor, orderID)
	if err != nil || out.Status != orderconstants.OrderStatusPreparing {
		t.Fatalf("Accept() = %+v, err = %v", out, err)
	}
	out, err = uc.Serve(context.Background(), actor, orderID)
	if err != nil || out.Status != orderconstants.OrderStatusServed {
		t.Fatalf("Serve() = %+v, err = %v", out, err)
	}
	out, err = uc.Complete(context.Background(), actor, orderID)
	if err != nil || out.Status != orderconstants.OrderStatusCompleted {
		t.Fatalf("Complete() = %+v, err = %v", out, err)
	}
}

func TestFulfillmentRejectsUnassignedStaff(t *testing.T) {
	t.Parallel()
	staffID, branchID, orderID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	order := &entities.Order{BranchID: branchID, Status: orderconstants.OrderStatusPaid}
	order.ID = orderID
	repo.orders[orderID] = order
	uc := NewOrderFulfillmentUseCase(repo, &fakeAssignment{assigned: false}, nil)

	if _, err := uc.Accept(context.Background(), branchActor(staffID, branchID, roleslug.Staff), orderID); err == nil {
		t.Fatal("Accept() error = nil, want unassigned denial")
	}
}

func TestCreateWalkInOrderHasNoAccount(t *testing.T) {
	t.Parallel()
	staffID, branchID, itemID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	menu := &fakeMenu{items: map[uuid.UUID]ports.EffectiveMenuItem{
		itemID: {ID: itemID, Name: "Latte", EffectivePrice: 45000, Available: true},
	}}
	uc := NewCreateWalkInOrderUseCase(repo, menu, &fakeAssignment{assigned: true}, fakeUoW{}, nil)

	out, err := uc.Execute(context.Background(), branchActor(staffID, branchID, roleslug.Staff), dto.CreateOrderInput{
		BranchID:      branchID,
		PaymentMethod: orderconstants.PaymentMethodCash,
		Items:         []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if out.AccountID != nil || out.ServiceMode != orderconstants.ServiceModeWalkIn {
		t.Fatalf("walk-in order = %+v", out)
	}
}
