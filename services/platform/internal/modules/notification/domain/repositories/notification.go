// Package repositories defines the Notification domain persistence contracts.
// The interfaces are transport- and ORM-agnostic; GORM implementations live in
// infrastructure/persistence.
package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
)

// NotificationFilter narrows a notification list. An empty Status matches every
// status; a nil CreatedAfter/CreatedBefore leaves that bound open.
type NotificationFilter struct {
	Status        constants.Status
	CreatedAfter  *time.Time
	CreatedBefore *time.Time
}

// NotificationRepository persists notifications and their delivery state.
type NotificationRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Notification, error)
	// GetByMessageID resolves the event messageId used for inbox dedupe.
	GetByMessageID(ctx context.Context, messageID uuid.UUID) (*entities.Notification, error)
	Create(ctx context.Context, notification *entities.Notification) error
	// UpdateStatus records the latest delivery outcome in one statement.
	UpdateStatus(ctx context.Context, id uuid.UUID, status constants.Status, attempts int, sentAt *time.Time, lastError *string) error
	// List returns notifications ordered by created_at ascending, oldest first.
	// A non-positive limit falls back to the repository default.
	List(ctx context.Context, filter NotificationFilter, limit int) ([]*entities.Notification, error)
}
