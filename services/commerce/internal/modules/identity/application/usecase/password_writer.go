package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// PasswordWriterDeps is the shared write path for reset and change password.
type PasswordWriterDeps struct {
	UnitOfWork      sharedrepos.IUnitOfWork
	Accounts        repositories.AccountRepository
	RefreshSessions repositories.RefreshSessionRepository
	AuthState       ports.AuthStateStore
	Now             func() time.Time
}

// PasswordWriter updates a password hash in one transaction, optionally revokes
// every refresh session, and invalidates the cached auth state so old access
// tokens fail the token-version check.
type PasswordWriter struct {
	uow             sharedrepos.IUnitOfWork
	accounts        repositories.AccountRepository
	refreshSessions repositories.RefreshSessionRepository
	authState       ports.AuthStateStore
	now             func() time.Time
}

// NewPasswordWriter validates the write-path dependencies.
func NewPasswordWriter(deps PasswordWriterDeps) (*PasswordWriter, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: password writer requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: password writer requires an account repository")
	case deps.RefreshSessions == nil:
		return nil, errors.New("identity: password writer requires a refresh session repository")
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &PasswordWriter{
		uow:             deps.UnitOfWork,
		accounts:        deps.Accounts,
		refreshSessions: deps.RefreshSessions,
		authState:       deps.AuthState,
		now:             now,
	}, nil
}

// SetPassword stores the hash, optionally bumps token_version and revokes every
// refresh session when logoutAllDevices is true. Cache invalidation happens
// after the transaction commits. With logoutAllDevices=false the existing
// access token remains valid; with true it is invalidated by the version bump.
func (w *PasswordWriter) SetPassword(ctx context.Context, accountID uuid.UUID, passwordHash string, logoutAllDevices bool) error {
	now := w.now()
	err := w.uow.Execute(ctx, func(txCtx context.Context) error {
		if _, updateErr := w.accounts.UpdatePassword(txCtx, accountID, passwordHash, logoutAllDevices); updateErr != nil {
			return updateErr
		}
		if !logoutAllDevices {
			return nil
		}
		if _, revokeErr := w.refreshSessions.RevokeAllByAccount(txCtx, accountID, now); revokeErr != nil {
			return revokeErr
		}
		return nil
	})
	if err != nil {
		return apperror.Wrap(err)
	}

	if w.authState != nil {
		if err := w.authState.Delete(ctx, accountID); err != nil {
			return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
		}
	}
	return nil
}
