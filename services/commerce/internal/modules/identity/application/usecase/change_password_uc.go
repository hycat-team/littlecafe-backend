package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// ChangePasswordUseCaseDeps is the explicit dependency set of the authenticated
// change-password flow.
type ChangePasswordUseCaseDeps struct {
	Accounts  repositories.AccountRepository
	Passwords ports.PasswordHasher
	Writer    *PasswordWriter
}

// ChangePasswordUseCase changes the password of the authenticated account.
type ChangePasswordUseCase struct {
	accounts  repositories.AccountRepository
	passwords ports.PasswordHasher
	writer    *PasswordWriter
}

// NewChangePasswordUseCase validates the dependency set.
func NewChangePasswordUseCase(deps ChangePasswordUseCaseDeps) (*ChangePasswordUseCase, error) {
	switch {
	case deps.Accounts == nil:
		return nil, errors.New("identity: change password use case requires an account repository")
	case deps.Passwords == nil:
		return nil, errors.New("identity: change password use case requires a password hasher")
	case deps.Writer == nil:
		return nil, errors.New("identity: change password use case requires a password writer")
	}
	return &ChangePasswordUseCase{
		accounts:  deps.Accounts,
		passwords: deps.Passwords,
		writer:    deps.Writer,
	}, nil
}

// ChangePassword requires the current password when the account already has a
// local password. A Google-only account sets its first password without one.
func (uc *ChangePasswordUseCase) ChangePassword(ctx context.Context, accountID uuid.UUID, req identitydto.ChangePasswordRequest) error {
	if err := validateNewPassword(req.NewPassword); err != nil {
		return err
	}

	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return apperror.Wrap(err)
	}
	if account == nil {
		return apperror.ErrUnauthorized()
	}
	if !account.IsActive() {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}

	if account.PasswordHash != nil {
		current := ""
		if req.CurrentPassword != nil {
			current = strings.TrimSpace(*req.CurrentPassword)
		}
		if current == "" {
			return apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("currentPassword"))
		}
		if !uc.passwords.Verify(*account.PasswordHash, current) {
			return identityerrors.NewCurrentPasswordInvalid()
		}
	}

	passwordHash, err := uc.passwords.Hash(req.NewPassword)
	if err != nil {
		return apperror.Wrap(err)
	}
	return uc.writer.SetPassword(ctx, account.ID, passwordHash, req.LogoutAllDevices)
}
