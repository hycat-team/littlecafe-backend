package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
)

func TestCreateOrderSnapshotsPrice(t *testing.T) {
	t.Parallel()
	branchID, accountID, itemID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	menu := &fakeMenu{items: map[uuid.UUID]ports.MenuItem{
		itemID: {ID: itemID, Name: "Latte", UnitPrice: 45000, Available: true},
	}}
	uc := NewCreateOrderUseCase(repo, menu, fakeUoW{}, nil)

	out, err := uc.Execute(context.Background(), guardianActor(accountID), dto.CreateOrderInput{
		BranchID:      branchID,
		ServiceMode:   orderconstants.ServiceModeTableService,
		PaymentMethod: orderconstants.PaymentMethodCash,
		Items:         []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if out.Status != orderconstants.OrderStatusPendingPayment {
		t.Fatalf("status = %s, want PENDING_PAYMENT", out.Status)
	}
	if out.Total != 90000 || out.Subtotal != 90000 {
		t.Fatalf("total = %d, subtotal = %d, want 90000", out.Total, out.Subtotal)
	}
	if len(out.Lines) != 1 || out.Lines[0].UnitPrice != 45000 || out.Lines[0].Quantity != 2 {
		t.Fatalf("line snapshot = %+v", out.Lines)
	}
	if len(repo.orders) != 1 {
		t.Fatalf("stored orders = %d, want 1", len(repo.orders))
	}
}

func TestCreateOrderRequiresGuardian(t *testing.T) {
	t.Parallel()
	repo := newFakeOrderRepo()
	uc := NewCreateOrderUseCase(repo, &fakeMenu{}, fakeUoW{}, nil)

	_, err := uc.Execute(context.Background(), dto.Actor{AccountID: uuid.New()}, dto.CreateOrderInput{
		BranchID: uuid.New(), ServiceMode: orderconstants.ServiceModeTableService,
		PaymentMethod: orderconstants.PaymentMethodCash,
		Items:         []dto.CreateOrderItemInput{{MenuItemID: uuid.New(), Quantity: 1}},
	})
	if err == nil {
		t.Fatal("Execute() error = nil, want forbidden")
	}
}

func TestCreateOrderRejectsUnavailableItem(t *testing.T) {
	t.Parallel()
	itemID := uuid.New()
	repo := newFakeOrderRepo()
	menu := &fakeMenu{items: map[uuid.UUID]ports.MenuItem{
		itemID: {ID: itemID, Name: "Latte", UnitPrice: 45000, Available: false},
	}}
	uc := NewCreateOrderUseCase(repo, menu, fakeUoW{}, nil)

	_, err := uc.Execute(context.Background(), guardianActor(uuid.New()), dto.CreateOrderInput{
		BranchID: uuid.New(), ServiceMode: orderconstants.ServiceModeTableService,
		PaymentMethod: orderconstants.PaymentMethodCash,
		Items:         []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}},
	})
	if err == nil {
		t.Fatal("Execute() error = nil, want unavailable item error")
	}
}

func TestCreateOrderValidatesPickupSlot(t *testing.T) {
	t.Parallel()
	itemID := uuid.New()
	repo := newFakeOrderRepo()
	menu := &fakeMenu{
		items:       map[uuid.UUID]ports.MenuItem{itemID: {ID: itemID, Name: "Latte", UnitPrice: 45000, Available: true}},
		validateErr: context.Canceled,
	}
	uc := NewCreateOrderUseCase(repo, menu, fakeUoW{}, nil)
	start := time.Now().Add(time.Hour)
	end := start.Add(30 * time.Minute)

	_, err := uc.Execute(context.Background(), guardianActor(uuid.New()), dto.CreateOrderInput{
		BranchID: uuid.New(), ServiceMode: orderconstants.ServiceModePreOrder,
		PaymentMethod:   orderconstants.PaymentMethodWallet,
		PickupSlotStart: &start, PickupSlotEnd: &end,
		Items: []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}},
	})
	if err == nil {
		t.Fatal("Execute() error = nil, want pickup-slot error")
	}
}
