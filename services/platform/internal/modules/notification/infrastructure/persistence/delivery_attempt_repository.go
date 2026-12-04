package persistence

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

type deliveryAttemptRepository struct {
	*sharedrepositories.GenericRepository[entities.DeliveryAttempt, uuid.UUID]
}

// NewDeliveryAttemptRepository builds the GORM-backed delivery attempt
// repository.
func NewDeliveryAttemptRepository(baseDB *gorm.DB) domainrepositories.DeliveryAttemptRepository {
	return &deliveryAttemptRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.DeliveryAttempt, uuid.UUID](baseDB),
	}
}

func (r *deliveryAttemptRepository) ListByNotificationID(ctx context.Context, notificationID uuid.UUID) ([]*entities.DeliveryAttempt, error) {
	items := make([]*entities.DeliveryAttempt, 0)
	if err := r.GetDB(ctx).
		Where("notification_id = ?", notificationID).
		Order("attempt_no ASC, created_at ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

var _ domainrepositories.DeliveryAttemptRepository = (*deliveryAttemptRepository)(nil)
