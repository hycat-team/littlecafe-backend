package constants

// OverrideStatus is the approval state of a branch price override.
type OverrideStatus string

const (
	OverrideStatusProposed   OverrideStatus = "PROPOSED"
	OverrideStatusApproved   OverrideStatus = "APPROVED"
	OverrideStatusRejected   OverrideStatus = "REJECTED"
	OverrideStatusSuperseded OverrideStatus = "SUPERSEDED"
)

// IsValid reports whether the status is approved.
func (s OverrideStatus) IsValid() bool {
	switch s {
	case OverrideStatusProposed, OverrideStatusApproved, OverrideStatusRejected, OverrideStatusSuperseded:
		return true
	default:
		return false
	}
}

// CanApprove reports whether the override is waiting for approval.
func (s OverrideStatus) CanApprove() bool { return s == OverrideStatusProposed }

// CanReject reports whether the override can be rejected.
func (s OverrideStatus) CanReject() bool {
	return s == OverrideStatusProposed || s == OverrideStatusApproved
}
