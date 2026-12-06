package usecase

import (
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

// Actor is the authenticated account and its verified roles for one request.
// Branch scope is resolved from active grants when a use case needs it.
type Actor struct {
	AccountID uuid.UUID
	Roles     []roleslug.RoleSlug
}

// Has reports whether the actor holds role.
func (a Actor) Has(role roleslug.RoleSlug) bool {
	for _, granted := range a.Roles {
		if granted == role {
			return true
		}
	}
	return false
}
