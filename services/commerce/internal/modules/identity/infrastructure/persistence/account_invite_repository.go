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

type accountInviteRepository struct {
	*sharedrepositories.GenericRepository[entities.AccountInvite, uuid.UUID]
}

// NewAccountInviteRepository builds the GORM-backed account invite repository.
func NewAccountInviteRepository(baseDB *gorm.DB) domainrepositories.AccountInviteRepository {
	return &accountInviteRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.AccountInvite, uuid.UUID](baseDB),
	}
}

func (r *accountInviteRepository) GetByTokenDigest(ctx context.Context, tokenDigest string) (*entities.AccountInvite, error) {
	var invite entities.AccountInvite
	if err := r.GetDB(ctx).
		Where("token_digest = ?", tokenDigest).
		First(&invite).Error; err != nil {
		return nil, err
	}
	return &invite, nil
}

func (r *accountInviteRepository) Accept(ctx context.Context, id uuid.UUID, acceptedBy uuid.UUID, acceptedAt time.Time) (bool, error) {
	result := r.GetDB(ctx).Model(&entities.AccountInvite{}).
		Where("id = ? AND status = ? AND expires_at > ?", id, constants.InviteStatusPending, acceptedAt).
		Updates(map[string]any{
			"status":      constants.InviteStatusAccepted,
			"accepted_at": acceptedAt,
			"accepted_by": acceptedBy,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *accountInviteRepository) Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) (bool, error) {
	result := r.GetDB(ctx).Model(&entities.AccountInvite{}).
		Where("id = ? AND status = ?", id, constants.InviteStatusPending).
		Updates(map[string]any{
			"status":     constants.InviteStatusRevoked,
			"revoked_at": revokedAt,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *accountInviteRepository) Resend(ctx context.Context, id uuid.UUID, now, expiresAt time.Time) (bool, error) {
	result := r.GetDB(ctx).Model(&entities.AccountInvite{}).
		Where("id = ? AND status = ? AND expires_at > ?", id, constants.InviteStatusPending, now).
		Updates(map[string]any{"expires_at": expiresAt})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *accountInviteRepository) List(ctx context.Context, filter domainrepositories.AccountInviteFilter, page domainrepositories.AdminPageRequest) (*domainrepositories.AdminPageResult[*entities.AccountInvite], error) {
	countQuery := applyAccountInviteFilters(r.GetDB(ctx).Model(&entities.AccountInvite{}), filter)
	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	listQuery := applyAccountInviteFilters(r.GetDB(ctx).Model(&entities.AccountInvite{}), filter)
	items := make([]*entities.AccountInvite, 0)
	if err := applyAdminPagination(listQuery, page).
		Order("created_at DESC, id DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	return &domainrepositories.AdminPageResult[*entities.AccountInvite]{
		Items:      items,
		TotalItems: total,
	}, nil
}

var _ domainrepositories.AccountInviteRepository = (*accountInviteRepository)(nil)
