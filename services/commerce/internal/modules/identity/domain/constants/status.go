// Package constants holds Identity domain enums whose values are persisted in
// the identity schema and constrained by the identity_core migration.
package constants

// AccountStatus is the lifecycle status of an account.
type AccountStatus string

const (
	AccountStatusActive   AccountStatus = "ACTIVE"
	AccountStatusDisabled AccountStatus = "DISABLED"
)

// IsValid reports whether the status is one of the persisted account statuses.
func (s AccountStatus) IsValid() bool {
	switch s {
	case AccountStatusActive, AccountStatusDisabled:
		return true
	default:
		return false
	}
}

// BranchStatus is the lifecycle status of a branch.
type BranchStatus string

const (
	BranchStatusActive   BranchStatus = "ACTIVE"
	BranchStatusDisabled BranchStatus = "DISABLED"
)

// IsValid reports whether the status is one of the persisted branch statuses.
func (s BranchStatus) IsValid() bool {
	switch s {
	case BranchStatusActive, BranchStatusDisabled:
		return true
	default:
		return false
	}
}

// ChildStatus is the lifecycle status of a child profile.
type ChildStatus string

const (
	ChildStatusActive  ChildStatus = "ACTIVE"
	ChildStatusDeleted ChildStatus = "DELETED"
)

// IsValid reports whether the status is one of the persisted child statuses.
func (s ChildStatus) IsValid() bool {
	switch s {
	case ChildStatusActive, ChildStatusDeleted:
		return true
	default:
		return false
	}
}

// GuardianLinkStatus is the derived API status of a GuardianLink.
type GuardianLinkStatus string

const (
	GuardianLinkStatusActive  GuardianLinkStatus = "ACTIVE"
	GuardianLinkStatusRevoked GuardianLinkStatus = "REVOKED"
)

// InviteStatus is the persisted status of an account invite. An expired invite
// remains PENDING in the database; the API derives EXPIRED from expires_at.
type InviteStatus string

const (
	InviteStatusPending  InviteStatus = "PENDING"
	InviteStatusAccepted InviteStatus = "ACCEPTED"
	InviteStatusRevoked  InviteStatus = "REVOKED"
	InviteStatusExpired  InviteStatus = "EXPIRED"
)

// IsValid reports whether the status is one of the persisted invite statuses.
func (s InviteStatus) IsValid() bool {
	switch s {
	case InviteStatusPending, InviteStatusAccepted, InviteStatusRevoked, InviteStatusExpired:
		return true
	default:
		return false
	}
}
