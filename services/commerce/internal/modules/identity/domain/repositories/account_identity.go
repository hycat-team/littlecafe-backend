package repositories

import (
	"context"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

// AccountIdentityRepository persists links to external identity providers.
type AccountIdentityRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entities.AccountIdentity, error)
	GetByProviderUserID(ctx context.Context, provider constants.IdentityProvider, providerUserID string) (*entities.AccountIdentity, error)
	GetByAccountAndProvider(ctx context.Context, accountID uuid.UUID, provider constants.IdentityProvider) (*entities.AccountIdentity, error)
	ListByAccount(ctx context.Context, accountID uuid.UUID) ([]*entities.AccountIdentity, error)
	Create(ctx context.Context, identity *entities.AccountIdentity) error
	Delete(ctx context.Context, id uuid.UUID) error
	// DeleteByAccountAndProvider removes the provider link and returns the
	// number of deleted rows.
	DeleteByAccountAndProvider(ctx context.Context, accountID uuid.UUID, provider constants.IdentityProvider) (int64, error)
}
