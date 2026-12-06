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

type branchRepository struct {
	*sharedrepositories.GenericRepository[entities.Branch, uuid.UUID]
}

// NewBranchRepository builds the GORM-backed branch repository.
func NewBranchRepository(baseDB *gorm.DB) domainrepositories.BranchRepository {
	return &branchRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.Branch, uuid.UUID](baseDB),
	}
}

func (r *branchRepository) GetByCode(ctx context.Context, code string) (*entities.Branch, error) {
	var branch entities.Branch
	if err := r.GetDB(ctx).Where("code = ?", code).First(&branch).Error; err != nil {
		return nil, err
	}
	return &branch, nil
}

func (r *branchRepository) UpdateDetails(ctx context.Context, id uuid.UUID, name string, address, phone *string) error {
	result := r.GetDB(ctx).Model(&entities.Branch{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"name":       name,
			"address":    nullableString(address),
			"phone":      nullableString(phone),
			"updated_at": time.Now().UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *branchRepository) SetStatus(ctx context.Context, id uuid.UUID, status constants.BranchStatus, disabledAt *time.Time) error {
	result := r.GetDB(ctx).Model(&entities.Branch{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":      status,
			"disabled_at": nullableTime(disabledAt),
			"updated_at":  time.Now().UTC(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *branchRepository) List(ctx context.Context, filter domainrepositories.BranchFilter, page domainrepositories.CursorPageRequest) (*domainrepositories.CursorPageResult[*entities.Branch], error) {
	query := r.GetDB(ctx).Model(&entities.Branch{})
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}

	query, err := applyCreatedAtCursor(query, page.Cursor, "identity.branches.created_at", "identity.branches.id")
	if err != nil {
		return nil, err
	}

	limit := normalizeCursorLimit(page.Limit)
	items := make([]*entities.Branch, 0)
	if err := query.
		Order("identity.branches.created_at DESC, identity.branches.id DESC").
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

	return &domainrepositories.CursorPageResult[*entities.Branch]{
		Items:      items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

var _ domainrepositories.BranchRepository = (*branchRepository)(nil)
