package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
)

// RolesAuthorize allows the request when at least one verified role matches.
// RBAC is additive; ownership, GuardianLink and assignment checks remain the
// responsibility of the owning use case.
func RolesAuthorize(allowed ...roleslug.RoleSlug) gin.HandlerFunc {
	return func(c *gin.Context) {
		roles, err := contextutils.GetRoles(c)
		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}

		for _, granted := range roles {
			for _, target := range allowed {
				if granted.Slug == target {
					c.Next()
					return
				}
			}
		}

		c.Error(apperror.ErrForbidden())
		c.Abort()
	}
}

// BranchAuthorize requires a branch-scoped grant for the branch carried by the
// named route parameter, falling back to the query parameter. ADMIN passes
// without a branch grant. The default parameter name is branchId.
func BranchAuthorize(param ...string) gin.HandlerFunc {
	name := "branchId"
	if len(param) > 0 && strings.TrimSpace(param[0]) != "" {
		name = strings.TrimSpace(param[0])
	}

	return func(c *gin.Context) {
		rawBranchID := strings.TrimSpace(c.Param(name))
		if rawBranchID == "" {
			rawBranchID = strings.TrimSpace(c.Query(name))
		}
		if rawBranchID == "" {
			c.Error(apperror.NewBadRequest(i18n.ValidationParamMissing, name))
			c.Abort()
			return
		}

		branchID, err := uuid.Parse(rawBranchID)
		if err != nil {
			c.Error(apperror.NewBadRequest(i18n.ValidationParamInvalid, name))
			c.Abort()
			return
		}

		if err := SetBranchScope(c, branchID); err != nil {
			c.Error(err)
			c.Abort()
			return
		}
		c.Next()
	}
}

// SetBranchScope validates branchID against the authenticated roles and stores
// it as the branch scope for the current request. Body-based branch operations
// call this after parsing their payload.
func SetBranchScope(c *gin.Context, branchID uuid.UUID) error {
	roles, err := contextutils.GetRoles(c)
	if err != nil {
		return err
	}
	if contextutils.HasRole(roles, roleslug.Admin) {
		contextutils.SetBranchId(c, branchID)
		return nil
	}
	if !contextutils.HasBranchRole(roles, branchID) {
		return apperror.ErrForbidden()
	}
	contextutils.SetBranchId(c, branchID)
	return nil
}
