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

type refreshSessionRepository struct {
	*sharedrepositories.GenericRepository[entities.RefreshSession, uuid.UUID]
}

// NewRefreshSessionRepository builds the GORM-backed refresh session repository.
func NewRefreshSessionRepository(baseDB *gorm.DB) domainrepositories.RefreshSessionRepository {
	return &refreshSessionRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.RefreshSession, uuid.UUID](baseDB),
	}
}

func (r *refreshSessionRepository) GetByTokenDigest(ctx context.Context, tokenDigest string) (*entities.RefreshSession, error) {
	var session entities.RefreshSession
	if err := r.GetDB(ctx).
		Where("token_digest = ?", tokenDigest).
		First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *refreshSessionRepository) GetActiveByTokenDigest(ctx context.Context, tokenDigest string, now time.Time) (*entities.RefreshSession, error) {
	var session entities.RefreshSession
	if err := r.GetDB(ctx).
		Where("token_digest = ? AND rotated_at IS NULL AND revoked_at IS NULL AND expires_at > ?", tokenDigest, now).
		First(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *refreshSessionRepository) Rotate(ctx context.Context, id uuid.UUID, rotatedAt time.Time) (bool, error) {
	result := r.GetDB(ctx).Model(&entities.RefreshSession{}).
		Where("id = ? AND rotated_at IS NULL AND revoked_at IS NULL AND expires_at > ?", id, rotatedAt).
		Updates(map[string]any{"rotated_at": rotatedAt})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *refreshSessionRepository) Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error {
	return r.GetDB(ctx).Model(&entities.RefreshSession{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Updates(map[string]any{"revoked_at": revokedAt}).Error
}

func (r *refreshSessionRepository) RevokeFamily(ctx context.Context, familyID uuid.UUID, revokedAt time.Time) (int64, error) {
	result := r.GetDB(ctx).Model(&entities.RefreshSession{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Updates(map[string]any{"revoked_at": revokedAt})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (r *refreshSessionRepository) RevokeAllByAccount(ctx context.Context, accountID uuid.UUID, revokedAt time.Time) (int64, error) {
	result := r.GetDB(ctx).Model(&entities.RefreshSession{}).
		Where("account_id = ? AND revoked_at IS NULL", accountID).
		Updates(map[string]any{"revoked_at": revokedAt})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

var _ domainrepositories.RefreshSessionRepository = (*refreshSessionRepository)(nil)
