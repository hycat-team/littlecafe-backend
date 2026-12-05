package router

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/presentation/handler"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

func TestIdentityRoutesMatchOpenAPI(t *testing.T) {
	engine := gin.New()
	auth := middleware.NewGatewayIdentityMiddleware("test-gateway-token")
	r := NewAuthRouter(handler.NewHandler(nil, nil, nil, nil, nil), auth)
	r.Register(engine.Group("/api/v1"))
	session := NewSessionRouter(handler.NewSessionHandler(nil, nil), auth)
	session.Register(engine.Group("/api/v1"))
	password := NewPasswordRouter(handler.NewPasswordHandler(nil, nil), auth)
	password.Register(engine.Group("/api/v1"))
	roleBranch := NewRoleBranchRouter(handler.NewRoleHandler(nil), handler.NewBranchHandler(nil), auth)
	roleBranch.Register(engine.Group("/api/v1"))
	child := NewChildRouter(handler.NewChildHandler(nil, nil), auth)
	child.Register(engine.Group("/api/v1"))
	accountInvite := NewAccountInviteRouter(handler.NewAccountInviteHandler(nil), auth)
	accountInvite.Register(engine.Group("/api/v1"))
	adminAccount := NewAdminAccountRouter(handler.NewAdminAccountHandler(nil), auth)
	adminAccount.Register(engine.Group("/api/v1"))

	got := make(map[string]struct{})
	for _, route := range engine.Routes() {
		if !strings.HasPrefix(route.Path, "/api/v1/identity") {
			continue
		}
		path := strings.TrimPrefix(route.Path, "/api/v1")
		got[route.Method+" "+openAPIPath(path)] = struct{}{}
	}
	if len(got) == 0 {
		t.Fatal("no Identity routes registered")
	}

	want := identitySpecOperations(t)
	for operation := range got {
		if _, ok := want[operation]; !ok {
			t.Errorf("route %q is not declared in contracts/openapi/components.yaml", operation)
		}
	}
}

func identitySpecOperations(t *testing.T) map[string]struct{} {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	specPath := filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..", "..", "..", "contracts", "openapi", "components.yaml")
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read OpenAPI spec: %v", err)
	}

	methods := []string{"get", "post", "put", "patch", "delete"}
	operations := make(map[string]struct{})
	inPaths := false
	currentPath := ""
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimRight(line, "\r")
		if !inPaths {
			if strings.HasPrefix(line, "paths:") {
				inPaths = true
			}
			continue
		}
		if line != "" && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "#") {
			break
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(line, "    /") && strings.HasSuffix(trimmed, ":") {
			currentPath = strings.TrimSuffix(trimmed, ":")
			continue
		}
		if currentPath == "" {
			continue
		}
		for _, method := range methods {
			if strings.HasPrefix(line, "        "+method+":") {
				operations[strings.ToUpper(method)+" "+currentPath] = struct{}{}
			}
		}
	}
	return operations
}

func openAPIPath(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		if strings.HasPrefix(segment, ":") {
			segments[i] = "{" + strings.TrimPrefix(segment, ":") + "}"
		}
	}
	return strings.Join(segments, "/")
}
