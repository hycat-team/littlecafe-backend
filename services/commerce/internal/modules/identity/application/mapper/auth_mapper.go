package mapper

import (
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
)

// MaskEmail hides the local part except its first character, for example
// "n***@gmail.com". It never returns the full address.
func MaskEmail(email string) string {
	trimmed := strings.TrimSpace(email)
	at := strings.LastIndex(trimmed, "@")
	if at <= 0 || at == len(trimmed)-1 {
		return "***"
	}
	local := []rune(trimmed[:at])
	if len(local) == 0 {
		return "***"
	}
	return string(local[0]) + "***@" + trimmed[at+1:]
}

// RegisterAcceptedFromRegistration maps the pending registration to the 202
// body. The caller passes the same clock used to create the registration so
// the remaining seconds are consistent in tests.
func RegisterAcceptedFromRegistration(data ports.RegistrationData, now time.Time) dto.RegisterAccepted {
	return dto.RegisterAccepted{
		RegistrationID:           data.RegistrationID,
		MaskedEmail:              MaskEmail(data.Email),
		OTPExpiresInSeconds:      remainingSeconds(data.OTPExpiresAt, now),
		ResendAvailableInSeconds: remainingSeconds(data.ResendAvailableAt, now),
	}
}

// RegistrationStatusFromData derives PENDING/EXPIRED from the OTP expiry.
func RegistrationStatusFromData(data ports.RegistrationData, now time.Time) dto.RegistrationStatus {
	state := dto.RegistrationStatePending
	if !now.Before(data.OTPExpiresAt) {
		state = dto.RegistrationStateExpired
	}
	return dto.RegistrationStatus{
		RegistrationID:           data.RegistrationID,
		Status:                   state,
		MaskedEmail:              MaskEmail(data.Email),
		OTPExpiresInSeconds:      remainingSeconds(data.OTPExpiresAt, now),
		ResendAvailableInSeconds: remainingSeconds(data.ResendAvailableAt, now),
	}
}

// TokenResponseFromIssue maps a confirmed account, its active grants and the
// issued credentials to the auto-login response.
func TokenResponseFromIssue(
	account *entities.Account,
	grants []*entities.RoleGrant,
	access *ports.IssuedAccessToken,
	refresh *ports.IssuedRefreshToken,
) dto.TokenResponse {
	claims := RoleClaimsFromGrants(grants)
	roles := make([]dto.AccountRole, 0, len(claims))
	for _, claim := range claims {
		roles = append(roles, dto.AccountRole{
			Role:     claim.Role,
			BranchID: claim.BranchID,
		})
	}

	response := dto.TokenResponse{
		TokenType: "Bearer",
		Account: dto.TokenAccount{
			Roles: roles,
		},
	}
	if account != nil {
		response.Account.ID = account.ID
		response.Account.Email = account.Email
		response.Account.DisplayName = account.DisplayName
		response.Account.Phone = account.Phone
	}
	if access != nil {
		response.AccessToken = access.Token
		response.AccessTokenExpiresInSeconds = durationSeconds(access.ExpiresIn)
	}
	if refresh != nil {
		response.RefreshToken = refresh.Token
		response.RefreshTokenExpiresInSeconds = durationSeconds(refresh.ExpiresIn)
	}
	return response
}

// AccountProfileFromAccount maps an account, its active grants and the branch
// display names resolved for branch-scoped grants to the me profile payload.
// Revoked grants are ignored defensively; callers normally pass the result of
// ListActiveByAccount.
func AccountProfileFromAccount(
	account *entities.Account,
	grants []*entities.RoleGrant,
	branchNames map[uuid.UUID]string,
) dto.AccountProfile {
	profile := dto.AccountProfile{
		Roles: make([]dto.AccountRole, 0, len(grants)),
	}
	if account != nil {
		profile.ID = account.ID
		profile.Email = account.Email
		profile.DisplayName = account.DisplayName
		profile.Phone = account.Phone
		profile.Status = account.Status
		profile.CreatedAt = account.CreatedAt
		profile.UpdatedAt = account.UpdatedAt
	}

	for _, grant := range grants {
		if grant == nil || !grant.IsActive() {
			continue
		}
		role := dto.AccountRole{
			Role:     grant.RoleSlug,
			BranchID: grant.BranchID,
		}
		if grant.BranchID != nil {
			if name, ok := branchNames[*grant.BranchID]; ok {
				role.BranchName = &name
			}
		}
		profile.Roles = append(profile.Roles, role)
	}
	return profile
}

func remainingSeconds(deadline, now time.Time) int {
	return durationSeconds(deadline.Sub(now))
}

func durationSeconds(duration time.Duration) int {
	if duration <= 0 {
		return 0
	}
	return int(math.Ceil(duration.Seconds()))
}
