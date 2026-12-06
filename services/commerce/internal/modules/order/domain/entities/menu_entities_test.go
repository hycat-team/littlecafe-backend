package entities

import "testing"

func TestMenuTableNames(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		(MenuItem{}).TableName():              "menu_items",
		(BranchMenuOverride{}).TableName():    "branch_menu_overrides",
		(PickupSlot{}).TableName():            "pickup_slots",
		(PickupSlotReservation{}).TableName(): "pickup_slot_reservations",
	}
	for got, want := range cases {
		if got != want {
			t.Fatalf("TableName() = %q, want %q", got, want)
		}
	}
}
