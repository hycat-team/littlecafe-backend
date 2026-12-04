package handler

import (
	"github.com/hycat-team/littlecafe-backend/contracts/openapi"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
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
		Code:        body.Code,
		RedirectURI: body.RedirectUri,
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

func optionalEmail(value *string) *string {
	return value
}
