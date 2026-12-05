package persistence

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

type accountRepository struct {
	*sharedrepositories.GenericRepository[entities.Account, uuid.UUID]
}

// NewAccountRepository builds the GORM-backed account repository.
func NewAccountRepository(baseDB *gorm.DB) domainrepositories.AccountRepository {
	return &accountRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.Account, uuid.UUID](baseDB),
	}
}

func (r *accountRepository) GetByEmail(ctx context.Context, email string) (*entities.Account, error) {
	var account entities.Account
	normalized := strings.ToLower(strings.TrimSpace(email))
	if err := r.GetDB(ctx).Where("LOWER(email) = ?", normalized).First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *accountRepository) UpdateProfile(ctx context.Context, id uuid.UUID, displayName string, phone *string) error {
	result := r.GetDB(ctx).Model(&entities.Account{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"display_name": displayName,
			"phone":        nullableString(phone),
			"updated_at":   time.Now().UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *accountRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string, bumpTokenVersion bool) (int64, error) {
	var tokenVersion int64
	row := r.GetDB(ctx).Raw(
		`UPDATE identity.accounts
		 SET password_hash = ?, token_version = token_version + CASE WHEN ? THEN 1 ELSE 0 END, updated_at = ?
		 WHERE id = ?
		 RETURNING token_version`,
		passwordHash, bumpTokenVersion, time.Now().UTC(), id,
	).Row()
	if err := row.Scan(&tokenVersion); err != nil {
		return 0, err
	}
	return tokenVersion, nil
}

func (r *accountRepository) SetStatus(ctx context.Context, id uuid.UUID, status constants.AccountStatus) (int64, error) {
	var tokenVersion int64
	row := r.GetDB(ctx).Raw(
		`UPDATE identity.accounts
		 SET status = ?, token_version = token_version + 1, updated_at = ?
		 WHERE id = ?
		 RETURNING token_version`,
		status, time.Now().UTC(), id,
	).Row()
	if err := row.Scan(&tokenVersion); err != nil {
		return 0, err
	}
	return tokenVersion, nil
}

func (r *accountRepository) IncrementTokenVersion(ctx context.Context, id uuid.UUID) (int64, error) {
	var tokenVersion int64
	row := r.GetDB(ctx).Raw(
		`UPDATE identity.accounts
		 SET token_version = token_version + 1, updated_at = ?
		 WHERE id = ?
		 RETURNING token_version`,
		time.Now().UTC(), id,
	).Row()
	if err := row.Scan(&tokenVersion); err != nil {
		return 0, err
	}
	return tokenVersion, nil
}

func (r *accountRepository) List(ctx context.Context, filter domainrepositories.AccountFilter, page domainrepositories.AdminPageRequest) (*domainrepositories.AdminPageResult[*entities.Account], error) {
	countQuery := applyAccountFilters(r.GetDB(ctx).Model(&entities.Account{}), filter)
	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	listQuery := applyAccountFilters(r.GetDB(ctx).Model(&entities.Account{}), filter)
	items := make([]*entities.Account, 0)
	if err := applyAdminPagination(listQuery, page).
		Order("created_at DESC, id DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	return &domainrepositories.AdminPageResult[*entities.Account]{
		Items:      items,
		TotalItems: total,
	}, nil
}

var _ domainrepositories.AccountRepository = (*accountRepository)(nil)
