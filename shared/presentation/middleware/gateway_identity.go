package middleware

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
)

const (
	HeaderUserID      = "X-User-Id"
	HeaderUserRoles   = "X-User-Roles"
	HeaderUserToken   = "X-User-Token"
	HeaderGatewayAuth = "X-Gateway-Auth"
)

type gatewayRoleClaim struct {
	Role     roleslug.RoleSlug `json:"role"`
	BranchID *uuid.UUID        `json:"branchId,omitempty"`
}

// GatewayIdentityMiddleware consumes the identity headers set by the edge
// gateway. It never verifies JWTs or reads Redis auth state. The shared secret
// marker authenticates the gateway; a forged header from another internal
// caller is rejected.
type GatewayIdentityMiddleware struct {
	internalToken string
}

func NewGatewayIdentityMiddleware(internalToken string) *GatewayIdentityMiddleware {
	return &GatewayIdentityMiddleware{internalToken: strings.TrimSpace(internalToken)}
}

// Handle requires gateway identity headers.
func (m *GatewayIdentityMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := m.authenticate(c, false); err != nil {
			setAuthChallenge(c, err)
			c.Error(err)
			c.Abort()
			return
		}
		c.Next()
	}
}

// OptionalHandle allows anonymous requests when no identity headers are
// present, but rejects a partial or invalid identity set.
func (m *GatewayIdentityMiddleware) OptionalHandle() gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := m.authenticate(c, true); err != nil {
			setAuthChallenge(c, err)
			c.Error(err)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (m *GatewayIdentityMiddleware) authenticate(c *gin.Context, optional bool) error {
	rawID := strings.TrimSpace(c.GetHeader(HeaderUserID))
	rawRoles := strings.TrimSpace(c.GetHeader(HeaderUserRoles))
	rawToken := strings.TrimSpace(c.GetHeader(HeaderUserToken))
	gatewayAuth := strings.TrimSpace(c.GetHeader(HeaderGatewayAuth))

	if rawID == "" && rawRoles == "" && rawToken == "" && gatewayAuth == "" {
		if optional {
			return nil
		}
		return apperror.ErrUnauthorized()
	}
	if m.internalToken == "" ||
		subtle.ConstantTimeCompare([]byte(gatewayAuth), []byte(m.internalToken)) != 1 {
		return apperror.ErrInvalidAccessToken()
	}
	if rawID == "" || rawRoles == "" {
		return apperror.ErrInvalidAccessToken()
	}

	userID, err := uuid.Parse(rawID)
	if err != nil || userID == uuid.Nil {
		return apperror.ErrInvalidAccessToken()
	}
	rolePayload, err := base64.StdEncoding.DecodeString(rawRoles)
	if err != nil {
		return apperror.ErrInvalidAccessToken()
	}
	var claims []gatewayRoleClaim
	if err := json.Unmarshal(rolePayload, &claims); err != nil || len(claims) == 0 {
		return apperror.ErrInvalidAccessToken()
	}

	roles := make([]contextutils.Role, 0, len(claims))
	for _, claim := range claims {
		if !claim.Role.IsValid() {
			return apperror.ErrInvalidAccessToken()
		}
		if claim.Role.IsBranchScoped() {
			if claim.BranchID == nil || *claim.BranchID == uuid.Nil {
				return apperror.ErrInvalidAccessToken()
			}
		} else if claim.BranchID != nil && *claim.BranchID != uuid.Nil {
			return apperror.ErrInvalidAccessToken()
		}
		roles = append(roles, contextutils.Role{Slug: claim.Role, BranchID: claim.BranchID})
	}

	contextutils.SetAuth(c, userID, "", roles, rawToken)
	return nil
}

var _ Guard = (*GatewayIdentityMiddleware)(nil)
