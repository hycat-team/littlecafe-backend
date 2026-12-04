package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/platform/internal/modules/notification/domain/repositories"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

// defaultNotificationListLimit bounds a list call that does not pass a limit.
const defaultNotificationListLimit = 100

type notificationRepository struct {
	*sharedrepositories.GenericRepository[entities.Notification, uuid.UUID]
}

// NewNotificationRepository builds the GORM-backed notification repository.
func NewNotificationRepository(baseDB *gorm.DB) domainrepositories.NotificationRepository {
	return &notificationRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.Notification, uuid.UUID](baseDB),
	}
}

func (r *notificationRepository) GetByMessageID(ctx context.Context, messageID uuid.UUID) (*entities.Notification, error) {
	var notification entities.Notification
	if err := r.GetDB(ctx).Where("message_id = ?", messageID).First(&notification).Error; err != nil {
		return nil, err
	}
	return &notification, nil
}

func (r *notificationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status constants.Status, attempts int, sentAt *time.Time, lastError *string) error {
	result := r.GetDB(ctx).Model(&entities.Notification{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":     status,
			"attempts":   attempts,
			"sent_at":    nullableTime(sentAt),
			"last_error": nullableString(lastError),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *notificationRepository) List(ctx context.Context, filter domainrepositories.NotificationFilter, limit int) ([]*entities.Notification, error) {
	if limit <= 0 {
		limit = defaultNotificationListLimit
	}

	query := r.GetDB(ctx).Model(&entities.Notification{})
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.CreatedAfter != nil {
		query = query.Where("created_at >= ?", *filter.CreatedAfter)
	}
	if filter.CreatedBefore != nil {
		query = query.Where("created_at <= ?", *filter.CreatedBefore)
	}

	items := make([]*entities.Notification, 0)
	if err := query.Order("created_at ASC, id ASC").Limit(limit).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

var _ domainrepositories.NotificationRepository = (*notificationRepository)(nil)
