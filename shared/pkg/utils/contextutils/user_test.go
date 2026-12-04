package contextutils

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
)

func newContext() *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	return c
}

func roleBranch(id uuid.UUID) *uuid.UUID {
	return &id
}

func TestGetUserId(t *testing.T) {
	c := newContext()
	if _, err := GetUserId(c); err == nil {
		t.Fatal("expected an error when the context has no user")
	}

	want := uuid.New()
	c.Set(CtxUserId, want)
	if got, err := GetUserId(c); err != nil || got != want {
		t.Fatalf("GetUserId = %v, %v", got, err)
	}

	c.Set(CtxUserId, want.String())
	if got, err := GetUserId(c); err != nil || got != want {
		t.Fatalf("GetUserId from string = %v, %v", got, err)
	}

	c.Set(CtxUserId, "not-a-uuid")
	if _, err := GetUserId(c); err == nil {
		t.Fatal("expected an error for an invalid string")
	}

	c.Set(CtxUserId, 42)
	if _, err := GetUserId(c); err == nil {
		t.Fatal("expected an error for an unsupported type")
	}
}

func TestGetUserIdOptional(t *testing.T) {
	c := newContext()
	if got := GetUserIdOptional(c); got != uuid.Nil {
		t.Fatalf("missing = %v", got)
	}

	want := uuid.New()
	c.Set(CtxUserId, want)
	if got := GetUserIdOptional(c); got != want {
		t.Fatalf("uuid = %v", got)
	}

	c.Set(CtxUserId, want.String())
	if got := GetUserIdOptional(c); got != want {
		t.Fatalf("string = %v", got)
	}

	c.Set(CtxUserId, "bad")
	if got := GetUserIdOptional(c); got != uuid.Nil {
		t.Fatalf("invalid string = %v", got)
	}

	c.Set(CtxUserId, 1)
	if got := GetUserIdOptional(c); got != uuid.Nil {
		t.Fatalf("unsupported = %v", got)
	}
}

func TestGetEmail(t *testing.T) {
	c := newContext()
	if _, err := GetEmail(c); err == nil {
		t.Fatal("expected an error when missing")
	}

	c.Set(CtxEmail, "guardian@example.com")
	if got, err := GetEmail(c); err != nil || got != "guardian@example.com" {
		t.Fatalf("GetEmail = %q, %v", got, err)
	}

	c.Set(CtxEmail, 1)
	if _, err := GetEmail(c); err == nil {
		t.Fatal("expected an error for an unsupported type")
	}
}

func TestGetRoles(t *testing.T) {
	c := newContext()
	if _, err := GetRoles(c); err == nil {
		t.Fatal("expected an error when missing")
	}

	branch := uuid.New()
	roles := []Role{
		{Slug: roleslug.Guardian},
		{Slug: roleslug.Manager, BranchID: roleBranch(branch)},
	}
	c.Set(CtxRoles, roles)

	got, err := GetRoles(c)
	if err != nil {
		t.Fatalf("GetRoles: %v", err)
	}
	if len(got) != 2 || got[0].Slug != roleslug.Guardian || got[1].BranchID == nil || *got[1].BranchID != branch {
		t.Fatalf("GetRoles = %+v", got)
	}

	got[0].Slug = roleslug.Admin
	if roles[0].Slug != roleslug.Guardian {
		t.Fatal("GetRoles must return a copy")
	}

	c.Set(CtxRoles, []string{"ADMIN"})
	if _, err := GetRoles(c); err == nil {
		t.Fatal("expected an error for an unsupported type")
	}
}

func TestGetBranchId(t *testing.T) {
	c := newContext()
	if got, ok := GetBranchId(c); ok || got != uuid.Nil {
		t.Fatalf("missing = %v, %v", got, ok)
	}

	want := uuid.New()
	c.Set(CtxBranchId, want)
	if got, ok := GetBranchId(c); !ok || got != want {
		t.Fatalf("GetBranchId = %v, %v", got, ok)
	}

	c.Set(CtxBranchId, want.String())
	if got, ok := GetBranchId(c); !ok || got != want {
		t.Fatalf("GetBranchId from string = %v, %v", got, ok)
	}

	c.Set(CtxBranchId, &want)
	if got, ok := GetBranchId(c); !ok || got != want {
		t.Fatalf("GetBranchId from pointer = %v, %v", got, ok)
	}

	c.Set(CtxBranchId, (*uuid.UUID)(nil))
	if got, ok := GetBranchId(c); ok || got != uuid.Nil {
		t.Fatalf("GetBranchId from nil pointer = %v, %v", got, ok)
	}

	c.Set(CtxBranchId, "bad")
	if _, ok := GetBranchId(c); ok {
		t.Fatal("invalid string must not be accepted")
	}

	c.Set(CtxBranchId, 1)
	if _, ok := GetBranchId(c); ok {
		t.Fatal("unsupported type must not be accepted")
	}
}

func TestRequireBranchId(t *testing.T) {
	c := newContext()
	if _, err := RequireBranchId(c); err == nil {
		t.Fatal("expected an error when missing")
	}

	want := uuid.New()
	c.Set(CtxBranchId, want)
	if got, err := RequireBranchId(c); err != nil || got != want {
		t.Fatalf("RequireBranchId = %v, %v", got, err)
	}
}

func TestGetBranchIdOptional(t *testing.T) {
	c := newContext()
	if got := GetBranchIdOptional(c); got != uuid.Nil {
		t.Fatalf("missing = %v", got)
	}

	want := uuid.New()
	c.Set(CtxBranchId, want)
	if got := GetBranchIdOptional(c); got != want {
		t.Fatalf("branch = %v", got)
	}

	c.Set(CtxBranchId, "bad")
	if got := GetBranchIdOptional(c); got != uuid.Nil {
		t.Fatalf("invalid = %v", got)
	}
}

func TestSetAuth(t *testing.T) {
	c := newContext()
	userID := uuid.New()
	branch := uuid.New()
	roles := []Role{{Slug: roleslug.Staff, BranchID: roleBranch(branch)}}

	SetAuth(c, userID, "staff@example.com", roles, "access-token")

	if got, err := GetUserId(c); err != nil || got != userID {
		t.Fatalf("user = %v, %v", got, err)
	}
	if got, err := GetEmail(c); err != nil || got != "staff@example.com" {
		t.Fatalf("email = %q, %v", got, err)
	}
	if _, ok := GetBranchId(c); ok {
		t.Fatal("SetAuth must not set a branch scope")
	}
	if got, err := GetAccessToken(c); err != nil || got != "access-token" {
		t.Fatalf("token = %q, %v", got, err)
	}

	gotRoles, err := GetRoles(c)
	if err != nil || len(gotRoles) != 1 || gotRoles[0].Slug != roleslug.Staff {
		t.Fatalf("roles = %+v, %v", gotRoles, err)
	}

	roles[0].Slug = roleslug.Admin
	gotRoles, _ = GetRoles(c)
	if gotRoles[0].Slug != roleslug.Staff {
		t.Fatal("SetAuth must copy the roles slice")
	}
}

func TestSetBranchId(t *testing.T) {
	c := newContext()
	want := uuid.New()
	SetBranchId(c, want)
	if got, ok := GetBranchId(c); !ok || got != want {
		t.Fatalf("SetBranchId = %v, %v", got, ok)
	}
}

func TestRoleHelpers(t *testing.T) {
	branch := uuid.New()
	other := uuid.New()
	roles := []Role{
		{Slug: roleslug.Guardian},
		{Slug: roleslug.Manager, BranchID: roleBranch(branch)},
	}

	if !HasRole(roles, roleslug.Manager) {
		t.Fatal("HasRole must find MANAGER")
	}
	if HasRole(roles, roleslug.Admin) {
		t.Fatal("HasRole must not find ADMIN")
	}
	if !HasBranchRole(roles, branch) {
		t.Fatal("HasBranchRole must find the manager grant")
	}
	if HasBranchRole(roles, other) {
		t.Fatal("HasBranchRole must reject another branch")
	}
	if HasBranchRole(roles, uuid.Nil) {
		t.Fatal("HasBranchRole must reject the nil branch")
	}
}

func TestGetAccessToken(t *testing.T) {
	c := newContext()
	if _, err := GetAccessToken(c); err == nil {
		t.Fatal("expected an error when missing")
	}

	c.Set(CtxAccessToken, "token")
	if got, err := GetAccessToken(c); err != nil || got != "token" {
		t.Fatalf("GetAccessToken = %q, %v", got, err)
	}

	c.Set(CtxAccessToken, 1)
	if _, err := GetAccessToken(c); err == nil {
		t.Fatal("expected an error for an unsupported type")
	}
}
