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
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/id"
)

// GuardianInviteCooldown is the minimum interval between invite codes for one
// child. The contract only requires rate limiting; one minute mirrors the OTP
// cooldown and keeps repeated code creation bounded.
const GuardianInviteCooldown = time.Minute

// GuardianLinkUseCaseDeps is the explicit dependency set of invite/link flows.
type GuardianLinkUseCaseDeps struct {
	UnitOfWork sharedrepos.IUnitOfWork
	Children   repositories.ChildProfileRepository
	Links      repositories.GuardianLinkRepository
	Invites    ports.GuardianInviteStore
	Audit      appaudit.Recorder
	InviteTTL  time.Duration
	Now        func() time.Time
}

// GuardianLinkUseCase implements Guardian invites, accept and link revoke.
type GuardianLinkUseCase struct {
	uow      sharedrepos.IUnitOfWork
	children repositories.ChildProfileRepository
	links    repositories.GuardianLinkRepository
	invites  ports.GuardianInviteStore
	audit    *auditHelper
	ttl      time.Duration
	now      func() time.Time
}

// NewGuardianLinkUseCase validates the dependency set.
func NewGuardianLinkUseCase(deps GuardianLinkUseCaseDeps) (*GuardianLinkUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: guardian link use case requires a unit of work")
	case deps.Children == nil:
		return nil, errors.New("identity: guardian link use case requires a child repository")
	case deps.Links == nil:
		return nil, errors.New("identity: guardian link use case requires a guardian link repository")
	case deps.Invites == nil:
		return nil, errors.New("identity: guardian link use case requires a guardian invite store")
	case deps.Audit == nil:
		return nil, errors.New("identity: guardian link use case requires an audit recorder")
	case deps.InviteTTL <= 0:
		return nil, errors.New("identity: guardian link use case requires a positive invite TTL")
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &GuardianLinkUseCase{
		uow:      deps.UnitOfWork,
		children: deps.Children,
		links:    deps.Links,
		invites:  deps.Invites,
		audit:    newAuditHelper(deps.Audit),
		ttl:      deps.InviteTTL,
		now:      now,
	}, nil
}

// CreateInvite issues a one-time invite code for a child the Guardian is linked
// to. The code lives only in Redis for the configured TTL.
func (uc *GuardianLinkUseCase) CreateInvite(ctx context.Context, guardianID, childID uuid.UUID) (*identitydto.GuardianInviteView, error) {
	if err := uc.requireLink(ctx, guardianID, childID); err != nil {
		return nil, err
	}
	child, err := uc.children.GetByID(ctx, childID)
	if err != nil && child != nil {
		return nil, apperror.Wrap(err)
	}
	if child == nil || !child.IsActive() {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}

	inCooldown, err := uc.invites.InCooldown(ctx, childID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if inCooldown {
		return nil, apperror.NewTooManyRequest(i18n.ErrorRateLimitExceeded)
	}

	code, err := id.New()
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	expiresAt := uc.now().Add(uc.ttl)
	if err := uc.invites.Save(ctx, code.String(), ports.GuardianInviteData{ChildID: childID, CreatedBy: guardianID}, uc.ttl); err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := uc.invites.StartCooldown(ctx, childID, GuardianInviteCooldown); err != nil {
		return nil, apperror.Wrap(err)
	}
	return &identitydto.GuardianInviteView{Code: code.String(), ExpiresAt: expiresAt}, nil
}

// AcceptInvite consumes the one-time code and creates an active GuardianLink.
func (uc *GuardianLinkUseCase) AcceptInvite(ctx context.Context, guardianID uuid.UUID, code string) (*identitydto.GuardianLinkView, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("code"))
	}
	data, err := uc.invites.Take(ctx, code)
	if err != nil {
		if errors.Is(err, ports.ErrGuardianInviteNotFound) {
			return nil, identityerrors.NewInviteInvalid()
		}
		return nil, apperror.Wrap(err)
	}

	child, err := uc.children.GetByID(ctx, data.ChildID)
	if err != nil && child != nil {
		return nil, apperror.Wrap(err)
	}
	if child == nil || !child.IsActive() {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	exists, err := uc.links.ExistsActive(ctx, guardianID, child.ID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if exists {
		return nil, identityerrors.NewGuardianLinkConflict()
	}

	link, err := entities.NewGuardianLink(guardianID, child.ID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.links.Create(txCtx, link); createErr != nil {
			return createErr
		}
		return uc.audit.guardianLinkCreated(txCtx, guardianID, child.ID, link.ID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	view := identitydto.GuardianLinkView{
		LinkID:     link.ID,
		ChildID:    child.ID,
		GuardianID: guardianID,
		Status:     constants.GuardianLinkStatusActive,
		CreatedAt:  link.CreatedAt,
	}
	return &view, nil
}

// RevokeLink revokes a link owned by the Guardian or, for Admin, any link by ID.
// Admin never reads the ChildProfile.
func (uc *GuardianLinkUseCase) RevokeLink(ctx context.Context, actor Actor, childID, linkID uuid.UUID) error {
	link, err := uc.links.GetByID(ctx, linkID)
	if err != nil && link != nil {
		return apperror.Wrap(err)
	}
	if link == nil || link.ChildID != childID {
		return apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	if !actor.Has(roleslug.Admin) {
		if !actor.Has(roleslug.Guardian) || link.GuardianID != actor.AccountID {
			return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
		}
	}
	if link.RevokedAt != nil {
		return nil
	}

	now := uc.now()
	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		revoked, revokeErr := uc.links.Revoke(txCtx, linkID, now)
		if revokeErr != nil {
			return revokeErr
		}
		if !revoked {
			return nil
		}
		return uc.audit.guardianLinkRevoked(txCtx, actor.AccountID, childID, linkID)
	})
	if err != nil {
		return apperror.Wrap(err)
	}
	return nil
}

func (uc *GuardianLinkUseCase) requireLink(ctx context.Context, guardianID, childID uuid.UUID) error {
	active, err := uc.links.ExistsActive(ctx, guardianID, childID)
	if err != nil {
		return apperror.Wrap(err)
	}
	if !active {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	return nil
}
