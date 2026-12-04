package dto

import (
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// RoleGrant is one active role grant of the actor.
type RoleGrant struct {
	Role     roleslug.RoleSlug
	BranchID *uuid.UUID
}

// Actor is the authenticated caller passed from presentation to use cases.
type Actor struct {
	AccountID uuid.UUID
	Grants    []RoleGrant
}

// HasRole reports whether the actor holds role at any scope.
func (a Actor) HasRole(role roleslug.RoleSlug) bool {
	for _, grant := range a.Grants {
		if grant.Role == role {
			return true
		}
	}
	return false
}

// HasBranchRole reports whether the actor holds role at the exact branch.
func (a Actor) HasBranchRole(role roleslug.RoleSlug, branchID uuid.UUID) bool {
	for _, grant := range a.Grants {
		if grant.Role == role && grant.BranchID != nil && *grant.BranchID == branchID {
			return true
		}
	}
	return false
}

// BranchIDs returns the distinct branch ids granted to the actor.
func (a Actor) BranchIDs() []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(a.Grants))
	out := make([]uuid.UUID, 0, len(a.Grants))
	for _, grant := range a.Grants {
		if grant.BranchID == nil {
			continue
		}
		if _, ok := seen[*grant.BranchID]; ok {
			continue
		}
		seen[*grant.BranchID] = struct{}{}
		out = append(out, *grant.BranchID)
	}
	return out
}
