package entities

import (
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	sharedentities "github.com/hycat-team/littlecafe-backend/shared/domain/entities"
)

// Account is an authenticated Identity user. Roles are never stored on the
// account; they are resolved through active role grants.
type Account struct {
	sharedentities.AuditableEntity

	Email        string                  `gorm:"column:email;type:text;not null"`
	PasswordHash *string                 `gorm:"column:password_hash;type:text"`
	DisplayName  string                  `gorm:"column:display_name;type:text;not null"`
	Phone        *string                 `gorm:"column:phone;type:text"`
	Status       constants.AccountStatus `gorm:"column:status;type:text;not null;default:'ACTIVE'"`
	TokenVersion int64                   `gorm:"column:token_version;type:bigint;not null;default:0"`
}

// NewAccount builds an ACTIVE account with a UUIDv7 identifier. PasswordHash is
// nil for Google-only accounts.
func NewAccount(email, displayName string, passwordHash, phone *string) (*Account, error) {
	accountID, err := newID()
	if err != nil {
		return nil, err
	}
	now := nowUTC()
	return &Account{
		AuditableEntity: sharedentities.AuditableEntity{
			BaseEntity: sharedentities.BaseEntity{ID: accountID, CreatedAt: now},
			UpdatedAt:  now,
		},
		Email:        email,
		PasswordHash: passwordHash,
		DisplayName:  displayName,
		Phone:        phone,
		Status:       constants.AccountStatusActive,
		TokenVersion: 0,
	}, nil
}

// TableName returns the schema-qualified table name.
func (Account) TableName() string {
	return "identity.accounts"
}

// IsActive reports whether the account may authenticate.
func (a Account) IsActive() bool {
	return a.Status == constants.AccountStatusActive
}
