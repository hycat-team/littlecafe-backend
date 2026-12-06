package constants

import "testing"

func TestMenuStatusTransitions(t *testing.T) {
	t.Parallel()
	if !MenuItemStatusDraft.CanPublish() || !MenuItemStatusPublished.CanPublish() {
		t.Fatal("draft/published must be publishable")
	}
	if MenuItemStatusArchived.CanPublish() || MenuItemStatusArchived.CanArchive() {
		t.Fatal("archived must be terminal")
	}
	if !MenuItemStatusPublished.CanUnpublish() || MenuItemStatusDraft.CanUnpublish() {
		t.Fatal("unpublish mismatch")
	}
	if !OverrideStatusProposed.CanApprove() || !OverrideStatusProposed.CanReject() {
		t.Fatal("proposed override must be approvable/rejectable")
	}
	if !PickupSlotStatusDraft.CanPublish() || PickupSlotStatusArchived.CanArchive() {
		t.Fatal("slot status transition mismatch")
	}
	if !ReservationStatusHeld.IsActive() || !ReservationStatusConfirmed.IsActive() {
		t.Fatal("held/confirmed must be active")
	}
	if ReservationStatusReleased.IsActive() || ReservationStatusExpired.IsActive() {
		t.Fatal("released/expired must not be active")
	}
}

func TestStatusValidity(t *testing.T) {
	t.Parallel()
	if !MenuItemStatusDraft.IsValid() || MenuItemStatus("BAD").IsValid() {
		t.Fatal("menu item status validity mismatch")
	}
	if !OverrideStatusProposed.IsValid() || OverrideStatus("BAD").IsValid() {
		t.Fatal("override status validity mismatch")
	}
	if !PickupSlotStatusPublished.IsValid() || PickupSlotStatus("BAD").IsValid() {
		t.Fatal("pickup slot status validity mismatch")
	}
}
