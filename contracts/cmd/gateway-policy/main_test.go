package main

import (
	"os"
	"path/filepath"
	"testing"
)

func loadPolicy(t *testing.T) *policyDocument {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "openapi", "components.yaml"))
	if err != nil {
		t.Fatalf("read OpenAPI: %v", err)
	}
	doc, err := buildPolicy(raw)
	if err != nil {
		t.Fatalf("buildPolicy: %v", err)
	}
	return doc
}

func findPolicy(doc *policyDocument, method, path string) (policyOperation, bool) {
	for _, operation := range doc.Operations {
		if operation.Method == method && operation.Path == path {
			return operation, true
		}
	}
	return policyOperation{}, false
}

func TestPolicyClassification(t *testing.T) {
	doc := loadPolicy(t)

	cases := []struct {
		method string
		path   string
		mode   string
	}{
		{"POST", "/identity/auth/register", "public"},
		{"GET", "/identity/branches", "optional"},
		{"POST", "/identity/account-invites/accept", "optional"},
	}
	for _, tc := range cases {
		operation, ok := findPolicy(doc, tc.method, tc.path)
		if !ok {
			t.Fatalf("exception not found for %s %s", tc.method, tc.path)
		}
		if operation.Mode != tc.mode {
			t.Fatalf("%s %s mode = %q, want %q", tc.method, tc.path, operation.Mode, tc.mode)
		}
	}
}

func TestPolicyDefaultIsRequired(t *testing.T) {
	doc := loadPolicy(t)
	if doc.Default != "required" {
		t.Fatalf("default = %q, want required", doc.Default)
	}
	for _, operation := range doc.Operations {
		if operation.Mode != "public" && operation.Mode != "optional" {
			t.Fatalf("%s %s mode = %q, only public/optional exceptions may be listed",
				operation.Method, operation.Path, operation.Mode)
		}
	}
	for _, tc := range []struct {
		method string
		path   string
	}{
		{"POST", "/identity/auth/logout"},
		{"GET", "/identity/accounts/me"},
		{"POST", "/identity/branches"},
	} {
		if operation, ok := findPolicy(doc, tc.method, tc.path); ok {
			t.Fatalf("required operation %s %s must be omitted, got mode %q",
				tc.method, tc.path, operation.Mode)
		}
	}
}

func TestPolicyPathPattern(t *testing.T) {
	doc := loadPolicy(t)
	operation, ok := findPolicy(doc, "GET", "/identity/branches/{branchId}")
	if !ok {
		t.Fatal("public branch lookup is missing from the policy")
	}
	if operation.Pattern != `^/api/v1/identity/branches/[^/]+$` {
		t.Fatalf("pattern = %q", operation.Pattern)
	}
}

func TestPolicyPublicSurface(t *testing.T) {
	doc := loadPolicy(t)
	want := map[string]string{
		"GET /_internal_auth_state/":                        "public",
		"GET /api/v1/health":                                "public",
		"GET /docs":                                         "public",
		"POST /identity/account-invites/accept":             "optional",
		"POST /identity/auth/forgot-password":               "public",
		"POST /identity/auth/forgot-password/confirm-otp":   "public",
		"POST /identity/auth/forgot-password/resend-otp":    "public",
		"POST /identity/auth/google/exchange":               "public",
		"POST /identity/auth/login":                         "public",
		"POST /identity/auth/refresh":                       "optional",
		"POST /identity/auth/register":                      "public",
		"POST /identity/auth/register/confirm-otp":          "public",
		"POST /identity/auth/register/resend-otp":           "public",
		"GET /identity/auth/registrations/{registrationId}": "public",
		"POST /identity/auth/reset-password":                "public",
		"GET /identity/branches":                            "optional",
		"GET /identity/branches/{branchId}":                 "public",
		"GET /order/menu":                                   "public",
		"GET /order/pickup-slots":                           "public",
	}

	got := make(map[string]string, len(doc.Operations))
	for _, operation := range doc.Operations {
		key := operation.Method + " " + operation.Path
		got[key] = operation.Mode
	}
	if len(got) != len(want) {
		t.Fatalf("policy exceptions = %d, want %d", len(got), len(want))
	}
	for key, mode := range want {
		gotMode, ok := got[key]
		if !ok {
			t.Fatalf("missing public/optional exception %q", key)
		}
		if gotMode != mode {
			t.Fatalf("%s mode = %q, want %q", key, gotMode, mode)
		}
	}
	for key := range got {
		if _, ok := want[key]; !ok {
			t.Fatalf("unexpected public/optional exception %q; review the OpenAPI security block", key)
		}
	}
}
