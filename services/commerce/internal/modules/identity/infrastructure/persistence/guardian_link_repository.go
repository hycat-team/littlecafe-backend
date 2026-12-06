package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

type guardianLinkRepository struct {
	*sharedrepositories.GenericRepository[entities.GuardianLink, uuid.UUID]
}

// NewGuardianLinkRepository builds the GORM-backed guardian link repository.
func NewGuardianLinkRepository(baseDB *gorm.DB) domainrepositories.GuardianLinkRepository {
	return &guardianLinkRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.GuardianLink, uuid.UUID](baseDB),
	}
}

func (r *guardianLinkRepository) GetActiveByGuardianAndChild(ctx context.Context, guardianID, childID uuid.UUID) (*entities.GuardianLink, error) {
	var link entities.GuardianLink
	if err := r.GetDB(ctx).
		Where("guardian_id = ? AND child_id = ? AND revoked_at IS NULL", guardianID, childID).
		First(&link).Error; err != nil {
		return nil, err
	}
	return &link, nil
}

func (r *guardianLinkRepository) ExistsActive(ctx context.Context, guardianID, childID uuid.UUID) (bool, error) {
	var count int64
	if err := r.GetDB(ctx).Model(&entities.GuardianLink{}).
		Where("guardian_id = ? AND child_id = ? AND revoked_at IS NULL", guardianID, childID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *guardianLinkRepository) ListByChild(ctx context.Context, childID uuid.UUID) ([]*entities.GuardianLink, error) {
	items := make([]*entities.GuardianLink, 0)
	if err := r.GetDB(ctx).
		Where("child_id = ?", childID).
		Order("created_at ASC, id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *guardianLinkRepository) ListActiveByChild(ctx context.Context, childID uuid.UUID) ([]*entities.GuardianLink, error) {
	items := make([]*entities.GuardianLink, 0)
	if err := r.GetDB(ctx).
		Where("child_id = ? AND revoked_at IS NULL", childID).
		Order("created_at ASC, id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *guardianLinkRepository) Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) (bool, error) {
	result := r.GetDB(ctx).Model(&entities.GuardianLink{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Updates(map[string]any{"revoked_at": revokedAt})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

var _ domainrepositories.GuardianLinkRepository = (*guardianLinkRepository)(nil)
