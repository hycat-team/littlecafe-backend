package entities

import (
	"testing"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
)

func TestOrderIsWalkIn(t *testing.T) {
	t.Parallel()

	accountID := uuid.New()
	walkIn := &Order{ServiceMode: orderconstants.ServiceModeWalkIn}
	if !walkIn.IsWalkIn() {
		t.Fatal("walk-in order must report IsWalkIn")
	}
	if walkIn.IsWalkIn() == false || walkIn.AccountID != nil {
		t.Fatal("walk-in order must not have an account")
	}

	guardian := &Order{ServiceMode: orderconstants.ServiceModeTableService, AccountID: &accountID}
	if guardian.IsWalkIn() {
		t.Fatal("guardian order must not be walk-in")
	}

	var nilOrder *Order
	if nilOrder.IsWalkIn() {
		t.Fatal("nil order must not be walk-in")
	}
}

func TestTableNames(t *testing.T) {
	t.Parallel()
	if got := (Order{}).TableName(); got != "orders" {
		t.Fatalf("Order.TableName() = %q, want orders", got)
	}
	if got := (OrderLine{}).TableName(); got != "order_lines" {
		t.Fatalf("OrderLine.TableName() = %q, want order_lines", got)
	}
}
