package persistence

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	sharedrepositories "github.com/hycat-team/littlecafe-backend/shared/infrastructure/repositories"
)

type accountIdentityRepository struct {
	*sharedrepositories.GenericRepository[entities.AccountIdentity, uuid.UUID]
}

// NewAccountIdentityRepository builds the GORM-backed external identity
// repository.
func NewAccountIdentityRepository(baseDB *gorm.DB) domainrepositories.AccountIdentityRepository {
	return &accountIdentityRepository{
		GenericRepository: sharedrepositories.NewGenericRepository[entities.AccountIdentity, uuid.UUID](baseDB),
	}
}

func (r *accountIdentityRepository) GetByProviderUserID(ctx context.Context, provider constants.IdentityProvider, providerUserID string) (*entities.AccountIdentity, error) {
	var identity entities.AccountIdentity
	if err := r.GetDB(ctx).
		Where("provider = ? AND provider_user_id = ?", provider, providerUserID).
		First(&identity).Error; err != nil {
		return nil, err
	}
	return &identity, nil
}

func (r *accountIdentityRepository) GetByAccountAndProvider(ctx context.Context, accountID uuid.UUID, provider constants.IdentityProvider) (*entities.AccountIdentity, error) {
	var identity entities.AccountIdentity
	if err := r.GetDB(ctx).
		Where("account_id = ? AND provider = ?", accountID, provider).
		First(&identity).Error; err != nil {
		return nil, err
	}
	return &identity, nil
}

func (r *accountIdentityRepository) ListByAccount(ctx context.Context, accountID uuid.UUID) ([]*entities.AccountIdentity, error) {
	items := make([]*entities.AccountIdentity, 0)
	if err := r.GetDB(ctx).
		Where("account_id = ?", accountID).
		Order("created_at ASC, id ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *accountIdentityRepository) DeleteByAccountAndProvider(ctx context.Context, accountID uuid.UUID, provider constants.IdentityProvider) (int64, error) {
	result := r.GetDB(ctx).
		Where("account_id = ? AND provider = ?", accountID, provider).
		Delete(&entities.AccountIdentity{})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

var _ domainrepositories.AccountIdentityRepository = (*accountIdentityRepository)(nil)
