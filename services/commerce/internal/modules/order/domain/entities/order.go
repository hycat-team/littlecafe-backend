package entities

import (
	"time"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// Order is a drink order owned by the Commerce/Order module.
//
// AccountID is nil for walk-in orders. Payment/refund are owned by the payment
// feature; this entity only keeps the reference and timestamps needed for the
// order lifecycle.
type Order struct {
	sharedentities.AuditableEntity

	BranchID    uuid.UUID                  `gorm:"type:uuid;not null;index"`
	AccountID   *uuid.UUID                 `gorm:"type:uuid;index"`
	ServiceMode orderconstants.ServiceMode `gorm:"type:varchar(32);not null"`
	Status      orderconstants.OrderStatus `gorm:"type:varchar(32);not null;index"`

	Subtotal int64 `gorm:"not null;default:0"`
	Total    int64 `gorm:"not null;default:0"`

	PickupSlotID        *uuid.UUID `gorm:"type:uuid;index"`
	PickupSlotStart     *time.Time `gorm:"type:timestamp with time zone"`
	PickupSlotEnd       *time.Time `gorm:"type:timestamp with time zone"`
	PickupReservationID *uuid.UUID `gorm:"type:uuid;index"`

	PaymentMethod    *orderconstants.PaymentMethod `gorm:"type:varchar(16)"`
	PaymentReference *string                       `gorm:"type:varchar(128)"`
	PaidAt           *time.Time                    `gorm:"type:timestamp with time zone"`

	CancelledAt       *time.Time `gorm:"type:timestamp with time zone"`
	RefundRequestedAt *time.Time `gorm:"type:timestamp with time zone"`
	RefundedAt        *time.Time `gorm:"type:timestamp with time zone"`

	Lines []OrderLine `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE"`
}

// TableName fixes the table name for GORM.
func (Order) TableName() string { return "orders" }

// IsWalkIn reports whether this order has no account owner.
func (o *Order) IsWalkIn() bool {
	return o != nil && o.ServiceMode.IsWalkIn()
}

// OrderLine is a priced snapshot of one menu item in an order.
type OrderLine struct {
	sharedentities.BaseEntity

	OrderID           uuid.UUID `gorm:"type:uuid;not null;index"`
	MenuItemID        uuid.UUID `gorm:"type:uuid;not null"`
	ItemNameSnapshot  string    `gorm:"type:varchar(255);not null"`
	UnitPriceSnapshot int64     `gorm:"not null"`
	Quantity          int       `gorm:"not null"`
	LineTotal         int64     `gorm:"not null"`
}

// TableName fixes the table name for GORM.
func (OrderLine) TableName() string { return "order_lines" }
