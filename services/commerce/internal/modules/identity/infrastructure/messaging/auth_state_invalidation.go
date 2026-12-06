package messaging

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	sharedusecase "github.com/hycat-team/littlecafe-backend/shared/application/usecase"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

// AuthStateInvalidator writes a local outbox command in the caller's unit of
// work. The outbox worker DELs the cache key after commit.
type AuthStateInvalidator struct {
	outbox sharedrepos.OutboxRepository
}

func NewAuthStateInvalidator(outbox sharedrepos.OutboxRepository) *AuthStateInvalidator {
	return &AuthStateInvalidator{outbox: outbox}
}

func (i *AuthStateInvalidator) Invalidate(ctx context.Context, accountID uuid.UUID) error {
	payload, err := json.Marshal(map[string]string{"accountId": accountID.String()})
	if err != nil {
		return fmt.Errorf("marshal auth state invalidation: %w", err)
	}
	record := &sharedrepos.OutboxRecord{
		Topic:   ports.AuthStateInvalidationTopic,
		Payload: sharedrepos.JSONField(payload),
		Headers: sharedrepos.JSONField(`{}`),
		Status:  sharedrepos.OutboxStatusPending,
	}
	if err := i.outbox.Create(ctx, record); err != nil {
		return fmt.Errorf("create auth state invalidation outbox: %w", err)
	}
	return nil
}

var _ ports.AuthStateInvalidator = (*AuthStateInvalidator)(nil)

// AuthStateInvalidationHandler DELs the cached auth state for an account.
type AuthStateInvalidationHandler struct {
	authState ports.AuthStateStore
}

func NewAuthStateInvalidationHandler(authState ports.AuthStateStore) *AuthStateInvalidationHandler {
	return &AuthStateInvalidationHandler{authState: authState}
}

func (h *AuthStateInvalidationHandler) Topic() string {
	return ports.AuthStateInvalidationTopic
}

func (h *AuthStateInvalidationHandler) Handle(ctx context.Context, record sharedrepos.OutboxRecord) error {
	var payload struct {
		AccountID string `json:"accountId"`
	}
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return fmt.Errorf("decode auth state invalidation payload: %w", err)
	}
	accountID, err := uuid.Parse(strings.TrimSpace(payload.AccountID))
	if err != nil {
		return fmt.Errorf("invalid auth state invalidation accountId: %w", err)
	}
	if h.authState == nil {
		return nil
	}
	if err := h.authState.Delete(ctx, accountID); err != nil {
		return fmt.Errorf("delete auth state cache: %w", err)
	}
	return nil
}

var _ sharedusecase.OutboxHandler = (*AuthStateInvalidationHandler)(nil)
