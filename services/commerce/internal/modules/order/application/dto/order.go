package dto

import (
	"time"

	"github.com/google/uuid"

	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
)

// CreateOrderItemInput is one requested menu item.
type CreateOrderItemInput struct {
	MenuItemID uuid.UUID
	Quantity   int
}

// CreateOrderInput is the application input for creating an order.
type CreateOrderInput struct {
	BranchID      uuid.UUID
	AccountID     *uuid.UUID
	ServiceMode   orderconstants.ServiceMode
	PaymentMethod orderconstants.PaymentMethod
	PickupSlotID  *uuid.UUID
	Items         []CreateOrderItemInput
}

// ListOrdersInput is the application input for listing orders.
type ListOrdersInput struct {
	BranchID  *uuid.UUID
	AccountID *uuid.UUID
	Status    *orderconstants.OrderStatus
	Limit     int
	Cursor    string
}

// OrderLineOutput is the read model for one order line.
type OrderLineOutput struct {
	ID         uuid.UUID
	MenuItemID uuid.UUID
	ItemName   string
	UnitPrice  int64
	Quantity   int
	LineTotal  int64
}

// OrderOutput is the read model for an order.
type OrderOutput struct {
	ID                  uuid.UUID
	BranchID            uuid.UUID
	AccountID           *uuid.UUID
	ServiceMode         orderconstants.ServiceMode
	Status              orderconstants.OrderStatus
	Subtotal            int64
	Total               int64
	PickupSlotID        *uuid.UUID
	PickupSlotStart     *time.Time
	PickupSlotEnd       *time.Time
	PickupReservationID *uuid.UUID
	PaymentMethod       *orderconstants.PaymentMethod
	PaymentReference    *string
	PaidAt              *time.Time
	CancelledAt         *time.Time
	RefundRequestedAt   *time.Time
	RefundedAt          *time.Time
	Lines               []OrderLineOutput
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// OrderPage is one cursor page of orders.
type OrderPage struct {
	Items      []*OrderOutput
	NextCursor string
	HasMore    bool
}
