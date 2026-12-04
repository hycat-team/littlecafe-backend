package mapper

import (
	"testing"
	"time"

	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestMaskEmail(t *testing.T) {
	cases := map[string]string{
		"guardian@example.com": "g***@example.com",
		"  a@b.co  ":           "a***@b.co",
		"@example.com":         "***",
		"no-at-sign":           "***",
		"user@":                "***",
		"":                     "***",
	}
	for input, want := range cases {
		if got := MaskEmail(input); got != want {
			t.Fatalf("MaskEmail(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRegisterAcceptedFromRegistration(t *testing.T) {
	now := time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)
	data := ports.RegistrationData{
		RegistrationID:    uuid.New(),
		Email:             "guardian@example.com",
		OTPExpiresAt:      now.Add(15 * time.Minute),
		ResendAvailableAt: now.Add(30 * time.Second),
	}
	accepted := RegisterAcceptedFromRegistration(data, now)
	if accepted.RegistrationID != data.RegistrationID || accepted.MaskedEmail != "g***@example.com" {
		t.Fatalf("accepted = %+v", accepted)
	}
	if accepted.OTPExpiresInSeconds != 900 || accepted.ResendAvailableInSeconds != 30 {
		t.Fatalf("remaining seconds = %+v", accepted)
	}

	expired := RegisterAcceptedFromRegistration(data, now.Add(20*time.Minute))
	if expired.OTPExpiresInSeconds != 0 || expired.ResendAvailableInSeconds != 0 {
		t.Fatalf("past deadlines must clamp to zero: %+v", expired)
	}
}

func TestRegistrationStatusFromData(t *testing.T) {
	now := time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)
	data := ports.RegistrationData{
		RegistrationID: uuid.New(),
		Email:          "guardian@example.com",
		OTPExpiresAt:   now.Add(time.Minute),
	}
	pending := RegistrationStatusFromData(data, now)
	if pending.Status != identitydto.RegistrationStatePending {
		t.Fatalf("pending status = %q", pending.Status)
	}
	expired := RegistrationStatusFromData(data, now.Add(time.Minute))
	if expired.Status != identitydto.RegistrationStateExpired {
		t.Fatalf("expired status = %q", expired.Status)
	}
}

func TestTokenResponseFromIssue(t *testing.T) {
	branchID := uuid.New()
	account := &entities.Account{
		Email:       "guardian@example.com",
		DisplayName: "Guardian One",
		Phone:       nil,
	}
	account.ID = uuid.New()
	grant, err := entities.NewRoleGrant(account.ID, roleslug.Staff, &branchID, nil, nil)
	if err != nil {
		t.Fatalf("NewRoleGrant: %v", err)
	}
	access := &ports.IssuedAccessToken{Token: "access", ExpiresIn: 1500 * time.Millisecond}
	refresh := &ports.IssuedRefreshToken{Token: "refresh", ExpiresIn: 30 * time.Minute}
	response := TokenResponseFromIssue(account, []*entities.RoleGrant{grant}, access, refresh)
	if response.TokenType != "Bearer" || response.AccessToken != "access" || response.RefreshToken != "refresh" {
		t.Fatalf("response = %+v", response)
	}
	if response.AccessTokenExpiresInSeconds != 2 || response.RefreshTokenExpiresInSeconds != 1800 {
		t.Fatalf("expiry seconds = %+v", response)
	}
	if response.Account.ID != account.ID || len(response.Account.Roles) != 1 || *response.Account.Roles[0].BranchID != branchID {
		t.Fatalf("account = %+v", response.Account)
	}

	empty := TokenResponseFromIssue(nil, nil, nil, nil)
	if empty.TokenType != "Bearer" || empty.Account.ID != uuid.Nil || empty.AccessToken != "" {
		t.Fatalf("empty response = %+v", empty)
	}
}

func TestAccountProfileFromAccount(t *testing.T) {
	branchID := uuid.New()
	account := &entities.Account{
		Email:       "guardian@example.com",
		DisplayName: "Guardian One",
		Phone:       nil,
		Status:      constants.AccountStatusActive,
	}
	account.ID = uuid.New()
	account.CreatedAt = time.Date(2026, time.December, 4, 10, 0, 0, 0, time.UTC)
	account.UpdatedAt = account.CreatedAt

	active, _ := entities.NewRoleGrant(account.ID, roleslug.Staff, &branchID, nil, nil)
	revokedAt := time.Now().UTC()
	revoked, _ := entities.NewRoleGrant(account.ID, roleslug.Guardian, nil, nil, nil)
	revoked.RevokedAt = &revokedAt

	profile := AccountProfileFromAccount(account, []*entities.RoleGrant{active, revoked, nil}, map[uuid.UUID]string{branchID: "Branch A"})
	if profile.ID != account.ID || len(profile.Roles) != 1 {
		t.Fatalf("profile = %+v", profile)
	}
	if profile.Roles[0].BranchName == nil || *profile.Roles[0].BranchName != "Branch A" {
		t.Fatalf("branch name = %+v", profile.Roles[0].BranchName)
	}

	empty := AccountProfileFromAccount(nil, nil, nil)
	if empty.ID != uuid.Nil || len(empty.Roles) != 0 {
		t.Fatalf("empty profile = %+v", empty)
	}
}

func TestDurationSeconds(t *testing.T) {
	if got := durationSeconds(0); got != 0 {
		t.Fatalf("durationSeconds(0) = %d", got)
	}
	if got := durationSeconds(1500 * time.Millisecond); got != 2 {
		t.Fatalf("durationSeconds(1.5s) = %d, want 2", got)
	}
}
