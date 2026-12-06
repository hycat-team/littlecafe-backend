package constants

// PickupSlotStatus is the lifecycle state of a branch pickup slot.
type PickupSlotStatus string

const (
	PickupSlotStatusDraft     PickupSlotStatus = "DRAFT"
	PickupSlotStatusPublished PickupSlotStatus = "PUBLISHED"
	PickupSlotStatusArchived  PickupSlotStatus = "ARCHIVED"
)

// IsValid reports whether the status is approved.
func (s PickupSlotStatus) IsValid() bool {
	switch s {
	case PickupSlotStatusDraft, PickupSlotStatusPublished, PickupSlotStatusArchived:
		return true
	default:
		return false
	}
}

// CanPublish reports whether the slot can be published.
func (s PickupSlotStatus) CanPublish() bool {
	return s == PickupSlotStatusDraft || s == PickupSlotStatusPublished
}

// CanArchive reports whether the slot can be archived.
func (s PickupSlotStatus) CanArchive() bool {
	return s == PickupSlotStatusDraft || s == PickupSlotStatusPublished
}

// ReservationStatus is the state of a capacity hold.
type ReservationStatus string

const (
	ReservationStatusHeld      ReservationStatus = "HELD"
	ReservationStatusConfirmed ReservationStatus = "CONFIRMED"
	ReservationStatusReleased  ReservationStatus = "RELEASED"
	ReservationStatusExpired   ReservationStatus = "EXPIRED"
)

// IsActive reports whether the reservation still consumes capacity.
func (s ReservationStatus) IsActive() bool {
	return s == ReservationStatusHeld || s == ReservationStatusConfirmed
}
