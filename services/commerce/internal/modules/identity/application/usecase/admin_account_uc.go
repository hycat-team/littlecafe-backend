package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// AdminAccountUseCaseDeps is the explicit dependency set of account admin.
type AdminAccountUseCaseDeps struct {
	UnitOfWork      sharedrepos.IUnitOfWork
	Accounts        repositories.AccountRepository
	RoleGrants      repositories.RoleGrantRepository
	Identities      repositories.AccountIdentityRepository
	RefreshSessions repositories.RefreshSessionRepository
	Branches        repositories.BranchRepository
	AuthState       ports.AuthStateStore
	Audit           appaudit.Recorder
	Now             func() time.Time
}

// AdminAccountUseCase implements list/get/disable/enable/revoke-sessions.
type AdminAccountUseCase struct {
	uow             sharedrepos.IUnitOfWork
	accounts        repositories.AccountRepository
	roleGrants      repositories.RoleGrantRepository
	identities      repositories.AccountIdentityRepository
	refreshSessions repositories.RefreshSessionRepository
	branches        repositories.BranchRepository
	authState       ports.AuthStateStore
	audit           *auditHelper
	now             func() time.Time
}

// NewAdminAccountUseCase validates the dependency set.
func NewAdminAccountUseCase(deps AdminAccountUseCaseDeps) (*AdminAccountUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: admin account use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: admin account use case requires an account repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: admin account use case requires a role grant repository")
	case deps.Identities == nil:
		return nil, errors.New("identity: admin account use case requires an identity repository")
	case deps.RefreshSessions == nil:
		return nil, errors.New("identity: admin account use case requires a refresh session repository")
	case deps.Branches == nil:
		return nil, errors.New("identity: admin account use case requires a branch repository")
	case deps.Audit == nil:
		return nil, errors.New("identity: admin account use case requires an audit recorder")
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &AdminAccountUseCase{
		uow:             deps.UnitOfWork,
		accounts:        deps.Accounts,
		roleGrants:      deps.RoleGrants,
		identities:      deps.Identities,
		refreshSessions: deps.RefreshSessions,
		branches:        deps.Branches,
		authState:       deps.AuthState,
		audit:           newAuditHelper(deps.Audit),
		now:             now,
	}, nil
}

// List returns minimal account rows with active role summaries.
func (uc *AdminAccountUseCase) List(ctx context.Context, filter identitydto.AdminAccountFilter, page repositories.AdminPageRequest) (*identitydto.AdminAccountPage, error) {
	result, err := uc.accounts.List(ctx, repositories.AccountFilter{
		Email:    filter.Email,
		Status:   filter.Status,
		Role:     filter.Role,
		BranchID: filter.BranchID,
	}, page)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	ids := make([]uuid.UUID, 0, len(result.Items))
	for _, account := range result.Items {
		if account != nil {
			ids = append(ids, account.ID)
		}
	}
	grants, err := uc.roleGrants.ListActiveByAccountIDs(ctx, ids)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	byAccount := make(map[uuid.UUID][]*entities.RoleGrant)
	for _, grant := range grants {
		if grant != nil {
			byAccount[grant.AccountID] = append(byAccount[grant.AccountID], grant)
		}
	}
	items := make([]identitydto.AdminAccountView, 0, len(result.Items))
	for _, account := range result.Items {
		if account == nil {
			continue
		}
		items = append(items, adminAccountSummary(account, byAccount[account.ID]))
	}
	return &identitydto.AdminAccountPage{Items: items, Page: page.Page, Limit: page.Limit, TotalItems: result.TotalItems}, nil
}

// Get returns account detail with active roles and full grant history.
func (uc *AdminAccountUseCase) Get(ctx context.Context, accountID uuid.UUID) (*identitydto.AdminAccountView, error) {
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	active, err := uc.roleGrants.ListActiveByAccount(ctx, accountID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	history, err := uc.roleGrants.ListByAccount(ctx, accountID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	identities, err := uc.identities.ListByAccount(ctx, accountID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	view := adminAccountSummary(account, active)
	view.GoogleLinked = false
	for _, identity := range identities {
		if identity != nil && identity.Provider == constants.IdentityProviderGoogle {
			view.GoogleLinked = true
			break
		}
	}
	view.RoleGrants = uc.grantViews(ctx, history, account.Email)
	return &view, nil
}

// Disable disables the account, bumps its token version and revokes sessions.
func (uc *AdminAccountUseCase) Disable(ctx context.Context, actorID, accountID uuid.UUID) (*identitydto.AdminAccountView, error) {
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if account.Status == constants.AccountStatusDisabled {
		view, getErr := uc.Get(ctx, accountID)
		return view, getErr
	}
	if _, err := uc.lastAdminGuard(ctx, accountID); err != nil {
		return nil, err
	}

	now := uc.now()
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if _, setErr := uc.accounts.SetStatus(txCtx, accountID, constants.AccountStatusDisabled); setErr != nil {
			return setErr
		}
		if _, revokeErr := uc.refreshSessions.RevokeAllByAccount(txCtx, accountID, now); revokeErr != nil {
			return revokeErr
		}
		return uc.audit.accountDisabled(txCtx, actorID, accountID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.invalidateAuthState(ctx, accountID); err != nil {
		return nil, err
	}
	return uc.Get(ctx, accountID)
}

// Enable reactivates the account and bumps its token version.
func (uc *AdminAccountUseCase) Enable(ctx context.Context, actorID, accountID uuid.UUID) (*identitydto.AdminAccountView, error) {
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if account.Status == constants.AccountStatusActive {
		view, getErr := uc.Get(ctx, accountID)
		return view, getErr
	}
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if _, setErr := uc.accounts.SetStatus(txCtx, accountID, constants.AccountStatusActive); setErr != nil {
			return setErr
		}
		return uc.audit.accountEnabled(txCtx, actorID, accountID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.invalidateAuthState(ctx, accountID); err != nil {
		return nil, err
	}
	return uc.Get(ctx, accountID)
}

// RevokeSessions revokes every refresh session and bumps the token version.
func (uc *AdminAccountUseCase) RevokeSessions(ctx context.Context, actorID, accountID uuid.UUID) error {
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return apperror.Wrap(err)
	}
	if account == nil {
		return apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	now := uc.now()
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if _, bumpErr := uc.accounts.IncrementTokenVersion(txCtx, accountID); bumpErr != nil {
			return bumpErr
		}
		if _, revokeErr := uc.refreshSessions.RevokeAllByAccount(txCtx, accountID, now); revokeErr != nil {
			return revokeErr
		}
		return uc.audit.accountSessionsRevoked(txCtx, actorID, accountID)
	})
	if err != nil {
		return apperror.Wrap(err)
	}
	return uc.invalidateAuthState(ctx, accountID)
}

func (uc *AdminAccountUseCase) lastAdminGuard(ctx context.Context, accountID uuid.UUID) (bool, error) {
	hasAdmin, err := uc.roleGrants.ExistsActive(ctx, accountID, roleslug.Admin, nil)
	if err != nil {
		return false, apperror.Wrap(err)
	}
	if !hasAdmin {
		return false, nil
	}
	remaining, err := uc.roleGrants.CountActiveAdmins(ctx, &accountID)
	if err != nil {
		return false, apperror.Wrap(err)
	}
	if remaining == 0 {
		return false, identityerrors.NewLastAdmin()
	}
	return true, nil
}

func (uc *AdminAccountUseCase) invalidateAuthState(ctx context.Context, accountID uuid.UUID) error {
	if uc.authState == nil {
		return nil
	}
	if err := uc.authState.Delete(ctx, accountID); err != nil {
		return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
	}
	return nil
}

func (uc *AdminAccountUseCase) grantViews(ctx context.Context, grants []*entities.RoleGrant, email string) []identitydto.RoleGrantView {
	names := make(map[uuid.UUID]*string)
	views := make([]identitydto.RoleGrantView, 0, len(grants))
	for _, grant := range grants {
		if grant == nil {
			continue
		}
		var name *string
		if grant.BranchID != nil {
			if cached, ok := names[*grant.BranchID]; ok {
				name = cached
			} else {
				branch, _ := uc.branches.GetByID(ctx, *grant.BranchID)
				name = branchName(branch)
				names[*grant.BranchID] = name
			}
		}
		views = append(views, roleGrantView(grant, email, name))
	}
	return views
}

func adminAccountSummary(account *entities.Account, grants []*entities.RoleGrant) identitydto.AdminAccountView {
	roles := make([]identitydto.AccountRole, 0, len(grants))
	for _, grant := range grants {
		if grant == nil || !grant.IsActive() {
			continue
		}
		roles = append(roles, identitydto.AccountRole{Role: grant.RoleSlug, BranchID: grant.BranchID})
	}
	return identitydto.AdminAccountView{
		ID:          account.ID,
		Email:       account.Email,
		DisplayName: account.DisplayName,
		Phone:       account.Phone,
		Status:      account.Status,
		CreatedAt:   account.CreatedAt,
		UpdatedAt:   account.UpdatedAt,
		Roles:       roles,
	}
}
