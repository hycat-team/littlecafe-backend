package contextutils

import (
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Role is one verified role grant stored on the request context. BranchID is
// set only for STAFF and MANAGER grants.
type Role struct {
	Slug     roleslug.RoleSlug
	BranchID *uuid.UUID
}

// SetAuth stores the verified authentication state on the Gin context. The auth
// middleware is the only writer; handlers read through the Get* helpers.
func SetAuth(c *gin.Context, userID uuid.UUID, email string, roles []Role, branchID uuid.UUID, accessToken string) {
	roleCopy := make([]Role, len(roles))
	copy(roleCopy, roles)

	c.Set(CtxUserId, userID)
	c.Set(CtxEmail, email)
	c.Set(CtxRoles, roleCopy)
	c.Set(CtxBranchId, branchID)
	c.Set(CtxAccessToken, accessToken)
}

// GetUserId returns the authenticated user id stored on the context.
func GetUserId(c *gin.Context) (uuid.UUID, error) {
	val, exists := c.Get(CtxUserId)
	if !exists {
		return uuid.Nil, apperror.ErrUnauthorized()
	}

	uid, ok := val.(uuid.UUID)
	if !ok {
		strVal, ok := val.(string)
		if !ok {
			return uuid.Nil, apperror.ErrUnauthorized()
		}
		parsed, err := uuid.Parse(strVal)
		if err != nil {
			return uuid.Nil, apperror.ErrUnauthorized()
		}
		return parsed, nil
	}

	return uid, nil
}

// GetUserIdOptional returns uuid.Nil when no authenticated user is present.
func GetUserIdOptional(c *gin.Context) uuid.UUID {
	val, exists := c.Get(CtxUserId)
	if !exists {
		return uuid.Nil
	}
	switch v := val.(type) {
	case uuid.UUID:
		return v
	case string:
		parsed, err := uuid.Parse(v)
		if err != nil {
			return uuid.Nil
		}
		return parsed
	default:
		return uuid.Nil
	}
}

// GetEmail returns the verified email stored on the context.
func GetEmail(c *gin.Context) (string, error) {
	val, exists := c.Get(CtxEmail)
	if !exists {
		return "", apperror.ErrUnauthorized()
	}

	email, ok := val.(string)
	if !ok {
		return "", apperror.ErrUnauthorized()
	}

	return email, nil
}

// GetRoles returns a copy of the verified role grants stored on the context.
func GetRoles(c *gin.Context) ([]Role, error) {
	val, exists := c.Get(CtxRoles)
	if !exists {
		return nil, apperror.ErrUnauthorized()
	}

	roles, ok := val.([]Role)
	if !ok {
		return nil, apperror.ErrUnauthorized()
	}

	result := make([]Role, len(roles))
	copy(result, roles)
	return result, nil
}

// GetBranchId returns the active branch scope stored on the context. The value
// is uuid.Nil when the account has no branch-scoped grant.
func GetBranchId(c *gin.Context) (uuid.UUID, error) {
	val, exists := c.Get(CtxBranchId)
	if !exists {
		return uuid.Nil, apperror.ErrUnauthorized()
	}

	switch v := val.(type) {
	case uuid.UUID:
		return v, nil
	case *uuid.UUID:
		if v == nil {
			return uuid.Nil, nil
		}
		return *v, nil
	case string:
		parsed, err := uuid.Parse(v)
		if err != nil {
			return uuid.Nil, apperror.ErrUnauthorized()
		}
		return parsed, nil
	default:
		return uuid.Nil, apperror.ErrUnauthorized()
	}
}

// GetBranchIdOptional returns uuid.Nil when no branch scope is stored.
func GetBranchIdOptional(c *gin.Context) uuid.UUID {
	branchID, err := GetBranchId(c)
	if err != nil {
		return uuid.Nil
	}
	return branchID
}

// GetAccessToken returns the raw access token stored on the context.
func GetAccessToken(c *gin.Context) (string, error) {
	val, exists := c.Get(CtxAccessToken)
	if !exists {
		return "", apperror.ErrUnauthorized()
	}

	token, ok := val.(string)
	if !ok {
		return "", apperror.ErrUnauthorized()
	}

	return token, nil
}

// HasRole reports whether the roles contain the target role.
func HasRole(roles []Role, target roleslug.RoleSlug) bool {
	for _, role := range roles {
		if role.Slug == target {
			return true
		}
	}
	return false
}

// HasBranchRole reports whether the roles contain a branch-scoped grant for the
// target branch.
func HasBranchRole(roles []Role, branchID uuid.UUID) bool {
	if branchID == uuid.Nil {
		return false
	}
	for _, role := range roles {
		if !role.Slug.IsBranchScoped() || role.BranchID == nil {
			continue
		}
		if *role.BranchID == branchID {
			return true
		}
	}
	return false
}
