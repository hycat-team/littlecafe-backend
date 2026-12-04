package constants

// OrderStatus is the business lifecycle state of an order.
type OrderStatus string

const (
	OrderStatusPendingPayment OrderStatus = "PENDING_PAYMENT"
	OrderStatusPaid           OrderStatus = "PAID"
	OrderStatusPreparing      OrderStatus = "PREPARING"
	OrderStatusServed         OrderStatus = "SERVED"
	OrderStatusCompleted      OrderStatus = "COMPLETED"
	OrderStatusCancelled      OrderStatus = "CANCELLED"
	OrderStatusRefunded       OrderStatus = "REFUNDED"
)

// IsValid reports whether the status is one of the approved order states.
func (s OrderStatus) IsValid() bool {
	switch s {
	case OrderStatusPendingPayment, OrderStatusPaid, OrderStatusPreparing,
		OrderStatusServed, OrderStatusCompleted, OrderStatusCancelled, OrderStatusRefunded:
		return true
	default:
		return false
	}
}

// CanCancel reports whether cancellation is allowed in the current state.
// Cancellation after preparation starts is intentionally not decided yet.
func (s OrderStatus) CanCancel() bool {
	return s == OrderStatusPendingPayment || s == OrderStatusPaid
}

// CanPrepare reports whether Staff may accept the order for preparation.
func (s OrderStatus) CanPrepare() bool { return s == OrderStatusPaid }

// CanServe reports whether Staff may mark the order served.
func (s OrderStatus) CanServe() bool { return s == OrderStatusPreparing }

// CanComplete reports whether Staff may complete the order.
func (s OrderStatus) CanComplete() bool { return s == OrderStatusServed }

// IsTerminal reports whether no further fulfillment transition is allowed.
func (s OrderStatus) IsTerminal() bool {
	return s == OrderStatusCompleted || s == OrderStatusCancelled || s == OrderStatusRefunded
}
