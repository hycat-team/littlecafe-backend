package constants

// ServiceMode is how the customer receives the drink order.
type ServiceMode string

const (
	ServiceModeTableService      ServiceMode = "TABLE_SERVICE"
	ServiceModeCounterCollection ServiceMode = "COUNTER_COLLECTION"
	ServiceModePreOrder          ServiceMode = "PRE_ORDER"
	ServiceModeWalkIn            ServiceMode = "WALK_IN"
)

// IsValid reports whether the service mode is approved.
func (m ServiceMode) IsValid() bool {
	switch m {
	case ServiceModeTableService, ServiceModeCounterCollection, ServiceModePreOrder, ServiceModeWalkIn:
		return true
	default:
		return false
	}
}

// RequiresPickupSlot reports whether a pickup window is mandatory.
func (m ServiceMode) RequiresPickupSlot() bool { return m == ServiceModePreOrder }

// IsWalkIn reports whether the order is a staff-created walk-in order.
func (m ServiceMode) IsWalkIn() bool { return m == ServiceModeWalkIn }
