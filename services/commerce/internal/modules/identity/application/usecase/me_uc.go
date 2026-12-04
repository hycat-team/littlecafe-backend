package usecase

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/mapper"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"

	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/i18n"
)

const (
	profileDisplayNameMinLength = 2
	profileDisplayNameMaxLength = 100
)

// Optional + followed by 9-15 digits, mirroring the UpdateProfileRequest
// pattern in the HTTP contract.
var phonePattern = regexp.MustCompile(`^\+?[0-9]{9,15}$`)

// MeUseCaseDeps is the explicit dependency set of the self-service profile
// flow. Branch names are resolved for STAFF/MANAGER role claims.
type MeUseCaseDeps struct {
	Accounts   repositories.AccountRepository
	RoleGrants repositories.RoleGrantRepository
	Branches   repositories.BranchRepository
}

// MeUseCase reads and patches the authenticated account profile. Email is
// immutable in this feature.
type MeUseCase struct {
	accounts   repositories.AccountRepository
	roleGrants repositories.RoleGrantRepository
	branches   repositories.BranchRepository
}

// NewMeUseCase validates the dependency set.
func NewMeUseCase(deps MeUseCaseDeps) (*MeUseCase, error) {
	switch {
	case deps.Accounts == nil:
		return nil, errors.New("identity: me use case requires an account repository")
	case deps.RoleGrants == nil:
		return nil, errors.New("identity: me use case requires a role grant repository")
	case deps.Branches == nil:
		return nil, errors.New("identity: me use case requires a branch repository")
	}

	return &MeUseCase{
		accounts:   deps.Accounts,
		roleGrants: deps.RoleGrants,
		branches:   deps.Branches,
	}, nil
}

// GetProfile returns the authenticated account with its active role claims.
func (uc *MeUseCase) GetProfile(ctx context.Context, accountID uuid.UUID) (*identitydto.AccountProfile, error) {
	account, err := uc.loadAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return uc.profileFor(ctx, account)
}

// UpdateProfile patches displayName and/or phone. A nil field keeps the current
// value; email cannot be changed through this payload.
func (uc *MeUseCase) UpdateProfile(ctx context.Context, accountID uuid.UUID, req identitydto.UpdateProfileRequest) (*identitydto.AccountProfile, error) {
	account, err := uc.loadAccount(ctx, accountID)
	if err != nil {
		return nil, err
	}

	displayName, phone, err := mergeProfilePatch(account, req)
	if err != nil {
		return nil, err
	}
	if err := uc.accounts.UpdateProfile(ctx, account.ID, displayName, phone); err != nil {
		return nil, apperror.Wrap(err)
	}

	updated, err := uc.loadAccount(ctx, account.ID)
	if err != nil {
		return nil, err
	}
	return uc.profileFor(ctx, updated)
}

func (uc *MeUseCase) loadAccount(ctx context.Context, accountID uuid.UUID) (*entities.Account, error) {
	account, err := uc.accounts.GetByID(ctx, accountID)
	if err != nil && account != nil {
		return nil, apperror.Wrap(err)
	}
	if account == nil {
		return nil, newInvalidCredentials()
	}
	return account, nil
}

// profileFor resolves the active grants and branch display names, then maps the
// account to the public profile payload.
func (uc *MeUseCase) profileFor(ctx context.Context, account *entities.Account) (*identitydto.AccountProfile, error) {
	grants, err := uc.roleGrants.ListActiveByAccount(ctx, account.ID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	grants = activeRoleGrants(grants)

	branchNames := make(map[uuid.UUID]string)
	for _, grant := range grants {
		if grant.BranchID == nil {
			continue
		}
		if _, loaded := branchNames[*grant.BranchID]; loaded {
			continue
		}
		branch, err := uc.branches.GetByID(ctx, *grant.BranchID)
		if err != nil {
			return nil, apperror.Wrap(err)
		}
		if branch != nil {
			branchNames[*grant.BranchID] = branch.Name
		}
	}

	profile := mapper.AccountProfileFromAccount(account, grants, branchNames)
	return &profile, nil
}

func mergeProfilePatch(account *entities.Account, req identitydto.UpdateProfileRequest) (string, *string, error) {
	if req.DisplayName == nil && req.Phone == nil {
		return "", nil, apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("name"))
	}

	displayName := account.DisplayName
	if req.DisplayName != nil {
		displayName = strings.TrimSpace(*req.DisplayName)
		if displayName == "" {
			return "", nil, apperror.NewBadRequest(i18n.ValidationRequired, i18n.FieldLabelKey("name"))
		}
		length := utf8.RuneCountInString(displayName)
		if length < profileDisplayNameMinLength {
			return "", nil, apperror.NewBadRequest(
				i18n.ValidationMin,
				i18n.FieldLabelKey("name"),
				strconv.Itoa(profileDisplayNameMinLength),
			)
		}
		if length > profileDisplayNameMaxLength {
			return "", nil, apperror.NewBadRequest(
				i18n.ValidationMaxStr,
				i18n.FieldLabelKey("name"),
				strconv.Itoa(profileDisplayNameMaxLength),
			)
		}
	}

	phone := account.Phone
	if req.Phone != nil {
		trimmed := strings.TrimSpace(*req.Phone)
		if trimmed == "" {
			// PATCH uses the empty string as the explicit clear signal; a nil
			// field keeps the current value.
			phone = nil
		} else {
			if !phonePattern.MatchString(trimmed) {
				return "", nil, apperror.NewBadRequest(
					i18n.ValidationParamInvalid,
					i18n.FieldLabelKey("phoneNumber"),
				)
			}
			phone = &trimmed
		}
	}

	return displayName, phone, nil
}
