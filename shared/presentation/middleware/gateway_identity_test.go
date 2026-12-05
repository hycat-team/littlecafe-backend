package middleware

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
)

const testGatewayToken = "gateway-secret"

func gatewayRoles(t *testing.T, claims []gatewayRoleClaim) string {
	t.Helper()
	raw, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal roles: %v", err)
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func gatewayEngine(mw *GatewayIdentityMiddleware, optional bool, handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(GlobalErrorHandler(stubLogger{}, "production"))
	var guard gin.HandlerFunc
	if optional {
		guard = mw.OptionalHandle()
	} else {
		guard = mw.Handle()
	}
	engine.Use(guard)
	engine.GET("/test", handler)
	return engine
}

func TestGatewayIdentityRequiredSetsContext(t *testing.T) {
	userID := uuid.New()
	branchID := uuid.New()
	engine := gatewayEngine(NewGatewayIdentityMiddleware(testGatewayToken), false, func(c *gin.Context) {
		gotID, err := contextutils.GetUserId(c)
		if err != nil || gotID != userID {
			t.Fatalf("user = %s, %v", gotID, err)
		}
		roles, err := contextutils.GetRoles(c)
		if err != nil || len(roles) != 2 {
			t.Fatalf("roles = %+v, %v", roles, err)
		}
		token, err := contextutils.GetAccessToken(c)
		if err != nil || token != "raw-token" {
			t.Fatalf("token = %q, %v", token, err)
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(HeaderUserID, userID.String())
	req.Header.Set(HeaderUserRoles, gatewayRoles(t, []gatewayRoleClaim{
		{Role: roleslug.Guardian},
		{Role: roleslug.Manager, BranchID: &branchID},
	}))
	req.Header.Set(HeaderUserToken, "raw-token")
	req.Header.Set(HeaderGatewayAuth, testGatewayToken)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestGatewayIdentityRejectsForgedOrPartialHeaders(t *testing.T) {
	engine := gatewayEngine(NewGatewayIdentityMiddleware(testGatewayToken), false, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	cases := []struct {
		name   string
		header map[string]string
	}{
		{name: "missing", header: nil},
		{name: "bad secret", header: map[string]string{
			HeaderUserID: uuid.NewString(), HeaderUserRoles: gatewayRoles(t, []gatewayRoleClaim{{Role: roleslug.Guardian}}), HeaderGatewayAuth: "wrong",
		}},
		{name: "missing roles", header: map[string]string{
			HeaderUserID: uuid.NewString(), HeaderGatewayAuth: testGatewayToken,
		}},
		{name: "bad uuid", header: map[string]string{
			HeaderUserID: "nope", HeaderUserRoles: gatewayRoles(t, []gatewayRoleClaim{{Role: roleslug.Guardian}}), HeaderGatewayAuth: testGatewayToken,
		}},
		{name: "branch role without branch", header: map[string]string{
			HeaderUserID: uuid.NewString(), HeaderUserRoles: gatewayRoles(t, []gatewayRoleClaim{{Role: roleslug.Manager}}), HeaderGatewayAuth: testGatewayToken,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			for key, value := range tc.header {
				req.Header.Set(key, value)
			}
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
		})
	}
}

func TestGatewayIdentityOptionalAllowsAnonymous(t *testing.T) {
	engine := gatewayEngine(NewGatewayIdentityMiddleware(testGatewayToken), true, func(c *gin.Context) {
		if _, err := contextutils.GetUserId(c); err == nil {
			t.Fatal("anonymous request must not have a user")
		}
		c.Status(http.StatusOK)
	})
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
}
