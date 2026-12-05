package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// RoleGrantUseCaseDeps is the explicit dependency set of direct role grants.
type RoleGrantUseCaseDeps struct {
	UnitOfWork sharedrepos.IUnitOfWork
	Accounts   repositories.AccountRepository
	RoleGrants repositories.RoleGrantRepository
	Branches   repositories.BranchRepository
	AuthState  ports.AuthStateStore
	Audit      appaudit.Recorder
}

// RoleGrantUseCase implements direct grant, revoke and history listing.
type RoleGrantUseCase struct {
	uow        sharedrepos.IUnitOfWork
	accounts   repositories.AccountRepository
	roleGrants repositories.RoleGrantRepository
	branches   repositories.BranchRepository
	authState  ports.AuthStateStore
	audit      *auditHelper
}

// NewRoleGrantUseCase validates the dependency set.
func NewRoleGrantUseCase(deps RoleGrantUseCaseDeps) (*RoleGrantUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: role grant use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: role grant use case requires an account repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: role grant use case requires a role grant repository")
	case deps.Branches == nil:
		return nil, errors.New("identity: role grant use case requires a branch repository")
	case deps.Audit == nil:
		return nil, errors.New("identity: role grant use case requires an audit recorder")
	}
	return &RoleGrantUseCase{
		uow:        deps.UnitOfWork,
		accounts:   deps.Accounts,
		roleGrants: deps.RoleGrants,
		branches:   deps.Branches,
		authState:  deps.AuthState,
		audit:      newAuditHelper(deps.Audit),
	}, nil
}

// Grant resolves the target account by email, validates the actor's scope and
// creates one active grant. The target token version is bumped so old access
// tokens lose the new role immediately.
func (uc *RoleGrantUseCase) Grant(ctx context.Context, actor Actor, req identitydto.GrantRoleRequest) (*identitydto.RoleGrantView, error) {
	role := req.Role
	if !role.IsValid() {
		return nil, identityerrors.NewRoleBranchInvalid()
	}
	if role.IsBranchScoped() == (req.BranchID == nil) {
		return nil, identityerrors.NewRoleBranchInvalid()
	}
	if err := uc.authorizeGrant(ctx, actor, role, req.BranchID); err != nil {
		return nil, err
	}

	branch, err := uc.resolveBranch(ctx, role, req.BranchID)
	if err != nil {
		return nil, err
	}

	target, err := uc.accounts.GetByEmail(ctx, normalizeEmail(req.Email))
	if err != nil && target != nil {
		return nil, apperror.Wrap(err)
	}
	if target == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if !target.IsActive() {
		return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}

	exists, err := uc.roleGrants.ExistsActive(ctx, target.ID, role, req.BranchID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if exists {
		return nil, identityerrors.NewGrantConflict()
	}

	grant, err := entities.NewRoleGrant(target.ID, role, req.BranchID, &actor.AccountID, req.Reason)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.roleGrants.Create(txCtx, grant); createErr != nil {
			return createErr
		}
		if _, bumpErr := uc.accounts.IncrementTokenVersion(txCtx, target.ID); bumpErr != nil {
			return bumpErr
		}
		return uc.audit.roleGranted(txCtx, actor.AccountID, target.ID, grant.ID, role, req.BranchID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.invalidateAuthState(ctx, target.ID); err != nil {
		return nil, err
	}

	view := roleGrantView(grant, target.Email, branchName(branch))
	return &view, nil
}

// Revoke marks an active grant revoked and enforces the last-admin guard.
func (uc *RoleGrantUseCase) Revoke(ctx context.Context, actor Actor, grantID uuid.UUID, reason *string) (*identitydto.RoleGrantView, error) {
	grant, err := uc.roleGrants.GetByID(ctx, grantID)
	if err != nil && grant != nil {
		return nil, apperror.Wrap(err)
	}
	if grant == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if grant.RevokedAt != nil {
		return nil, apperror.NewConflict(i18n.ErrorTitleConflict)
	}
	if err := uc.authorizeRevoke(ctx, actor, grant); err != nil {
		return nil, err
	}
	if grant.RoleSlug == roleslug.Admin {
		remaining, err := uc.roleGrants.CountActiveAdmins(ctx, &grant.AccountID)
		if err != nil {
			return nil, apperror.Wrap(err)
		}
		if remaining == 0 {
			return nil, identityerrors.NewLastAdmin()
		}
	}

	target, err := uc.accounts.GetByID(ctx, grant.AccountID)
	if err != nil && target != nil {
		return nil, apperror.Wrap(err)
	}
	if target == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		revoked, revokeErr := uc.roleGrants.Revoke(txCtx, grant.ID, &actor.AccountID, time.Now().UTC(), reason)
		if revokeErr != nil {
			return revokeErr
		}
		if !revoked {
			return apperror.NewConflict(i18n.ErrorTitleConflict)
		}
		if _, bumpErr := uc.accounts.IncrementTokenVersion(txCtx, target.ID); bumpErr != nil {
			return bumpErr
		}
		return uc.audit.roleRevoked(txCtx, actor.AccountID, target.ID, grant.ID, grant.RoleSlug, grant.BranchID, reason)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.invalidateAuthState(ctx, target.ID); err != nil {
		return nil, err
	}

	branch, _ := uc.branchFor(ctx, grant.BranchID)
	view := roleGrantView(grant, target.Email, branchName(branch))
	now := time.Now().UTC()
	view.RevokedAt = &now
	view.RevokedBy = &actor.AccountID
	view.Reason = reason
	return &view, nil
}

// List returns the grant table. A Manager must scope the query to a branch they
// manage; an Admin may filter freely.
func (uc *RoleGrantUseCase) List(ctx context.Context, actor Actor, filter repositories.RoleGrantFilter, page repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error) {
	if !actor.Has(roleslug.Admin) {
		if !actor.Has(roleslug.Manager) {
			return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
		if filter.BranchID == nil {
			return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
		grant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, actor.AccountID, roleslug.Manager, filter.BranchID)
		if err != nil && grant != nil {
			return nil, apperror.Wrap(err)
		}
		if grant == nil {
			return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
	}

	result, err := uc.roleGrants.List(ctx, filter, page)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	views, err := uc.views(ctx, result.Items)
	if err != nil {
		return nil, err
	}
	return &identitydto.RoleGrantPage{
		Items:      views,
		Page:       page.Page,
		Limit:      page.Limit,
		TotalItems: result.TotalItems,
	}, nil
}

// ListForAccount returns one account's full grant history. A Guardian may read
// their own history; Admin may read any account.
func (uc *RoleGrantUseCase) ListForAccount(ctx context.Context, actor Actor, accountID uuid.UUID, page repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error) {
	if actor.AccountID != accountID && !actor.Has(roleslug.Admin) {
		return nil, apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	result, err := uc.roleGrants.List(ctx, repositories.RoleGrantFilter{AccountID: &accountID}, page)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	views, err := uc.views(ctx, result.Items)
	if err != nil {
		return nil, err
	}
	return &identitydto.RoleGrantPage{
		Items:      views,
		Page:       page.Page,
		Limit:      page.Limit,
		TotalItems: result.TotalItems,
	}, nil
}

func (uc *RoleGrantUseCase) authorizeGrant(ctx context.Context, actor Actor, role roleslug.RoleSlug, branchID *uuid.UUID) error {
	if actor.Has(roleslug.Admin) {
		return nil
	}
	if !actor.Has(roleslug.Manager) {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	if role != roleslug.Staff || branchID == nil {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	grant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, actor.AccountID, roleslug.Manager, branchID)
	if err != nil && grant != nil {
		return apperror.Wrap(err)
	}
	if grant == nil {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	return nil
}

func (uc *RoleGrantUseCase) authorizeRevoke(ctx context.Context, actor Actor, grant *entities.RoleGrant) error {
	if actor.Has(roleslug.Admin) {
		return nil
	}
	if !actor.Has(roleslug.Manager) || grant.RoleSlug != roleslug.Staff || grant.BranchID == nil {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	managerGrant, err := uc.roleGrants.GetActiveByAccountRoleBranch(ctx, actor.AccountID, roleslug.Manager, grant.BranchID)
	if err != nil && managerGrant != nil {
		return apperror.Wrap(err)
	}
	if managerGrant == nil {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	return nil
}

func (uc *RoleGrantUseCase) resolveBranch(ctx context.Context, role roleslug.RoleSlug, branchID *uuid.UUID) (*entities.Branch, error) {
	if !role.IsBranchScoped() {
		return nil, nil
	}
	branch, err := uc.branches.GetByID(ctx, *branchID)
	if err != nil && branch != nil {
		return nil, apperror.Wrap(err)
	}
	if branch == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if !branch.IsActive() {
		return nil, identityerrors.NewBranchDisabled()
	}
	return branch, nil
}

func (uc *RoleGrantUseCase) branchFor(ctx context.Context, branchID *uuid.UUID) (*entities.Branch, error) {
	if branchID == nil {
		return nil, nil
	}
	branch, err := uc.branches.GetByID(ctx, *branchID)
	if err != nil && branch != nil {
		return nil, apperror.Wrap(err)
	}
	return branch, nil
}

func (uc *RoleGrantUseCase) invalidateAuthState(ctx context.Context, accountID uuid.UUID) error {
	if uc.authState == nil {
		return nil
	}
	if err := uc.authState.Delete(ctx, accountID); err != nil {
		return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
	}
	return nil
}

func (uc *RoleGrantUseCase) views(ctx context.Context, grants []*entities.RoleGrant) ([]identitydto.RoleGrantView, error) {
	accountIDs := make([]uuid.UUID, 0, len(grants))
	seenAccounts := make(map[uuid.UUID]struct{}, len(grants))
	for _, grant := range grants {
		if grant == nil {
			continue
		}
		if _, seen := seenAccounts[grant.AccountID]; !seen {
			seenAccounts[grant.AccountID] = struct{}{}
			accountIDs = append(accountIDs, grant.AccountID)
		}
	}
	accounts, err := uc.accounts.GetByIDs(ctx, accountIDs)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	emails := make(map[uuid.UUID]string, len(accounts))
	for _, account := range accounts {
		if account != nil {
			emails[account.ID] = account.Email
		}
	}

	branchNames := make(map[uuid.UUID]*string)
	views := make([]identitydto.RoleGrantView, 0, len(grants))
	for _, grant := range grants {
		if grant == nil {
			continue
		}
		var name *string
		if grant.BranchID != nil {
			if cached, ok := branchNames[*grant.BranchID]; ok {
				name = cached
			} else {
				branch, branchErr := uc.branchFor(ctx, grant.BranchID)
				if branchErr != nil {
					return nil, branchErr
				}
				name = branchName(branch)
				branchNames[*grant.BranchID] = name
			}
		}
		views = append(views, roleGrantView(grant, emails[grant.AccountID], name))
	}
	return views, nil
}

func roleGrantView(grant *entities.RoleGrant, email string, branchName *string) identitydto.RoleGrantView {
	return identitydto.RoleGrantView{
		ID:           grant.ID,
		AccountID:    grant.AccountID,
		AccountEmail: email,
		Role:         grant.RoleSlug,
		BranchID:     grant.BranchID,
		BranchName:   branchName,
		GrantedBy:    grant.GrantedBy,
		CreatedAt:    grant.CreatedAt,
		RevokedAt:    grant.RevokedAt,
		RevokedBy:    grant.RevokedBy,
		Reason:       grant.Reason,
	}
}

func branchName(branch *entities.Branch) *string {
	if branch == nil || strings.TrimSpace(branch.Name) == "" {
		return nil
	}
	name := branch.Name
	return &name
}
