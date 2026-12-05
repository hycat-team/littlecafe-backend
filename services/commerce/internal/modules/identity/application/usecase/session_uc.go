package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// errRefreshReuse rolls back the rotation transaction when another request won
// the conditional rotate. The caller revokes the family in a separate unit of
// work and returns a generic 401.
var errRefreshReuse = errors.New("identity: refresh token reuse detected")

// SessionUseCaseDeps is the explicit dependency set of refresh, logout and
// logout-all.
type SessionUseCaseDeps struct {
	UnitOfWork      sharedrepos.IUnitOfWork
	Accounts        repositories.AccountRepository
	RoleGrants      repositories.RoleGrantRepository
	RefreshSessions repositories.RefreshSessionRepository
	Invalidator     ports.AuthStateInvalidator
	Tokens          ports.TokenService
	Audit           appaudit.Recorder
	Now             func() time.Time
}

// SessionUseCase owns refresh rotation, reuse detection, logout and logout-all.
// Access tokens are short-lived; refresh sessions are opaque digests rotated in
// one family.
type SessionUseCase struct {
	uow             sharedrepos.IUnitOfWork
	accounts        repositories.AccountRepository
	roleGrants      repositories.RoleGrantRepository
	refreshSessions repositories.RefreshSessionRepository
	invalidator     ports.AuthStateInvalidator
	tokens          ports.TokenService
	audit           *auditHelper
	now             func() time.Time
}

// NewSessionUseCase validates the dependency set.
func NewSessionUseCase(deps SessionUseCaseDeps) (*SessionUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: session use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: session use case requires an account repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: session use case requires a role grant repository")
	case deps.RefreshSessions == nil:
		return nil, errors.New("identity: session use case requires a refresh session repository")
	case deps.Tokens == nil:
		return nil, errors.New("identity: session use case requires a token service")
	case deps.Audit == nil:
		return nil, errors.New("identity: session use case requires an audit recorder")
	}

	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}

	return &SessionUseCase{
		uow:             deps.UnitOfWork,
		accounts:        deps.Accounts,
		roleGrants:      deps.RoleGrants,
		refreshSessions: deps.RefreshSessions,
		invalidator:     deps.Invalidator,
		tokens:          deps.Tokens,
		audit:           newAuditHelper(deps.Audit),
		now:             now,
	}, nil
}

// Refresh rotates one active refresh token and issues a new access/refresh pair.
// Reusing a rotated token revokes the whole family and returns a generic 401.
func (uc *SessionUseCase) Refresh(ctx context.Context, refreshToken string) (*identitydto.TokenResponse, error) {
	token := strings.TrimSpace(refreshToken)
	if token == "" {
		return nil, invalidRefreshToken()
	}

	now := uc.now()
	digest := uc.tokens.DigestRefreshToken(token)
	session, err := uc.refreshSessions.GetByTokenDigest(ctx, digest)
	if err != nil && session != nil {
		return nil, apperror.Wrap(err)
	}
	if session == nil {
		return nil, invalidRefreshToken()
	}
	if session.RotatedAt != nil {
		return nil, uc.revokeFamily(ctx, session, now)
	}
	if session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return nil, invalidRefreshToken()
	}

	account, err := uc.accounts.GetByID(ctx, session.AccountID)
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil {
		return nil, invalidRefreshToken()
	}
	if !account.IsActive() {
		return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}

	grants, err := uc.roleGrants.ListActiveByAccount(ctx, account.ID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	grants = activeRoleGrants(grants)
	if len(grants) == 0 {
		return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}

	accessToken, err := uc.tokens.SignAccessToken(ports.AccessTokenInput{
		AccountID:    account.ID,
		Email:        account.Email,
		Roles:        mapper.RoleClaimsFromGrants(grants),
		TokenVersion: account.TokenVersion,
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	refresh, err := uc.tokens.NewRefreshToken()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	rotatedSession, err := entities.NewRefreshSession(account.ID, session.FamilyID, refresh.Digest, refresh.ExpiresAt)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	reuse := false
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		rotated, rotateErr := uc.refreshSessions.Rotate(txCtx, session.ID, now)
		if rotateErr != nil {
			return rotateErr
		}
		if !rotated {
			reuse = true
			return errRefreshReuse
		}
		return uc.refreshSessions.Create(txCtx, rotatedSession)
	})
	if err != nil {
		if reuse || errors.Is(err, errRefreshReuse) {
			return nil, uc.revokeFamily(ctx, session, now)
		}
		return nil, apperror.Wrap(err)
	}

	response := mapper.TokenResponseFromIssue(account, grants, accessToken, refresh)
	return &response, nil
}

// Logout revokes the current refresh-session family. The current access token
// keeps its natural TTL, so callers must treat logout as refresh-session
// revocation, not immediate access-token revocation. An unknown refresh token
// is treated as already revoked so logout stays idempotent.
func (uc *SessionUseCase) Logout(ctx context.Context, accountID uuid.UUID, refreshToken string) error {
	now := uc.now()
	token := strings.TrimSpace(refreshToken)
	if token == "" {
		return nil
	}
	digest := uc.tokens.DigestRefreshToken(token)
	session, err := uc.refreshSessions.GetByTokenDigest(ctx, digest)
	if err != nil && session != nil {
		return apperror.Wrap(err)
	}
	if session == nil {
		return nil
	}
	if session.AccountID != accountID {
		return invalidRefreshToken()
	}
	if _, err := uc.refreshSessions.RevokeFamily(ctx, session.FamilyID, now); err != nil {
		return apperror.Wrap(err)
	}
	return nil
}

// LogoutAll revokes every refresh session, bumps the account token version so
// every access token fails the auth-state check, and enqueues a transactional
// cache invalidation for the outbox worker.
func (uc *SessionUseCase) LogoutAll(ctx context.Context, accountID uuid.UUID) error {
	now := uc.now()
	var version int64
	err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		newVersion, bumpErr := uc.accounts.IncrementTokenVersion(txCtx, accountID)
		if bumpErr != nil {
			return bumpErr
		}
		version = newVersion
		if _, revokeErr := uc.refreshSessions.RevokeAllByAccount(txCtx, accountID, now); revokeErr != nil {
			return revokeErr
		}
		if err := uc.audit.logoutAll(txCtx, accountID, version); err != nil {
			return err
		}
		return uc.invalidateAuthState(txCtx, accountID)
	})
	if err != nil {
		return apperror.Wrap(err)
	}
	return nil
}

func (uc *SessionUseCase) invalidateAuthState(ctx context.Context, accountID uuid.UUID) error {
	if uc.invalidator == nil {
		return nil
	}
	return uc.invalidator.Invalidate(ctx, accountID)
}

func (uc *SessionUseCase) revokeFamily(ctx context.Context, session *entities.RefreshSession, now time.Time) error {
	err := uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if _, revokeErr := uc.refreshSessions.RevokeFamily(txCtx, session.FamilyID, now); revokeErr != nil {
			return revokeErr
		}
		return uc.audit.refreshReuse(txCtx, session.AccountID, session.FamilyID)
	})
	if err != nil {
		return apperror.Wrap(err)
	}
	return invalidRefreshToken()
}

// invalidRefreshToken is the single generic 401 for missing, unknown, expired,
// revoked or reused refresh tokens.
func invalidRefreshToken() *apperror.Error {
	return apperror.ErrInvalidAccessToken()
}
