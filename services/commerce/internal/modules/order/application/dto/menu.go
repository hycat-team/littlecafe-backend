package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
)

// MenuItemOutput is the admin read model for a menu item.
type MenuItemOutput struct {
	ID          uuid.UUID
	Name        string
	Price       int64
	Status      constants.MenuItemStatus
	Available   bool
	PublishedAt *time.Time
	ArchivedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// EffectiveMenuItemOutput is the public read model with effective price.
type EffectiveMenuItemOutput struct {
	MenuItemID     uuid.UUID
	Name           string
	EffectivePrice int64
	PriceSource    string
	Available      bool
}

// MenuPage is one cursor page of effective menu items.
type MenuPage struct {
	Items      []*EffectiveMenuItemOutput
	NextCursor string
	HasMore    bool
}

// MenuItemPage is one cursor page of admin menu items.
type MenuItemPage struct {
	Items      []*MenuItemOutput
	NextCursor string
	HasMore    bool
}

// OverrideOutput is the read model for a branch price override.
type OverrideOutput struct {
	ID           uuid.UUID
	MenuItemID   uuid.UUID
	BranchID     uuid.UUID
	Price        int64
	EffectiveAt  time.Time
	Status       constants.OverrideStatus
	ProposedBy   uuid.UUID
	ApprovedBy   *uuid.UUID
	ApprovedAt   *time.Time
	SupersededAt *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// OverridePage is one cursor page of overrides.
type OverridePage struct {
	Items      []*OverrideOutput
	NextCursor string
	HasMore    bool
}

// PickupSlotOutput is the read model for a pickup slot.
type PickupSlotOutput struct {
	ID        uuid.UUID
	BranchID  uuid.UUID
	StartAt   time.Time
	EndAt     time.Time
	Capacity  int
	Reserved  int
	Available int
	Status    constants.PickupSlotStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// PickupSlotPage is one cursor page of pickup slots.
type PickupSlotPage struct {
	Items      []*PickupSlotOutput
	NextCursor string
	HasMore    bool
}

// ListMenuInput is the public menu query.
type ListMenuInput struct {
	BranchID uuid.UUID
	Limit    int
	Cursor   string
}

// ListMenuItemsInput is the admin menu item query.
type ListMenuItemsInput struct {
	Status *constants.MenuItemStatus
	Limit  int
	Cursor string
}

// CreateMenuItemInput is the admin create input.
type CreateMenuItemInput struct {
	Name      string
	Price     int64
	Available *bool
}

// UpdateMenuItemInput is the admin update input.
type UpdateMenuItemInput struct {
	Name      *string
	Price     *int64
	Available *bool
}

// ProposeOverrideInput is the Manager override input.
type ProposeOverrideInput struct {
	MenuItemID  uuid.UUID
	BranchID    uuid.UUID
	Price       int64
	EffectiveAt time.Time
}

// CreatePickupSlotInput is the slot create input.
type CreatePickupSlotInput struct {
	BranchID uuid.UUID
	StartAt  time.Time
	EndAt    time.Time
	Capacity int
}

// UpdatePickupSlotInput is the slot update input.
type UpdatePickupSlotInput struct {
	StartAt  *time.Time
	EndAt    *time.Time
	Capacity *int
}

// ListPickupSlotsInput is the public slot query.
type ListPickupSlotsInput struct {
	BranchID uuid.UUID
	From     *time.Time
	To       *time.Time
	Limit    int
}

// ReservePickupSlotInput is the internal reserve request.
type ReservePickupSlotInput struct {
	SlotID  uuid.UUID
	OrderID uuid.UUID
	TTL     time.Duration
}

// ReleasePickupSlotInput is the internal release request.
type ReleasePickupSlotInput struct {
	OrderID uuid.UUID
}

// ReservationOutput is the internal reservation read model.
type ReservationOutput struct {
	ID        uuid.UUID
	SlotID    uuid.UUID
	OrderID   uuid.UUID
	Status    constants.ReservationStatus
	ExpiresAt time.Time
}
