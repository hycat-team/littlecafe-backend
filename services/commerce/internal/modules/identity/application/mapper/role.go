package mapper

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/jwtutils"
)

// RoleClaimsFromGrants maps the active account grants to the JWT role claim
// shape. Revoked history is ignored defensively; callers normally pass the
// result of ListActiveByAccount.
func RoleClaimsFromGrants(grants []*entities.RoleGrant) []jwtutils.RoleClaim {
	claims := make([]jwtutils.RoleClaim, 0, len(grants))
	for _, grant := range grants {
		if grant == nil || !grant.IsActive() {
			continue
		}
		claims = append(claims, jwtutils.RoleClaim{
			Role:     grant.RoleSlug,
			BranchID: grant.BranchID,
		})
	}
	return claims
}
