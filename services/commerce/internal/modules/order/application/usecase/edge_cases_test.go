package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestCreateOrderValidation(t *testing.T) {
	t.Parallel()

	repo := newFakeOrderRepo()
	menu := &fakeMenu{items: map[uuid.UUID]ports.EffectiveMenuItem{}}
	uc := NewCreateOrderUseCase(repo, menu, fakeUoW{}, nil)
	actor := guardianActor(uuid.New())
	itemID := uuid.New()

	cases := []struct {
		name  string
		input dto.CreateOrderInput
	}{
		{"missing branch", dto.CreateOrderInput{ServiceMode: orderconstants.ServiceModeTableService, PaymentMethod: orderconstants.PaymentMethodCash, Items: []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}}}},
		{"invalid mode", dto.CreateOrderInput{BranchID: uuid.New(), ServiceMode: "BAD", PaymentMethod: orderconstants.PaymentMethodCash, Items: []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}}}},
		{"walk-in mode", dto.CreateOrderInput{BranchID: uuid.New(), ServiceMode: orderconstants.ServiceModeWalkIn, PaymentMethod: orderconstants.PaymentMethodCash, Items: []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}}}},
		{"invalid payment", dto.CreateOrderInput{BranchID: uuid.New(), ServiceMode: orderconstants.ServiceModeTableService, PaymentMethod: "BAD", Items: []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}}}},
		{"no items", dto.CreateOrderInput{BranchID: uuid.New(), ServiceMode: orderconstants.ServiceModeTableService, PaymentMethod: orderconstants.PaymentMethodCash}},
		{"preorder without slot", dto.CreateOrderInput{BranchID: uuid.New(), ServiceMode: orderconstants.ServiceModePreOrder, PaymentMethod: orderconstants.PaymentMethodWallet, Items: []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}}}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := uc.Execute(context.Background(), actor, tc.input); err == nil {
				t.Fatal("Execute() error = nil, want validation error")
			}
		})
	}
}

func TestCreateOrderMenuError(t *testing.T) {
	t.Parallel()

	menu := &fakeMenu{getErr: errors.New("menu down")}
	uc := NewCreateOrderUseCase(newFakeOrderRepo(), menu, fakeUoW{}, nil)
	_, err := uc.Execute(context.Background(), guardianActor(uuid.New()), dto.CreateOrderInput{
		BranchID: uuid.New(), ServiceMode: orderconstants.ServiceModeTableService,
		PaymentMethod: orderconstants.PaymentMethodCash,
		Items:         []dto.CreateOrderItemInput{{MenuItemID: uuid.New(), Quantity: 1}},
	})
	if err == nil {
		t.Fatal("Execute() error = nil, want menu error")
	}
}

func TestCancelOrderErrors(t *testing.T) {
	t.Parallel()

	accountID, orderID := uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	uc := NewCancelOrderUseCase(repo, &fakeRefund{}, &fakeMenu{}, nil)

	if _, err := uc.Execute(context.Background(), guardianActor(accountID), orderID); err == nil {
		t.Fatal("missing order: error = nil")
	}

	otherID := uuid.New()
	order := &entities.Order{AccountID: &otherID, Status: orderconstants.OrderStatusPaid}
	order.ID = orderID
	repo.orders[orderID] = order
	if _, err := uc.Execute(context.Background(), guardianActor(accountID), orderID); err == nil {
		t.Fatal("foreign order: error = nil")
	}

	refundErr := &fakeRefund{err: errors.New("refund down")}
	order.AccountID = &accountID
	uc = NewCancelOrderUseCase(repo, refundErr, &fakeMenu{}, nil)
	if _, err := uc.Execute(context.Background(), guardianActor(accountID), orderID); err == nil {
		t.Fatal("refund failure: error = nil")
	}
	if order.Status != orderconstants.OrderStatusPaid {
		t.Fatalf("order status = %s, want PAID after refund failure", order.Status)
	}
}

func TestConfirmPaymentValidation(t *testing.T) {
	t.Parallel()

	uc := NewConfirmPaymentUseCase(newFakeOrderRepo(), nil)
	if _, err := uc.Execute(context.Background(), uuid.New(), ports.PaymentResult{Reference: "", Method: orderconstants.PaymentMethodCash}); err == nil {
		t.Fatal("empty reference: error = nil")
	}
	if _, err := uc.Execute(context.Background(), uuid.New(), ports.PaymentResult{Reference: "ref", Method: "BAD", PaidAt: time.Now()}); err == nil {
		t.Fatal("invalid method: error = nil")
	}
}

func TestListOrdersValidation(t *testing.T) {
	t.Parallel()

	uc := NewListOrdersUseCase(newFakeOrderRepo())
	status := orderconstants.OrderStatus("BAD")
	if _, err := uc.Execute(context.Background(), guardianActor(uuid.New()), dto.ListOrdersInput{Status: &status}); err == nil {
		t.Fatal("invalid status: error = nil")
	}
	if _, err := uc.Execute(context.Background(), guardianActor(uuid.New()), dto.ListOrdersInput{Cursor: "!!!"}); err == nil {
		t.Fatal("invalid cursor: error = nil")
	}
	if _, err := uc.Execute(context.Background(), dto.Actor{AccountID: uuid.New()}, dto.ListOrdersInput{}); err == nil {
		t.Fatal("no role: error = nil")
	}
}

func TestFulfillmentErrors(t *testing.T) {
	t.Parallel()

	staffID, branchID, orderID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	order := &entities.Order{BranchID: branchID, Status: orderconstants.OrderStatusPaid}
	order.ID = orderID
	repo.orders[orderID] = order

	uc := NewOrderFulfillmentUseCase(repo, &fakeAssignment{assigned: true}, nil)
	if _, err := uc.Serve(context.Background(), branchActor(staffID, branchID, roleslug.Staff), orderID); err == nil {
		t.Fatal("serve before preparing: error = nil")
	}

	uc = NewOrderFulfillmentUseCase(repo, &fakeAssignment{err: errors.New("assignment down")}, nil)
	if _, err := uc.Accept(context.Background(), branchActor(staffID, branchID, roleslug.Staff), orderID); err == nil {
		t.Fatal("assignment error: error = nil")
	}
}

func TestWalkInRequiresAssignment(t *testing.T) {
	t.Parallel()

	uc := NewCreateWalkInOrderUseCase(newFakeOrderRepo(), &fakeMenu{}, &fakeAssignment{assigned: false}, fakeUoW{}, nil)
	_, err := uc.Execute(context.Background(), branchActor(uuid.New(), uuid.New(), roleslug.Staff), dto.CreateOrderInput{
		BranchID:      uuid.New(),
		PaymentMethod: orderconstants.PaymentMethodCash,
		Items:         []dto.CreateOrderItemInput{{MenuItemID: uuid.New(), Quantity: 1}},
	})
	if err == nil {
		t.Fatal("Execute() error = nil, want unassigned denial")
	}
}
