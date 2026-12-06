package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	identitysecurity "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/infrastructure/security"
)

// AuthStateProvider is the internal gateway read slice.
type AuthStateProvider interface {
	Load(ctx context.Context, accountID uuid.UUID) (*ports.AuthState, error)
}

// InternalAuthStateHandler serves the gateway cache-miss lookup. It is not a
// public contract and must stay behind the internal Nginx location.
type InternalAuthStateHandler struct {
	provider AuthStateProvider
}

func NewInternalAuthStateHandler(provider AuthStateProvider) *InternalAuthStateHandler {
	return &InternalAuthStateHandler{provider: provider}
}

func (h *InternalAuthStateHandler) Get(c *gin.Context) error {
	raw := strings.TrimSpace(c.Param("accountId"))
	accountID, err := uuid.Parse(raw)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "accountId must be a UUID"})
		return nil
	}

	state, err := h.provider.Load(c.Request.Context(), accountID)
	if err != nil {
		if errors.Is(err, identitysecurity.ErrAccountNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
			return nil
		}
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "auth state unavailable"})
		return nil
	}
	c.JSON(http.StatusOK, gin.H{
		"accountId": accountID.String(),
		"ver":       state.Version,
		"version":   state.Version,
		"status":    state.Status,
	})
	return nil
}
