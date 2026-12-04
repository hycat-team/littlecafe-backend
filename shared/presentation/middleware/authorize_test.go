package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
)

func newAuthorizeEngine(setup gin.HandlerFunc, authorize gin.HandlerFunc, pattern string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(GlobalErrorHandler(stubLogger{}, "production"))
	if setup != nil {
		engine.Use(setup)
	}
	engine.GET(pattern, authorize, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return engine
}

func authContext(roles []contextutils.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		contextutils.SetAuth(c, uuid.New(), "user@example.com", roles, "token")
		c.Next()
	}
}

func roleWithBranch(role roleslug.RoleSlug, branch uuid.UUID) contextutils.Role {
	return contextutils.Role{Slug: role, BranchID: &branch}
}

func TestRolesAuthorize(t *testing.T) {
	branch := uuid.New()
	manager := []contextutils.Role{roleWithBranch(roleslug.Manager, branch)}

	cases := []struct {
		name   string
		roles  []contextutils.Role
		allow  []roleslug.RoleSlug
		status int
	}{
		{"matching role", manager, []roleslug.RoleSlug{roleslug.Admin, roleslug.Manager}, http.StatusOK},
		{"no matching role", manager, []roleslug.RoleSlug{roleslug.Admin}, http.StatusForbidden},
		{"empty allow list", manager, nil, http.StatusForbidden},
		{"anonymous", nil, []roleslug.RoleSlug{roleslug.Guardian}, http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var setup gin.HandlerFunc
			if tc.roles != nil || tc.name != "anonymous" {
				setup = authContext(tc.roles)
			}
			engine := newAuthorizeEngine(setup, RolesAuthorize(tc.allow...), "/test")

			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestRolesAuthorizeReadsRolesFromContext(t *testing.T) {
	setup := func(c *gin.Context) {
		contextutils.SetAuth(c, uuid.New(), "", []contextutils.Role{{Slug: roleslug.Guardian}}, "token")
		c.Next()
	}

	engine := newAuthorizeEngine(setup, RolesAuthorize(roleslug.Guardian), "/test")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestBranchAuthorize(t *testing.T) {
	branchA := uuid.New()
	branchB := uuid.New()

	cases := []struct {
		name   string
		roles  []contextutils.Role
		path   string
		status int
	}{
		{
			name:   "manager exact branch",
			roles:  []contextutils.Role{roleWithBranch(roleslug.Manager, branchA)},
			path:   "/branches/" + branchA.String(),
			status: http.StatusOK,
		},
		{
			name:   "manager other branch",
			roles:  []contextutils.Role{roleWithBranch(roleslug.Manager, branchA)},
			path:   "/branches/" + branchB.String(),
			status: http.StatusForbidden,
		},
		{
			name:   "staff exact branch",
			roles:  []contextutils.Role{roleWithBranch(roleslug.Staff, branchA)},
			path:   "/branches/" + branchA.String(),
			status: http.StatusOK,
		},
		{
			name:   "admin bypasses branch grant",
			roles:  []contextutils.Role{{Slug: roleslug.Admin}},
			path:   "/branches/" + branchB.String(),
			status: http.StatusOK,
		},
		{
			name:   "admin still gets a validation error",
			roles:  []contextutils.Role{{Slug: roleslug.Admin}},
			path:   "/branches/not-a-uuid",
			status: http.StatusBadRequest,
		},
		{
			name:   "guardian has no branch access",
			roles:  []contextutils.Role{{Slug: roleslug.Guardian}},
			path:   "/branches/" + branchA.String(),
			status: http.StatusForbidden,
		},
		{
			name:   "malformed branch id",
			roles:  []contextutils.Role{roleWithBranch(roleslug.Manager, branchA)},
			path:   "/branches/not-a-uuid",
			status: http.StatusBadRequest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine := newAuthorizeEngine(authContext(tc.roles), BranchAuthorize("branchId"), "/branches/:branchId")
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestBranchAuthorizeFallsBackToQuery(t *testing.T) {
	branch := uuid.New()
	engine := newAuthorizeEngine(
		authContext([]contextutils.Role{roleWithBranch(roleslug.Manager, branch)}),
		BranchAuthorize("branchId"),
		"/branches",
	)

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/branches?branchId="+branch.String(), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

func TestBranchAuthorizeSetsAndSupportsMultipleBranches(t *testing.T) {
	branchA := uuid.New()
	branchB := uuid.New()
	roles := []contextutils.Role{
		roleWithBranch(roleslug.Manager, branchA),
		roleWithBranch(roleslug.Staff, branchB),
	}

	gin.SetMode(gin.TestMode)
	for _, branch := range []uuid.UUID{branchA, branchB} {
		engine := gin.New()
		engine.Use(GlobalErrorHandler(stubLogger{}, "production"))
		engine.Use(authContext(roles))
		engine.GET("/branches/:branchId", BranchAuthorize("branchId"), func(c *gin.Context) {
			got, ok := contextutils.GetBranchId(c)
			if !ok || got != branch {
				t.Errorf("branch = %v, ok = %v", got, ok)
			}
			c.Status(http.StatusOK)
		})

		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/branches/"+branch.String(), nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("branch %s status = %d, want 200", branch, rec.Code)
		}
	}
}

func TestBranchAuthorizeRequiresBranchID(t *testing.T) {
	engine := newAuthorizeEngine(
		authContext([]contextutils.Role{roleWithBranch(roleslug.Manager, uuid.New())}),
		BranchAuthorize("branchId"),
		"/branches",
	)

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/branches", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestBranchAuthorizeRequiresAuthentication(t *testing.T) {
	engine := newAuthorizeEngine(nil, BranchAuthorize("branchId"), "/branches/:branchId")

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/branches/"+uuid.NewString(), nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
