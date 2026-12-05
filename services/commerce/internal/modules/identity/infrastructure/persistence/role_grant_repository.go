package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

type roleGrantRepository struct {
	*sharedrepositories.GenericRepository[entities.RoleGrant, uuid.UUID]
}

// NewRoleGrantRepository builds the GORM-backed role grant repository.
func NewRoleGrantRepository(baseDB *gorm.DB) domainrepositories.RoleGrantRepository {
	return &roleGrantRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.RoleGrant, uuid.UUID](baseDB),
	}
}

func (r *roleGrantRepository) GetActiveByAccountRoleBranch(ctx context.Context, accountID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID) (*entities.RoleGrant, error) {
	query := r.GetDB(ctx).
		Where("account_id = ? AND role_slug = ? AND revoked_at IS NULL", accountID, role)
	if branchID == nil {
		query = query.Where("branch_id IS NULL")
	} else {
		query = query.Where("branch_id = ?", *branchID)
	}

	var grant entities.RoleGrant
	if err := query.First(&grant).Error; err != nil {
		return nil, err
	}
	return &grant, nil
}

func (r *roleGrantRepository) ListActiveByAccount(ctx context.Context, accountID uuid.UUID) ([]*entities.RoleGrant, error) {
	items := make([]*entities.RoleGrant, 0)
	if err := r.GetDB(ctx).
		Where("account_id = ? AND revoked_at IS NULL", accountID).
		Order("created_at ASC, id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *roleGrantRepository) ListActiveByAccountIDs(ctx context.Context, accountIDs []uuid.UUID) ([]*entities.RoleGrant, error) {
	if len(accountIDs) == 0 {
		return []*entities.RoleGrant{}, nil
	}

	items := make([]*entities.RoleGrant, 0)
	if err := r.GetDB(ctx).
		Where("account_id IN ? AND revoked_at IS NULL", accountIDs).
		Order("created_at ASC, id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *roleGrantRepository) ListActiveByBranch(ctx context.Context, branchID uuid.UUID) ([]*entities.RoleGrant, error) {
	items := make([]*entities.RoleGrant, 0)
	if err := r.GetDB(ctx).
		Where("branch_id = ? AND revoked_at IS NULL", branchID).
		Order("created_at ASC, id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *roleGrantRepository) ListByAccount(ctx context.Context, accountID uuid.UUID) ([]*entities.RoleGrant, error) {
	items := make([]*entities.RoleGrant, 0)
	if err := r.GetDB(ctx).
		Where("account_id = ?", accountID).
		Order("created_at ASC, id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *roleGrantRepository) ExistsActive(ctx context.Context, accountID uuid.UUID, role roleslug.RoleSlug, branchID *uuid.UUID) (bool, error) {
	query := r.GetDB(ctx).Model(&entities.RoleGrant{}).
		Where("account_id = ? AND role_slug = ? AND revoked_at IS NULL", accountID, role)
	if branchID == nil {
		query = query.Where("branch_id IS NULL")
	} else {
		query = query.Where("branch_id = ?", *branchID)
	}

	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *roleGrantRepository) CountActiveAdmins(ctx context.Context, excludeAccountID *uuid.UUID) (int64, error) {
	query := r.GetDB(ctx).Table("identity.accounts AS a").
		Joins("JOIN identity.account_role_grants AS g ON g.account_id = a.id").
		Where("a.status = ? AND g.role_slug = ? AND g.revoked_at IS NULL", constants.AccountStatusActive, roleslug.Admin)
	if excludeAccountID != nil {
		query = query.Where("a.id <> ?", *excludeAccountID)
	}

	var count int64
	if err := query.Select("COUNT(DISTINCT a.id)").Scan(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *roleGrantRepository) Revoke(ctx context.Context, id uuid.UUID, revokedBy *uuid.UUID, revokedAt time.Time, reason *string) (bool, error) {
	result := r.GetDB(ctx).Model(&entities.RoleGrant{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Updates(map[string]any{
			"revoked_at": revokedAt,
			"revoked_by": nullableUUID(revokedBy),
			"reason":     nullableString(reason),
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *roleGrantRepository) List(ctx context.Context, filter domainrepositories.RoleGrantFilter, page domainrepositories.AdminPageRequest) (*domainrepositories.AdminPageResult[*entities.RoleGrant], error) {
	countQuery := applyRoleGrantFilters(r.GetDB(ctx).Model(&entities.RoleGrant{}), filter)
	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	listQuery := applyRoleGrantFilters(r.GetDB(ctx).Model(&entities.RoleGrant{}), filter)
	items := make([]*entities.RoleGrant, 0)
	if err := applyAdminPagination(listQuery, page).
		Order("created_at DESC, id DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	return &domainrepositories.AdminPageResult[*entities.RoleGrant]{
		Items:      items,
		TotalItems: total,
	}, nil
}

var _ domainrepositories.RoleGrantRepository = (*roleGrantRepository)(nil)
