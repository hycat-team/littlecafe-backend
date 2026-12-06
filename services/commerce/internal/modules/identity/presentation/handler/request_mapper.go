package handler

import (
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func registerRequestFromOpenAPI(body openapi.RegisterGuardianJSONRequestBody) identitydto.RegisterRequest {
	return identitydto.RegisterRequest{
		Email:       body.Email,
		Password:    body.Password,
		DisplayName: body.DisplayName,
		Phone:       body.Phone,
	}
}

func confirmRegistrationOTPRequestFromOpenAPI(body openapi.ConfirmRegistrationOtpJSONRequestBody) identitydto.ConfirmRegistrationOTPRequest {
	return identitydto.ConfirmRegistrationOTPRequest{
		RegistrationID: body.RegistrationId,
		Email:          optionalEmail(body.Email),
		OTPCode:        body.OtpCode,
	}
}

func resendRegistrationOTPRequestFromOpenAPI(body openapi.ResendRegistrationOtpJSONRequestBody) identitydto.ResendRegistrationOTPRequest {
	return identitydto.ResendRegistrationOTPRequest{
		RegistrationID: body.RegistrationId,
		Email:          optionalEmail(body.Email),
	}
}

func loginRequestFromOpenAPI(body openapi.LoginJSONRequestBody) identitydto.LoginRequest {
	return identitydto.LoginRequest{
		Email:    body.Email,
		Password: body.Password,
	}
}

func googleExchangeRequestFromOpenAPI(body openapi.GoogleExchangeJSONRequestBody) identitydto.GoogleExchangeRequest {
	return identitydto.GoogleExchangeRequest{
		Code:         body.Code,
		RedirectURI:  body.RedirectUri,
		CodeVerifier: body.CodeVerifier,
	}
}

func googleUnlinkConfirmRequestFromOpenAPI(body openapi.ConfirmGoogleUnlinkJSONRequestBody) identitydto.GoogleUnlinkConfirmRequest {
	return identitydto.GoogleUnlinkConfirmRequest{OTPCode: body.OtpCode}
}

func updateProfileRequestFromOpenAPI(body openapi.UpdateMyAccountJSONRequestBody) identitydto.UpdateProfileRequest {
	return identitydto.UpdateProfileRequest{
		DisplayName: body.DisplayName,
		Phone:       body.Phone,
	}
}

func forgotPasswordRequestFromOpenAPI(body openapi.ForgotPasswordJSONRequestBody) identitydto.ForgotPasswordRequest {
	return identitydto.ForgotPasswordRequest{Email: string(body.Email)}
}

func confirmForgotPasswordOTPRequestFromOpenAPI(body openapi.ConfirmForgotPasswordOtpJSONRequestBody) identitydto.ConfirmForgotPasswordOTPRequest {
	return identitydto.ConfirmForgotPasswordOTPRequest{
		Email:   string(body.Email),
		OTPCode: body.OtpCode,
	}
}

func resendForgotPasswordOTPRequestFromOpenAPI(body openapi.ResendForgotPasswordOtpJSONRequestBody) identitydto.ResendForgotPasswordOTPRequest {
	return identitydto.ResendForgotPasswordOTPRequest{Email: string(body.Email)}
}

func resetPasswordRequestFromOpenAPI(body openapi.ResetPasswordJSONRequestBody) identitydto.ResetPasswordRequest {
	return identitydto.ResetPasswordRequest{
		ResetToken:       body.ResetToken,
		NewPassword:      body.NewPassword,
		LogoutAllDevices: body.LogoutAllDevices != nil && *body.LogoutAllDevices,
	}
}

func changePasswordRequestFromOpenAPI(body openapi.ChangePasswordJSONRequestBody) identitydto.ChangePasswordRequest {
	return identitydto.ChangePasswordRequest{
		CurrentPassword:  body.CurrentPassword,
		NewPassword:      body.NewPassword,
		LogoutAllDevices: body.LogoutAllDevices != nil && *body.LogoutAllDevices,
	}
}

func createChildRequestFromOpenAPI(body openapi.CreateChildJSONRequestBody) identitydto.CreateChildRequest {
	return identitydto.CreateChildRequest{
		Nickname:    body.Nickname,
		DateOfBirth: body.DateOfBirth.Time,
		Gender:      constants.Gender(body.Gender),
	}
}

func updateChildRequestFromOpenAPI(body openapi.UpdateChildJSONRequestBody) identitydto.UpdateChildRequest {
	var dob *time.Time
	if body.DateOfBirth != nil {
		value := body.DateOfBirth.Time
		dob = &value
	}
	var gender *constants.Gender
	if body.Gender != nil {
		value := constants.Gender(*body.Gender)
		gender = &value
	}
	return identitydto.UpdateChildRequest{
		Nickname:    body.Nickname,
		DateOfBirth: dob,
		Gender:      gender,
	}
}

func acceptGuardianInviteRequestFromOpenAPI(body openapi.AcceptGuardianInviteJSONRequestBody) identitydto.AcceptGuardianInviteRequest {
	return identitydto.AcceptGuardianInviteRequest{Code: body.Code}
}

func createAccountInviteRequestFromOpenAPI(body openapi.CreateAccountInviteJSONRequestBody) identitydto.CreateAccountInviteRequest {
	return identitydto.CreateAccountInviteRequest{
		Email:    string(body.Email),
		Role:     roleslug.RoleSlug(body.Role),
		BranchID: uuid.UUID(body.BranchId),
	}
}

func acceptAccountInviteRequestFromOpenAPI(body openapi.AcceptAccountInviteJSONRequestBody) identitydto.AcceptAccountInviteRequest {
	return identitydto.AcceptAccountInviteRequest{
		Token:       body.Token,
		DisplayName: body.DisplayName,
		Password:    body.Password,
		Phone:       body.Phone,
	}
}

func grantRoleRequestFromOpenAPI(body openapi.GrantRoleJSONRequestBody) identitydto.GrantRoleRequest {
	var branchID *uuid.UUID
	if body.BranchId != nil {
		id := uuid.UUID(*body.BranchId)
		branchID = &id
	}
	return identitydto.GrantRoleRequest{
		Email:    string(body.Email),
		Role:     roleslug.RoleSlug(body.Role),
		BranchID: branchID,
		Reason:   body.Reason,
	}
}

func revokeRoleGrantRequestFromOpenAPI(body openapi.RevokeRoleGrantJSONRequestBody) identitydto.RevokeRoleGrantRequest {
	return identitydto.RevokeRoleGrantRequest{Reason: body.Reason}
}

func createBranchRequestFromOpenAPI(body openapi.CreateBranchJSONRequestBody) identitydto.CreateBranchRequest {
	return identitydto.CreateBranchRequest{
		Code:    body.Code,
		Name:    body.Name,
		Address: body.Address,
		Phone:   body.Phone,
	}
}

func updateBranchRequestFromOpenAPI(body openapi.UpdateBranchJSONRequestBody) identitydto.UpdateBranchRequest {
	return identitydto.UpdateBranchRequest{
		Name:    body.Name,
		Address: body.Address,
		Phone:   body.Phone,
	}
}

func optionalEmail(value *string) *string {
	return value
}
