package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

type childProfileRepository struct {
	*sharedrepositories.GenericRepository[entities.ChildProfile, uuid.UUID]
}

// NewChildProfileRepository builds the GORM-backed child profile repository.
func NewChildProfileRepository(baseDB *gorm.DB) domainrepositories.ChildProfileRepository {
	return &childProfileRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.ChildProfile, uuid.UUID](baseDB),
	}
}

func (r *childProfileRepository) UpdateDetails(ctx context.Context, id uuid.UUID, nickname string, dateOfBirth time.Time, gender constants.Gender) error {
	result := r.GetDB(ctx).Model(&entities.ChildProfile{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"nickname":      nickname,
			"date_of_birth": dateOfBirth,
			"gender":        gender,
			"updated_at":    time.Now().UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *childProfileRepository) ListByGuardian(ctx context.Context, guardianID uuid.UUID, page domainrepositories.CursorPageRequest) (*domainrepositories.CursorPageResult[*entities.ChildProfile], error) {
	query := r.GetDB(ctx).Model(&entities.ChildProfile{}).
		Joins("JOIN identity.guardian_links AS gl ON gl.child_id = identity.child_profiles.id").
		Where("gl.guardian_id = ? AND gl.revoked_at IS NULL", guardianID).
		Where("identity.child_profiles.status = ?", constants.ChildStatusActive)

	query, err := applyCreatedAtCursor(query, page.Cursor, "identity.child_profiles.created_at", "identity.child_profiles.id")
	if err != nil {
		return nil, err
	}

	limit := normalizeCursorLimit(page.Limit)
	items := make([]*entities.ChildProfile, 0)
	if err := query.
		Order("identity.child_profiles.created_at DESC, identity.child_profiles.id DESC").
		Limit(limit + 1).
		Find(&items).Error; err != nil {
		return nil, err
	}

	hasMore := len(items) > limit
	nextCursor := ""
	if hasMore {
		nextCursor = nextCreatedAtCursor(items[limit-1].CreatedAt, items[limit-1].ID)
		items = items[:limit]
	}

	return &domainrepositories.CursorPageResult[*entities.ChildProfile]{
		Items:      items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

var _ domainrepositories.ChildProfileRepository = (*childProfileRepository)(nil)
