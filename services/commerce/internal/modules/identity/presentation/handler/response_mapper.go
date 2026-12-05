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
