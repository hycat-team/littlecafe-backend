package mapper

import (
	"testing"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/entities"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

func TestToOrderOutput(t *testing.T) {
	t.Parallel()

	accountID := uuid.New()
	orderID := uuid.New()
	order := &entities.Order{
		BranchID:    uuid.New(),
		AccountID:   &accountID,
		ServiceMode: orderconstants.ServiceModeTableService,
		Status:      orderconstants.OrderStatusPaid,
		Subtotal:    45000,
		Total:       45000,
		Lines: []entities.OrderLine{{
			BaseEntity:        sharedentities.BaseEntity{ID: uuid.New()},
			MenuItemID:        uuid.New(),
			ItemNameSnapshot:  "Latte",
			UnitPriceSnapshot: 45000,
			Quantity:          1,
			LineTotal:         45000,
		}},
	}
	order.ID = orderID

	out := ToOrderOutput(order)
	if out == nil || out.ID != orderID || out.Total != 45000 || len(out.Lines) != 1 {
		t.Fatalf("ToOrderOutput() = %+v", out)
	}
	if out.Lines[0].ItemName != "Latte" || out.Lines[0].LineTotal != 45000 {
		t.Fatalf("line = %+v", out.Lines[0])
	}
	if got := ToOrderOutput(nil); got != nil {
		t.Fatalf("ToOrderOutput(nil) = %+v, want nil", got)
	}
	if got := ToOrderOutputs(nil); len(got) != 0 {
		t.Fatalf("ToOrderOutputs(nil) = %+v, want empty", got)
	}
}
