package usecase

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	identityerrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/errors"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	appaudit "github.com/hycat-team/littlecafe-backend/shared/application/audit"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

// ChildUseCaseDeps is the explicit dependency set of the Guardian child flows.
type ChildUseCaseDeps struct {
	UnitOfWork sharedrepos.IUnitOfWork
	Accounts   repositories.AccountRepository
	Children   repositories.ChildProfileRepository
	Links      repositories.GuardianLinkRepository
	Audit      appaudit.Recorder
	Now        func() time.Time
}

// ChildUseCase implements list/create/read/update for linked Guardians.
type ChildUseCase struct {
	uow      sharedrepos.IUnitOfWork
	accounts repositories.AccountRepository
	children repositories.ChildProfileRepository
	links    repositories.GuardianLinkRepository
	audit    *auditHelper
	now      func() time.Time
}

// NewChildUseCase validates the dependency set.
func NewChildUseCase(deps ChildUseCaseDeps) (*ChildUseCase, error) {
	switch {
	case deps.UnitOfWork == nil:
		return nil, errors.New("identity: child use case requires a unit of work")
	case deps.Accounts == nil:
		return nil, errors.New("identity: child use case requires an account repository")
	case deps.Children == nil:
		return nil, errors.New("identity: child use case requires a child repository")
	case deps.Links == nil:
		return nil, errors.New("identity: child use case requires a guardian link repository")
	case deps.Audit == nil:
		return nil, errors.New("identity: child use case requires an audit recorder")
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &ChildUseCase{
		uow:      deps.UnitOfWork,
		accounts: deps.Accounts,
		children: deps.Children,
		links:    deps.Links,
		audit:    newAuditHelper(deps.Audit),
		now:      now,
	}, nil
}

// List returns the children linked to the authenticated Guardian.
func (uc *ChildUseCase) List(ctx context.Context, guardianID uuid.UUID, cursor string, limit int) (*identitydto.ChildPage, error) {
	result, err := uc.children.ListByGuardian(ctx, guardianID, repositories.CursorPageRequest{Cursor: cursor, Limit: limit})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	views := make([]identitydto.ChildView, 0, len(result.Items))
	for _, child := range result.Items {
		if child != nil {
			views = append(views, childView(child, nil))
		}
	}
	return &identitydto.ChildPage{Items: views, NextCursor: result.NextCursor, HasMore: result.HasMore}, nil
}

// Create validates the Guardian phone gate and creates the profile and its
// first active GuardianLink in one transaction.
func (uc *ChildUseCase) Create(ctx context.Context, guardianID uuid.UUID, req identitydto.CreateChildRequest) (*identitydto.ChildView, error) {
	guardian, err := uc.accounts.GetByID(ctx, guardianID)
	if err != nil && guardian != nil {
		return nil, apperror.Wrap(err)
	}
	if guardian == nil {
		return nil, apperror.NewUnauthorized(i18n.ErrorAuthRequired)
	}
	if guardian.Phone == nil || strings.TrimSpace(*guardian.Phone) == "" {
		return nil, identityerrors.NewGuardianPhoneRequired()
	}

	nickname, dob, err := validateChildFields(req.Nickname, req.DateOfBirth, req.Gender)
	if err != nil {
		return nil, err
	}
	child, err := entities.NewChildProfile(nickname, dob, req.Gender, guardianID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	link, err := entities.NewGuardianLink(guardianID, child.ID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	err = uc.uow.Execute(ctx, func(txCtx context.Context) error {
		if createErr := uc.children.Create(txCtx, child); createErr != nil {
			return createErr
		}
		if createErr := uc.links.Create(txCtx, link); createErr != nil {
			return createErr
		}
		return uc.audit.childCreated(txCtx, guardianID, child.ID, link.ID)
	})
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	view := childView(child, []*entities.GuardianLink{link})
	return &view, nil
}

// Get requires an active GuardianLink; Admin and Staff have no child read path.
func (uc *ChildUseCase) Get(ctx context.Context, guardianID, childID uuid.UUID) (*identitydto.ChildView, error) {
	if err := uc.requireLink(ctx, guardianID, childID); err != nil {
		return nil, err
	}
	child, err := uc.children.GetByID(ctx, childID)
	if err != nil && child != nil {
		return nil, apperror.Wrap(err)
	}
	if child == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}
	links, err := uc.links.ListByChild(ctx, childID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	view := childView(child, links)
	return &view, nil
}

// Update patches mutable child fields when the Guardian still has an active
// link.
func (uc *ChildUseCase) Update(ctx context.Context, guardianID, childID uuid.UUID, req identitydto.UpdateChildRequest) (*identitydto.ChildView, error) {
	if err := uc.requireLink(ctx, guardianID, childID); err != nil {
		return nil, err
	}
	child, err := uc.children.GetByID(ctx, childID)
	if err != nil && child != nil {
		return nil, apperror.Wrap(err)
	}
	if child == nil {
		return nil, apperror.NewNotFound(i18n.ErrorTitleNotFound)
	}

	nickname := child.Nickname
	if req.Nickname != nil {
		nickname = strings.TrimSpace(*req.Nickname)
	}
	dob := child.DateOfBirth
	if req.DateOfBirth != nil {
		dob = *req.DateOfBirth
	}
	gender := child.Gender
	if req.Gender != nil {
		gender = *req.Gender
	}
	nickname, dob, err = validateChildFields(nickname, dob, gender)
	if err != nil {
		return nil, err
	}
	if err := uc.children.UpdateDetails(ctx, childID, nickname, dob, gender); err != nil {
		return nil, apperror.Wrap(err)
	}
	child.Nickname, child.DateOfBirth, child.Gender = nickname, dob, gender
	child.UpdatedAt = uc.now()
	links, err := uc.links.ListByChild(ctx, childID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	view := childView(child, links)
	return &view, nil
}

func (uc *ChildUseCase) requireLink(ctx context.Context, guardianID, childID uuid.UUID) error {
	active, err := uc.links.ExistsActive(ctx, guardianID, childID)
	if err != nil {
		return apperror.Wrap(err)
	}
	if !active {
		return apperror.NewForbidden(i18n.ErrorForbiddenAccess)
	}
	return nil
}

func validateChildFields(nickname string, dob time.Time, gender constants.Gender) (string, time.Time, error) {
	nickname = strings.TrimSpace(nickname)
	if length := utf8.RuneCountInString(nickname); length < 1 || length > 50 {
		return "", time.Time{}, apperror.NewBadRequest(i18n.ValidationMin, i18n.FieldLabelKey("nickname"), "1")
	}
	if !gender.IsValid() {
		return "", time.Time{}, apperror.NewBadRequest(i18n.ValidationOneOf, i18n.FieldLabelKey("gender"), "MALE,FEMALE,OTHER,UNSPECIFIED")
	}
	dob = time.Date(dob.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, time.UTC)
	today := time.Now().UTC()
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if dob.After(today) {
		return "", time.Time{}, identityerrors.NewChildDateOfBirthFuture()
	}
	return nickname, dob, nil
}

func childView(child *entities.ChildProfile, links []*entities.GuardianLink) identitydto.ChildView {
	views := make([]identitydto.GuardianLinkView, 0, len(links))
	for _, link := range links {
		if link == nil {
			continue
		}
		status := constants.GuardianLinkStatusActive
		if link.RevokedAt != nil {
			status = constants.GuardianLinkStatusRevoked
		}
		views = append(views, identitydto.GuardianLinkView{
			LinkID:     link.ID,
			ChildID:    link.ChildID,
			GuardianID: link.GuardianID,
			Status:     status,
			CreatedAt:  link.CreatedAt,
			RevokedAt:  link.RevokedAt,
		})
	}
	return identitydto.ChildView{
		ID:            child.ID,
		Nickname:      child.Nickname,
		DateOfBirth:   child.DateOfBirth,
		Gender:        child.Gender,
		Status:        child.Status,
		CreatedAt:     child.CreatedAt,
		GuardianLinks: views,
	}
}
