package grpc

import (
	"github.com/hycat-team/littlecafe-backend/contracts/proto/identity/v1"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

func accountStatusToProto(status constants.AccountStatus) identityv1.AccountStatus {
	switch status {
	case constants.AccountStatusActive:
		return identityv1.AccountStatus_ACCOUNT_STATUS_ACTIVE
	case constants.AccountStatusDisabled:
		return identityv1.AccountStatus_ACCOUNT_STATUS_DISABLED
	default:
		return identityv1.AccountStatus_ACCOUNT_STATUS_UNSPECIFIED
	}
}

func branchStatusToProto(status constants.BranchStatus) identityv1.BranchStatus {
	switch status {
	case constants.BranchStatusActive:
		return identityv1.BranchStatus_BRANCH_STATUS_ACTIVE
	case constants.BranchStatusDisabled:
		return identityv1.BranchStatus_BRANCH_STATUS_DISABLED
	default:
		return identityv1.BranchStatus_BRANCH_STATUS_UNSPECIFIED
	}
}

func childStatusToProto(status constants.ChildStatus) identityv1.ChildStatus {
	switch status {
	case constants.ChildStatusActive:
		return identityv1.ChildStatus_CHILD_STATUS_ACTIVE
	case constants.ChildStatusDeleted:
		return identityv1.ChildStatus_CHILD_STATUS_DELETED
	default:
		return identityv1.ChildStatus_CHILD_STATUS_UNSPECIFIED
	}
}

func genderToProto(gender constants.Gender) identityv1.Gender {
	switch gender {
	case constants.GenderMale:
		return identityv1.Gender_GENDER_MALE
	case constants.GenderFemale:
		return identityv1.Gender_GENDER_FEMALE
	case constants.GenderOther:
		return identityv1.Gender_GENDER_OTHER
	default:
		return identityv1.Gender_GENDER_UNSPECIFIED
	}
}

func accountSummary(account *entities.Account) *identityv1.AccountSummary {
	return &identityv1.AccountSummary{
		Id:          account.ID.String(),
		DisplayName: account.DisplayName,
		Status:      accountStatusToProto(account.Status),
	}
}

func branchSummary(branch *entities.Branch) *identityv1.BranchSummary {
	return &identityv1.BranchSummary{
		Id:     branch.ID.String(),
		Code:   branch.Code,
		Name:   branch.Name,
		Status: branchStatusToProto(branch.Status),
	}
}

func childSnapshot(child *entities.ChildProfile) *identityv1.ChildSnapshot {
	return &identityv1.ChildSnapshot{
		Id:          child.ID.String(),
		Nickname:    child.Nickname,
		DateOfBirth: child.DateOfBirth.Format("2006-01-02"),
		Gender:      genderToProto(child.Gender),
		Status:      childStatusToProto(child.Status),
	}
}
