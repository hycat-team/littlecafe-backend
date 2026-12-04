package entities

import (
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// AccountIdentity links an account to a verified external identity. A provider
// identity belongs to at most one account.
type AccountIdentity struct {
	sharedentities.BaseEntity

	AccountID      uuid.UUID                  `gorm:"column:account_id;type:uuid;not null"`
	Provider       constants.IdentityProvider `gorm:"column:provider;type:text;not null"`
	ProviderUserID string                     `gorm:"column:provider_user_id;type:text;not null"`
}

// NewAccountIdentity builds an external identity link with a UUIDv7 identifier.
func NewAccountIdentity(accountID uuid.UUID, provider constants.IdentityProvider, providerUserID string) (*AccountIdentity, error) {
	identityID, err := newID()
	if err != nil {
		return nil, err
	}
	return &AccountIdentity{
		BaseEntity:     sharedentities.BaseEntity{ID: identityID, CreatedAt: nowUTC()},
		AccountID:      accountID,
		Provider:       provider,
		ProviderUserID: providerUserID,
	}, nil
}

// TableName returns the schema-qualified table name.
func (AccountIdentity) TableName() string {
	return "identity.account_identities"
}
