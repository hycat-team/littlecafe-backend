package constants

import (
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func TestAccountStatusIsValid(t *testing.T) {
	for _, status := range []AccountStatus{AccountStatusActive, AccountStatusDisabled} {
		if !status.IsValid() {
			t.Fatalf("%q must be a valid account status", status)
		}
	}
	if AccountStatus("").IsValid() || AccountStatus("UNKNOWN").IsValid() {
		t.Fatal("unknown account statuses must be invalid")
	}
}

func TestBranchStatusIsValid(t *testing.T) {
	for _, status := range []BranchStatus{BranchStatusActive, BranchStatusDisabled} {
		if !status.IsValid() {
			t.Fatalf("%q must be a valid branch status", status)
		}
	}
	if BranchStatus("").IsValid() || BranchStatus("UNKNOWN").IsValid() {
		t.Fatal("unknown branch statuses must be invalid")
	}
}

func TestChildStatusIsValid(t *testing.T) {
	for _, status := range []ChildStatus{ChildStatusActive, ChildStatusDeleted} {
		if !status.IsValid() {
			t.Fatalf("%q must be a valid child status", status)
		}
	}
	if ChildStatus("").IsValid() || ChildStatus("UNKNOWN").IsValid() {
		t.Fatal("unknown child statuses must be invalid")
	}
}

func TestInviteStatusIsValid(t *testing.T) {
	for _, status := range []InviteStatus{InviteStatusPending, InviteStatusAccepted, InviteStatusRevoked} {
		if !status.IsValid() {
			t.Fatalf("%q must be a valid invite status", status)
		}
	}
	if InviteStatus("").IsValid() || InviteStatus("UNKNOWN").IsValid() {
		t.Fatal("unknown invite statuses must be invalid")
	}
}

func TestGenderIsValid(t *testing.T) {
	for _, gender := range []Gender{GenderMale, GenderFemale, GenderOther, GenderUnspecified} {
		if !gender.IsValid() {
			t.Fatalf("%q must be a valid gender", gender)
		}
	}
	if Gender("").IsValid() || Gender("UNKNOWN").IsValid() {
		t.Fatal("unknown genders must be invalid")
	}
}

func TestIdentityProviderIsValid(t *testing.T) {
	if !IdentityProviderGoogle.IsValid() {
		t.Fatal("GOOGLE must be a valid identity provider")
	}
	if IdentityProvider("").IsValid() || IdentityProvider("APPLE").IsValid() {
		t.Fatal("unknown providers must be invalid")
	}
}

func TestRoleHelpers(t *testing.T) {
	if !IsInvitableRole(roleslug.Staff) || !IsInvitableRole(roleslug.Manager) {
		t.Fatal("STAFF and MANAGER must be invitable")
	}
	if IsInvitableRole(roleslug.Guardian) || IsInvitableRole(roleslug.Admin) || IsInvitableRole("UNKNOWN") {
		t.Fatal("GUARDIAN, ADMIN and unknown roles must not be invitable")
	}

	branchID := uuid.New()
	cases := []struct {
		name     string
		role     roleslug.RoleSlug
		branchID *uuid.UUID
		want     bool
	}{
		{name: "staff with branch", role: roleslug.Staff, branchID: &branchID, want: true},
		{name: "staff without branch", role: roleslug.Staff, want: false},
		{name: "manager with branch", role: roleslug.Manager, branchID: &branchID, want: true},
		{name: "manager without branch", role: roleslug.Manager, want: false},
		{name: "guardian without branch", role: roleslug.Guardian, want: true},
		{name: "guardian with branch", role: roleslug.Guardian, branchID: &branchID, want: false},
		{name: "admin without branch", role: roleslug.Admin, want: true},
		{name: "admin with branch", role: roleslug.Admin, branchID: &branchID, want: false},
		{name: "unknown role", role: "UNKNOWN", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValidRoleBranch(tc.role, tc.branchID); got != tc.want {
				t.Fatalf("IsValidRoleBranch(%q, %v) = %v, want %v", tc.role, tc.branchID, got, tc.want)
			}
		})
	}
}
