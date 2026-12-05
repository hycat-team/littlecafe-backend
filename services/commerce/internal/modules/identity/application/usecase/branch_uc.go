package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// BranchUseCaseDeps is the explicit dependency set of branch administration.
type BranchUseCaseDeps struct {
	UnitOfWork sharedrepos.IUnitOfWork
	Branches   repositories.BranchRepository
	RoleGrants repositories.RoleGrantRepository
	Accounts   repositories.AccountRepository
	AuthState  ports.AuthStateStore
	Audit      appaudit.Recorder
	Now        func() time.Time
}

// BranchUseCase implements branch list/read/create/update/disable/enable.
type BranchUseCase struct {
	uow        sharedrepos.IUnitOfWork
	branches   repositories.BranchRepository
	roleGrants repositories.RoleGrantRepository
	accounts   repositories.AccountRepository
	authState  ports.AuthStateStore
	audit      *auditHelper
	now        func() time.Time
}

// NewBranchUseCase validates the dependency set.
func NewBranchUseCase(deps BranchUseCaseDeps) (*BranchUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: branch use case requires a unit of work")
	case deps.Branches == nil:
		return nil, errors.New("identity: branch use case requires a branch repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: branch use case requires a role grant repository")
	case deps.Accounts == nil:
		return nil, errors.New("identity: branch use case requires an account repository")
	case deps.Audit == nil:
		return nil, errors.New("identity: branch use case requires an audit recorder")
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &BranchUseCase{
		uow:        deps.UnitOfWork,
		branches:   deps.Branches,
		roleGrants: deps.RoleGrants,
		accounts:   deps.Accounts,
		authState:  deps.AuthState,
		audit:      newAuditHelper(deps.Audit),
		now:        now,
	}, nil
}

// List returns active branches by default; Admin may include disabled rows.
func (uc *BranchUseCase) List(ctx context.Context, includeDisabled bool, cursor string, limit int) (*identitydto.BranchPage, error) {
	var filter repositories.BranchFilter
	if !includeDisabled {
		status := constants.BranchStatusActive
		filter.Status = &status
	}
	result, err := uc.branches.List(ctx, filter, repositories.CursorPageRequest{Cursor: cursor, Limit: limit})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	views := make([]identitydto.BranchView, 0, len(result.Items))
	for _, branch := range result.Items {
		if branch != nil {
			views = append(views, branchView(branch))
		}
	}
	return &identitydto.BranchPage{Items: views, NextCursor: result.NextCursor, HasMore: result.HasMore}, nil
}

// Get returns one branch or 404.
func (uc *BranchUseCase) Get(ctx context.Context, branchID uuid.UUID) (*identitydto.BranchView, error) {
	branch, err := uc.branches.GetByID(ctx, branchID)
	if err != nil && branch != nil {
		return nil, apperror.Wrap(err)
	}
	if branch == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	view := branchView(branch)
	return &view, nil
}

// Create validates the immutable code, rejects duplicates and audits the row.
func (uc *BranchUseCase) Create(ctx context.Context, actorID uuid.UUID, req identitydto.CreateBranchRequest) (*identitydto.BranchView, error) {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	name := strings.TrimSpace(req.Name)
	if !validBranchCode(code) {
		return nil, apperror.NewBadRequest(i18n.ValidationDefault, i18n.FieldLabelKey("code"), "invalid")
	}
	if name == "" {
		return nil, apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("name"))
	}

	existing, err := uc.branches.GetByCode(ctx, code)
	if err != nil && existing != nil {
		return nil, apperror.Wrap(err)
	}
	if existing != nil {
		return nil, apperror.NewConflict(i18n.ErrorTitleConflict)
	}

	branch, err := entities.NewBranch(code, name, trimOptional(req.Address), trimOptional(req.Phone), &actorID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.branches.Create(txCtx, branch); createErr != nil {
			return createErr
		}
		return uc.audit.branchCreated(txCtx, actorID, branch.ID, branch.Code)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	view := branchView(branch)
	return &view, nil
}

// Update patches mutable details. The code is immutable and never read from the
// request.
func (uc *BranchUseCase) Update(ctx context.Context, actorID, branchID uuid.UUID, req identitydto.UpdateBranchRequest) (*identitydto.BranchView, error) {
	branch, err := uc.branches.GetByID(ctx, branchID)
	if err != nil && branch != nil {
		return nil, apperror.Wrap(err)
	}
	if branch == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}

	name := branch.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("name"))
		}
	}
	address := branch.Address
	if req.Address != nil {
		address = trimOptional(req.Address)
	}
	phone := branch.Phone
	if req.Phone != nil {
		phone = trimOptional(req.Phone)
	}

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if updateErr := uc.branches.UpdateDetails(txCtx, branchID, name, address, phone); updateErr != nil {
			return updateErr
		}
		return uc.audit.branchUpdated(txCtx, actorID, branchID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	branch.Name, branch.Address, branch.Phone = name, address, phone
	branch.UpdatedAt = uc.now()
	view := branchView(branch)
	return &view, nil
}

// Disable marks the branch DISABLED and bumps the token version of every account
// with an active grant there so branch-scoped access tokens fail immediately.
func (uc *BranchUseCase) Disable(ctx context.Context, actorID, branchID uuid.UUID, reason *string) (*identitydto.BranchView, error) {
	branch, err := uc.branches.GetByID(ctx, branchID)
	if err != nil && branch != nil {
		return nil, apperror.Wrap(err)
	}
	if branch == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if branch.Status == constants.BranchStatusDisabled {
		view := branchView(branch)
		return &view, nil
	}

	grants, err := uc.roleGrants.ListActiveByBranch(ctx, branchID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	now := uc.now()
	accountIDs := make([]uuid.UUID, 0, len(grants))
	seen := make(map[uuid.UUID]struct{}, len(grants))
	for _, grant := range grants {
		if grant == nil {
			continue
		}
		if _, ok := seen[grant.AccountID]; ok {
			continue
		}
		seen[grant.AccountID] = struct{}{}
		accountIDs = append(accountIDs, grant.AccountID)
	}

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if statusErr := uc.branches.SetStatus(txCtx, branchID, constants.BranchStatusDisabled, &now); statusErr != nil {
			return statusErr
		}
		for _, accountID := range accountIDs {
			if _, bumpErr := uc.accounts.IncrementTokenVersion(txCtx, accountID); bumpErr != nil {
				return bumpErr
			}
		}
		return uc.audit.branchDisabled(txCtx, actorID, branchID, reason)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	for _, accountID := range accountIDs {
		if err := uc.invalidateAuthState(ctx, accountID); err != nil {
			return nil, err
		}
	}
	branch.Status = constants.BranchStatusDisabled
	branch.DisabledAt = &now
	branch.UpdatedAt = now
	view := branchView(branch)
	return &view, nil
}

// Enable reactivates the branch. Grants were preserved and become effective
// again; users obtain fresh tokens on their next refresh or login.
func (uc *BranchUseCase) Enable(ctx context.Context, actorID, branchID uuid.UUID) (*identitydto.BranchView, error) {
	branch, err := uc.branches.GetByID(ctx, branchID)
	if err != nil && branch != nil {
		return nil, apperror.Wrap(err)
	}
	if branch == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if branch.Status == constants.BranchStatusActive {
		view := branchView(branch)
		return &view, nil
	}

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if statusErr := uc.branches.SetStatus(txCtx, branchID, constants.BranchStatusActive, nil); statusErr != nil {
			return statusErr
		}
		return uc.audit.branchEnabled(txCtx, actorID, branchID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	branch.Status = constants.BranchStatusActive
	branch.DisabledAt = nil
	branch.UpdatedAt = uc.now()
	view := branchView(branch)
	return &view, nil
}

func (uc *BranchUseCase) invalidateAuthState(ctx context.Context, accountID uuid.UUID) error {
	if uc.authState == nil {
		return nil
	}
	if err := uc.authState.Delete(ctx, accountID); err != nil {
		return apperror.NewServiceUnavailable(i18n.ErrorUpstreamUnavailable)
	}
	return nil
}

func branchView(branch *entities.Branch) identitydto.BranchView {
	return identitydto.BranchView{
		ID:         branch.ID,
		Code:       branch.Code,
		Name:       branch.Name,
		Address:    branch.Address,
		Phone:      branch.Phone,
		Status:     branch.Status,
		DisabledAt: branch.DisabledAt,
		CreatedAt:  branch.CreatedAt,
		UpdatedAt:  branch.UpdatedAt,
	}
}

func trimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func validBranchCode(code string) bool {
	if len(code) < 2 || len(code) > 50 {
		return false
	}
	for _, char := range code {
		if (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' {
			continue
		}
		return false
	}
	return true
}
