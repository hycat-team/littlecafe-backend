package usecase

import (
	"context"
	"errors"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/id"
)

// LoginUseCaseDeps is the explicit dependency set of the email/password login
// flow. Login has no lockout counter; the boundary rate limiter owns abuse
// protection.
type LoginUseCaseDeps struct {
	UnitOfWork      sharedrepos.IUnitOfWork
	Accounts        repositories.AccountRepository
	RoleGrants      repositories.RoleGrantRepository
	RefreshSessions repositories.RefreshSessionRepository
	Passwords       ports.PasswordHasher
	Tokens          ports.TokenService
	Audit           appaudit.Recorder
}

// LoginUseCase authenticates a local password, snapshots the current active
// grants and issues an access/refresh token pair. The refresh session and the
// login audit entry are written in one transaction.
type LoginUseCase struct {
	uow             sharedrepos.IUnitOfWork
	accounts        repositories.AccountRepository
	roleGrants      repositories.RoleGrantRepository
	refreshSessions repositories.RefreshSessionRepository
	passwords       ports.PasswordHasher
	tokens          ports.TokenService
	audit           *auditHelper
}

// NewLoginUseCase validates the dependency set.
func NewLoginUseCase(deps LoginUseCaseDeps) (*LoginUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: login use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: login use case requires an account repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: login use case requires a role grant repository")
	case deps.RefreshSessions == nil:
		return nil, errors.New("identity: login use case requires a refresh session repository")
	case deps.Passwords == nil:
		return nil, errors.New("identity: login use case requires a password hasher")
	case deps.Tokens == nil:
		return nil, errors.New("identity: login use case requires a token service")
	case deps.Audit == nil:
		return nil, errors.New("identity: login use case requires an audit recorder")
	}

	return &LoginUseCase{
		uow:             deps.UnitOfWork,
		accounts:        deps.Accounts,
		roleGrants:      deps.RoleGrants,
		refreshSessions: deps.RefreshSessions,
		passwords:       deps.Passwords,
		tokens:          deps.Tokens,
		audit:           newAuditHelper(deps.Audit),
	}, nil
}

// Login verifies the normalized email/password pair. Unknown email, Google-only
// accounts and a wrong password all return the same generic 401. A DISABLED
// account and an account without an active grant return 403. No attempt is
// counted, so there is no login lockout.
func (uc *LoginUseCase) Login(ctx context.Context, req identitydto.LoginRequest) (*identitydto.TokenResponse, error) {
	account, err := uc.accounts.GetByEmail(ctx, normalizeEmail(req.Email))
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil {
		return nil, newLoginInvalidCredentials()
	}
	if account.PasswordHash == nil || !uc.passwords.Verify(*account.PasswordHash, req.Password) {
		return nil, newLoginInvalidCredentials()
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

	refreshToken, err := uc.tokens.NewRefreshToken()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	familyID, err := id.New()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	session, err := entities.NewRefreshSession(account.ID, familyID, refreshToken.Digest, refreshToken.ExpiresAt)
	if err != nil {
		return nil, apperror.Wrap(err)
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

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.refreshSessions.Create(txCtx, session); createErr != nil {
			return createErr
		}
		return uc.audit.login(txCtx, account.ID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	response := mapper.TokenResponseFromIssue(account, grants, accessToken, refreshToken)
	return &response, nil
}

// activeRoleGrants filters nil and revoked grants defensively. Repository
// implementations already return active rows only.
func activeRoleGrants(grants []*entities.RoleGrant) []*entities.RoleGrant {
	active := make([]*entities.RoleGrant, 0, len(grants))
	for _, grant := range grants {
		if grant == nil || !grant.IsActive() {
			continue
		}
		active = append(active, grant)
	}
	return active
}

// newLoginInvalidCredentials is the generic 401 for an unknown email or a wrong
// password; it must not reveal whether the email exists.
func newLoginInvalidCredentials() *apperror.Error {
	return apperror.NewUnauthorized(i18n.ErrorInvalidCredentials)
}

// newInvalidCredentials is the single generic 401 used by login and profile
// lookup so callers cannot distinguish unknown email from a wrong password.
func newInvalidCredentials() *apperror.Error {
	return apperror.NewUnauthorized(i18n.ErrorAuthRequired)
}
