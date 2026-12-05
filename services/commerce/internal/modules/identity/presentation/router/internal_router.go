package router

import (
	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

// InternalRouter exposes the gateway-only auth-state lookup. Nginx marks the
// matching location as internal; services must never call it.
type InternalRouter struct {
	authState *handler.InternalAuthStateHandler
}

func NewInternalRouter(authState *handler.InternalAuthStateHandler) *InternalRouter {
	return &InternalRouter{authState: authState}
}

func (r *InternalRouter) Register(api *gin.RouterGroup) {
	internal := api.Group("/internal")
	internal.GET("/identity/auth-state/:accountId", presentation.WrapHandler(r.authState.Get))
}
