package handler

import (
	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	openapi_types "github.com/oapi-codegen/runtime/types"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
)

func toOpenAPIRegisterAccepted(value identitydto.RegisterAccepted) openapi.RegisterAccepted {
	return openapi.RegisterAccepted{
		MaskedEmail:              value.MaskedEmail,
		OtpExpiresInSeconds:      value.OTPExpiresInSeconds,
		RegistrationId:           openapi_types.UUID(value.RegistrationID),
		ResendAvailableInSeconds: value.ResendAvailableInSeconds,
	}
}

func toOpenAPIRegistrationStatus(value identitydto.RegistrationStatus) openapi.RegistrationStatus {
	return openapi.RegistrationStatus{
		MaskedEmail:              value.MaskedEmail,
		OtpExpiresInSeconds:      value.OTPExpiresInSeconds,
		RegistrationId:           openapi_types.UUID(value.RegistrationID),
		ResendAvailableInSeconds: value.ResendAvailableInSeconds,
		Status:                   openapi.RegistrationState(value.Status),
	}
}

func toOpenAPITokenResponse(value identitydto.TokenResponse) openapi.TokenResponse {
	tokenType := value.TokenType
	if tokenType == "" {
		tokenType = "Bearer"
	}
	return openapi.TokenResponse{
		AccessToken:                  value.AccessToken,
		AccessTokenExpiresInSeconds:  value.AccessTokenExpiresInSeconds,
		Account:                      toOpenAPITokenAccount(value.Account),
		RefreshToken:                 value.RefreshToken,
		RefreshTokenExpiresInSeconds: value.RefreshTokenExpiresInSeconds,
		TokenType:                    openapi.TokenResponseTokenType(tokenType),
	}
}

func toOpenAPITokenAccount(value identitydto.TokenAccount) openapi.TokenAccount {
	return openapi.TokenAccount{
		DisplayName: value.DisplayName,
		Email:       openapi_types.Email(value.Email),
		Id:          value.ID,
		Phone:       value.Phone,
		Roles:       toOpenAPIAccountRoles(value.Roles),
	}
}

func toOpenAPIAccountSummary(value identitydto.AdminAccountView) openapi.AccountSummary {
	return openapi.AccountSummary{
		Id:          openapi_types.UUID(value.ID),
		Email:       openapi_types.Email(value.Email),
		DisplayName: value.DisplayName,
		Phone:       value.Phone,
		Status:      openapi.AccountStatus(value.Status),
		Roles:       toOpenAPIAccountRoles(value.Roles),
		CreatedAt:   value.CreatedAt,
	}
}

func toOpenAPIAccountPage(value identitydto.AdminAccountPage) openapi.AccountPage {
	items := make([]openapi.AccountSummary, 0, len(value.Items))
	for _, item := range value.Items {
		items = append(items, toOpenAPIAccountSummary(item))
	}
	return openapi.AccountPage{Items: items, Page: value.Page, Limit: value.Limit, TotalItems: value.TotalItems}
}

func toOpenAPIAccountDetail(value identitydto.AdminAccountView) openapi.AccountDetail {
	grants := make([]openapi.RoleGrant, 0, len(value.RoleGrants))
	for _, grant := range value.RoleGrants {
		grants = append(grants, toOpenAPIRoleGrant(grant))
	}
	return openapi.AccountDetail{
		Id:           openapi_types.UUID(value.ID),
		Email:        openapi_types.Email(value.Email),
		DisplayName:  value.DisplayName,
		Phone:        value.Phone,
		Status:       openapi.AccountStatus(value.Status),
		Roles:        toOpenAPIAccountRoles(value.Roles),
		CreatedAt:    value.CreatedAt,
		UpdatedAt:    value.UpdatedAt,
		GoogleLinked: value.GoogleLinked,
		RoleGrants:   grants,
	}
}

func toOpenAPIAccountInvite(value identitydto.AccountInviteView) openapi.AccountInvite {
	return openapi.AccountInvite{
		Id:         openapi_types.UUID(value.ID),
		Email:      openapi_types.Email(value.Email),
		Role:       openapi.StaffRole(value.Role),
		BranchId:   openapi_types.UUID(value.BranchID),
		InvitedBy:  openapi_types.UUID(value.InvitedBy),
		Status:     openapi.AccountInviteStatus(value.Status),
		ExpiresAt:  value.ExpiresAt,
		AcceptedAt: value.AcceptedAt,
		CreatedAt:  value.CreatedAt,
	}
}

func toOpenAPIAccountInvitePage(value identitydto.AccountInvitePage) openapi.AccountInvitePage {
	items := make([]openapi.AccountInvite, 0, len(value.Items))
	for _, item := range value.Items {
		items = append(items, toOpenAPIAccountInvite(item))
	}
	return openapi.AccountInvitePage{Items: items, Page: value.Page, Limit: value.Limit, TotalItems: value.TotalItems}
}

func toOpenAPIAccountInviteAcceptance(value identitydto.AccountInviteAcceptance) openapi.AccountInviteAcceptance {
	return openapi.AccountInviteAcceptance{
		InviteId:       openapi_types.UUID(value.InviteID),
		AccountId:      openapi_types.UUID(value.AccountID),
		AccountCreated: value.AccountCreated,
		Role:           openapi.StaffRole(value.Role),
		BranchId:       openapi_types.UUID(value.BranchID),
	}
}

func toOpenAPIChildSummary(value identitydto.ChildView) openapi.ChildSummary {
	return openapi.ChildSummary{
		Id:          openapi_types.UUID(value.ID),
		Nickname:    value.Nickname,
		DateOfBirth: openapi_types.Date{Time: value.DateOfBirth},
		Gender:      openapi.Gender(value.Gender),
		Status:      openapi.ChildStatus(value.Status),
		CreatedAt:   value.CreatedAt,
	}
}

func toOpenAPIChildDetail(value identitydto.ChildView) openapi.ChildDetail {
	links := make([]openapi.GuardianLinkSummary, 0, len(value.GuardianLinks))
	for _, link := range value.GuardianLinks {
		links = append(links, openapi.GuardianLinkSummary{
			LinkId:     openapi_types.UUID(link.LinkID),
			GuardianId: openapi_types.UUID(link.GuardianID),
			Status:     openapi.GuardianLinkStatus(link.Status),
			CreatedAt:  link.CreatedAt,
			RevokedAt:  link.RevokedAt,
		})
	}
	return openapi.ChildDetail{
		Id:            openapi_types.UUID(value.ID),
		Nickname:      value.Nickname,
		DateOfBirth:   openapi_types.Date{Time: value.DateOfBirth},
		Gender:        openapi.Gender(value.Gender),
		Status:        openapi.ChildStatus(value.Status),
		CreatedAt:     value.CreatedAt,
		GuardianLinks: links,
	}
}

func toOpenAPIChildPage(value identitydto.ChildPage) openapi.ChildPage {
	items := make([]openapi.ChildSummary, 0, len(value.Items))
	for _, item := range value.Items {
		items = append(items, toOpenAPIChildSummary(item))
	}
	var nextCursor *string
	if value.NextCursor != "" {
		cursor := value.NextCursor
		nextCursor = &cursor
	}
	return openapi.ChildPage{Items: items, NextCursor: nextCursor, HasMore: value.HasMore}
}

func toOpenAPIGuardianLink(value identitydto.GuardianLinkView) openapi.GuardianLink {
	return openapi.GuardianLink{
		Id:         openapi_types.UUID(value.LinkID),
		ChildId:    openapi_types.UUID(value.ChildID),
		GuardianId: openapi_types.UUID(value.GuardianID),
		CreatedAt:  value.CreatedAt,
	}
}

func toOpenAPIGuardianInvite(value identitydto.GuardianInviteView) openapi.GuardianInvite {
	return openapi.GuardianInvite{Code: value.Code, ExpiresAt: value.ExpiresAt}
}

func toOpenAPIRoleGrant(value identitydto.RoleGrantView) openapi.RoleGrant {
	var branchID *openapi_types.UUID
	if value.BranchID != nil {
		id := openapi_types.UUID(*value.BranchID)
		branchID = &id
	}
	var grantedBy *openapi_types.UUID
	if value.GrantedBy != nil {
		id := openapi_types.UUID(*value.GrantedBy)
		grantedBy = &id
	}
	var revokedBy *openapi_types.UUID
	if value.RevokedBy != nil {
		id := openapi_types.UUID(*value.RevokedBy)
		revokedBy = &id
	}
	return openapi.RoleGrant{
		Id:           openapi_types.UUID(value.ID),
		AccountId:    openapi_types.UUID(value.AccountID),
		AccountEmail: openapi_types.Email(value.AccountEmail),
		Role:         openapi.Role(value.Role),
		BranchId:     branchID,
		BranchName:   value.BranchName,
		GrantedBy:    grantedBy,
		CreatedAt:    value.CreatedAt,
		RevokedAt:    value.RevokedAt,
		RevokedBy:    revokedBy,
		Reason:       value.Reason,
	}
}

func toOpenAPIRoleGrantPage(value identitydto.RoleGrantPage) openapi.RoleGrantPage {
	items := make([]openapi.RoleGrant, 0, len(value.Items))
	for _, item := range value.Items {
		items = append(items, toOpenAPIRoleGrant(item))
	}
	return openapi.RoleGrantPage{
		Items:      items,
		Page:       value.Page,
		Limit:      value.Limit,
		TotalItems: value.TotalItems,
	}
}

func toOpenAPIBranch(value identitydto.BranchView) openapi.Branch {
	return openapi.Branch{
		Id:         openapi_types.UUID(value.ID),
		Code:       value.Code,
		Name:       value.Name,
		Address:    value.Address,
		Phone:      value.Phone,
		Status:     openapi.BranchStatus(value.Status),
		DisabledAt: value.DisabledAt,
		CreatedAt:  value.CreatedAt,
		UpdatedAt:  value.UpdatedAt,
	}
}

func toOpenAPIBranchPage(value identitydto.BranchPage) openapi.BranchPage {
	items := make([]openapi.Branch, 0, len(value.Items))
	for _, item := range value.Items {
		items = append(items, toOpenAPIBranch(item))
	}
	var nextCursor *string
	if value.NextCursor != "" {
		cursor := value.NextCursor
		nextCursor = &cursor
	}
	return openapi.BranchPage{Items: items, NextCursor: nextCursor, HasMore: value.HasMore}
}

func toOpenAPIResetTokenResponse(value identitydto.ResetTokenResponse) openapi.ResetTokenResponse {
	return openapi.ResetTokenResponse{
		ResetToken:       value.ResetToken,
		ExpiresInSeconds: value.ExpiresInSeconds,
	}
}

func toOpenAPIAccountProfile(value identitydto.AccountProfile) openapi.AccountProfile {
	return openapi.AccountProfile{
		CreatedAt:   value.CreatedAt,
		DisplayName: value.DisplayName,
		Email:       openapi_types.Email(value.Email),
		Id:          value.ID,
		Phone:       value.Phone,
		Roles:       toOpenAPIAccountRoles(value.Roles),
		Status:      openapi.AccountStatus(value.Status),
		UpdatedAt:   value.UpdatedAt,
	}
}

func toOpenAPIAccountRoles(values []identitydto.AccountRole) []openapi.AccountRole {
	roles := make([]openapi.AccountRole, 0, len(values))
	for _, value := range values {
		roles = append(roles, openapi.AccountRole{
			BranchId:   value.BranchID,
			BranchName: value.BranchName,
			Role:       openapi.Role(value.Role),
		})
	}
	return roles
}
