package usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/ports"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
)

func TestCreateOrderWritesAudit(t *testing.T) {
	t.Parallel()
	accountID, branchID, itemID := uuid.New(), uuid.New(), uuid.New()
	repo := newFakeOrderRepo()
	menu := &fakeMenu{items: map[uuid.UUID]ports.EffectiveMenuItem{
		itemID: {ID: itemID, Name: "Latte", EffectivePrice: 45000, Available: true},
	}}
	recorder := &fakeAudit{}
	uc := NewCreateOrderUseCase(repo, menu, fakeUoW{}, recorder)

	out, err := uc.Execute(context.Background(), guardianActor(accountID), dto.CreateOrderInput{
		BranchID: branchID, ServiceMode: orderconstants.ServiceModeTableService,
		PaymentMethod: orderconstants.PaymentMethodCash,
		Items:         []dto.CreateOrderItemInput{{MenuItemID: itemID, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(recorder.entries) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(recorder.entries))
	}
	entry := recorder.entries[0]
	if entry.Action != "order.created" || entry.TargetID != out.ID.String() || entry.ActorID != accountID.String() {
		t.Fatalf("audit entry = %+v", entry)
	}
}
