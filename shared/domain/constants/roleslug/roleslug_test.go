package roleslug

import "testing"

func TestRoleSlugValues(t *testing.T) {
	cases := []struct {
		name string
		role RoleSlug
		want string
	}{
		{"guardian", Guardian, "GUARDIAN"},
		{"staff", Staff, "STAFF"},
		{"manager", Manager, "MANAGER"},
		{"admin", Admin, "ADMIN"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if string(tc.role) != tc.want {
				t.Fatalf("role = %q, want %q", tc.role, tc.want)
			}
			if !tc.role.IsValid() {
				t.Fatalf("%q must be a valid role", tc.role)
			}
		})
	}
}

func TestRoleSlugRejectsLegacyUserAndUnknownValues(t *testing.T) {
	for _, role := range []RoleSlug{"USER", "", "GUEST", "SUPER_ADMIN"} {
		if role.IsValid() {
			t.Fatalf("%q must not be a valid role", role)
		}
	}
}

func TestRoleSlugBranchScope(t *testing.T) {
	cases := []struct {
		role   RoleSlug
		scoped bool
	}{
		{Guardian, false},
		{Staff, true},
		{Manager, true},
		{Admin, false},
	}

	for _, tc := range cases {
		t.Run(string(tc.role), func(t *testing.T) {
			if got := tc.role.IsBranchScoped(); got != tc.scoped {
				t.Fatalf("IsBranchScoped(%q) = %v, want %v", tc.role, got, tc.scoped)
			}
		})
	}
}
