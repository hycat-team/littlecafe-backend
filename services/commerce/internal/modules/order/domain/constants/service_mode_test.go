package constants

import "testing"

func TestServiceMode(t *testing.T) {
	t.Parallel()

	if !ServiceModePreOrder.RequiresPickupSlot() {
		t.Fatal("pre-order must require a pickup slot")
	}
	if ServiceModeTableService.RequiresPickupSlot() {
		t.Fatal("table service must not require a pickup slot")
	}
	if !ServiceModeWalkIn.IsWalkIn() {
		t.Fatal("walk-in must report IsWalkIn")
	}
	if ServiceModeTableService.IsWalkIn() {
		t.Fatal("table service must not be walk-in")
	}
	if !ServiceModeWalkIn.IsValid() || ServiceMode("UNKNOWN").IsValid() {
		t.Fatal("service mode validity mismatch")
	}
}

func TestPaymentMethod(t *testing.T) {
	t.Parallel()

	for _, method := range []PaymentMethod{PaymentMethodWallet, PaymentMethodDirectQR, PaymentMethodCash} {
		if !method.IsValid() {
			t.Fatalf("%s should be valid", method)
		}
	}
	if PaymentMethod("UNKNOWN").IsValid() {
		t.Fatal("unknown payment method must be invalid")
	}
}
