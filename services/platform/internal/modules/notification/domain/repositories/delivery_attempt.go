package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
)

// DeliveryAttemptRepository persists one provider outcome per send attempt.
type DeliveryAttemptRepository interface {
	Create(ctx context.Context, attempt *entities.DeliveryAttempt) error
	// ListByNotificationID returns the attempts of one notification ordered by
	// attempt number ascending.
	ListByNotificationID(ctx context.Context, notificationID uuid.UUID) ([]*entities.DeliveryAttempt, error)
}
