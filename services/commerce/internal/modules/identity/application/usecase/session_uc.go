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
	AuthState       ports.AuthStateStore
	Tokens          ports.TokenService
	Blacklist       ports.AccessTokenRevoker
	Audit           appaudit.Recorder
	// AccessTokenTTL bounds the blacklist entry to the remaining access-token
	// lifetime. It mirrors identity.access_token_ttl_seconds.
	AccessTokenTTL time.Duration
	Now            func() time.Time
}

// SessionUseCase owns refresh rotation, reuse detection, logout and logout-all.
// Access tokens are short-lived; refresh sessions are opaque digests rotated in
// one family.
type SessionUseCase struct {
	uow             sharedrepos.IUnitOfWork
	accounts        repositories.AccountRepository
	roleGrants      repositories.RoleGrantRepository
	refreshSessions repositories.RefreshSessionRepository
	authState       ports.AuthStateStore
	tokens          ports.TokenService
	blacklist       ports.AccessTokenRevoker
	audit           *auditHelper
	accessTokenTTL  time.Duration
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
	case deps.AccessTokenTTL <= 0:
		return nil, errors.New("identity: session use case requires a positive access token TTL")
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
		authState:       deps.AuthState,
		tokens:          deps.Tokens,
		blacklist:       deps.Blacklist,
		audit:           newAuditHelper(deps.Audit),
		accessTokenTTL:  deps.AccessTokenTTL,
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

// Logout revokes the current refresh-session family and blacklists the access
// token that authenticated the request. An unknown refresh token is treated as
// already revoked so logout stays idempotent.
func (uc *SessionUseCase) Logout(ctx context.Context, accountID uuid.UUID, accessToken, refreshToken string) error {
	now := uc.now()
	token := strings.TrimSpace(refreshToken)
	if token != "" {
		digest := uc.tokens.DigestRefreshToken(token)
		session, err := uc.refreshSessions.GetByTokenDigest(ctx, digest)
		if err != nil && session != nil {
			return apperror.Wrap(err)
		}
		if session != nil {
			if session.AccountID != accountID {
				return invalidRefreshToken()
			}
			if _, err := uc.refreshSessions.RevokeFamily(ctx, session.FamilyID, now); err != nil {
				return apperror.Wrap(err)
			}
		}
	}

	return uc.blacklistAccessToken(ctx, accessToken)
}

// LogoutAll revokes every refresh session, bumps the account token version so
// every access token fails the auth-state check, deletes the cached auth state
// and blacklists the current access token.
func (uc *SessionUseCase) LogoutAll(ctx context.Context, accountID uuid.UUID, accessToken string) error {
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
		return uc.audit.logoutAll(txCtx, accountID, version)
	})
	if err != nil {
		return apperror.Wrap(err)
	}

	if uc.authState != nil {
		if err := uc.authState.Delete(ctx, accountID); err != nil {
			return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
		}
	}
	return uc.blacklistAccessToken(ctx, accessToken)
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

func (uc *SessionUseCase) blacklistAccessToken(ctx context.Context, accessToken string) error {
	token := strings.TrimSpace(accessToken)
	if uc.blacklist == nil || token == "" {
		return nil
	}
	if err := uc.blacklist.BlacklistToken(ctx, token, uc.accessTokenTTL); err != nil {
		return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
	}
	return nil
}

// invalidRefreshToken is the single generic 401 for missing, unknown, expired,
// revoked or reused refresh tokens.
func invalidRefreshToken() *apperror.Error {
	return apperror.ErrInvalidAccessToken()
}
