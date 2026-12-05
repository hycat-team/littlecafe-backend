package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/usecase"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

type fakeRoleGrantUseCase struct {
	grantFn   func(context.Context, usecase.Actor, identitydto.GrantRoleRequest) (*identitydto.RoleGrantView, error)
	revokeFn  func(context.Context, usecase.Actor, uuid.UUID, *string) (*identitydto.RoleGrantView, error)
	listFn    func(context.Context, usecase.Actor, repositories.RoleGrantFilter, repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error)
	accountFn func(context.Context, usecase.Actor, uuid.UUID, repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error)
}

func (f fakeRoleGrantUseCase) Grant(ctx context.Context, actor usecase.Actor, req identitydto.GrantRoleRequest) (*identitydto.RoleGrantView, error) {
	return f.grantFn(ctx, actor, req)
}

func (f fakeRoleGrantUseCase) Revoke(ctx context.Context, actor usecase.Actor, grantID uuid.UUID, reason *string) (*identitydto.RoleGrantView, error) {
	return f.revokeFn(ctx, actor, grantID, reason)
}

func (f fakeRoleGrantUseCase) List(ctx context.Context, actor usecase.Actor, filter repositories.RoleGrantFilter, page repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error) {
	return f.listFn(ctx, actor, filter, page)
}

func (f fakeRoleGrantUseCase) ListForAccount(ctx context.Context, actor usecase.Actor, accountID uuid.UUID, page repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error) {
	return f.accountFn(ctx, actor, accountID, page)
}

type fakeBranchUseCase struct {
	listFn    func(context.Context, bool, string, int) (*identitydto.BranchPage, error)
	getFn     func(context.Context, uuid.UUID) (*identitydto.BranchView, error)
	createFn  func(context.Context, uuid.UUID, identitydto.CreateBranchRequest) (*identitydto.BranchView, error)
	updateFn  func(context.Context, uuid.UUID, uuid.UUID, identitydto.UpdateBranchRequest) (*identitydto.BranchView, error)
	disableFn func(context.Context, uuid.UUID, uuid.UUID, *string) (*identitydto.BranchView, error)
	enableFn  func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.BranchView, error)
}

func (f fakeBranchUseCase) List(ctx context.Context, includeDisabled bool, cursor string, limit int) (*identitydto.BranchPage, error) {
	return f.listFn(ctx, includeDisabled, cursor, limit)
}

func (f fakeBranchUseCase) Get(ctx context.Context, branchID uuid.UUID) (*identitydto.BranchView, error) {
	return f.getFn(ctx, branchID)
}

func (f fakeBranchUseCase) Create(ctx context.Context, actorID uuid.UUID, req identitydto.CreateBranchRequest) (*identitydto.BranchView, error) {
	return f.createFn(ctx, actorID, req)
}

func (f fakeBranchUseCase) Update(ctx context.Context, actorID, branchID uuid.UUID, req identitydto.UpdateBranchRequest) (*identitydto.BranchView, error) {
	return f.updateFn(ctx, actorID, branchID, req)
}

func (f fakeBranchUseCase) Disable(ctx context.Context, actorID, branchID uuid.UUID, reason *string) (*identitydto.BranchView, error) {
	return f.disableFn(ctx, actorID, branchID, reason)
}

func (f fakeBranchUseCase) Enable(ctx context.Context, actorID, branchID uuid.UUID) (*identitydto.BranchView, error) {
	return f.enableFn(ctx, actorID, branchID)
}

func roleGrantFixture() identitydto.RoleGrantView {
	branchID := uuid.MustParse("018f0000-0000-7000-8000-000000000010")
	branchName := "Branch A"
	return identitydto.RoleGrantView{
		ID:           uuid.MustParse("018f0000-0000-7000-8000-000000000020"),
		AccountID:    uuid.MustParse("018f0000-0000-7000-8000-000000000001"),
		AccountEmail: "staff@example.com",
		Role:         roleslug.Staff,
		BranchID:     &branchID,
		BranchName:   &branchName,
		CreatedAt:    time.Date(2026, time.December, 5, 10, 0, 0, 0, time.UTC),
	}
}

func branchFixture() identitydto.BranchView {
	return identitydto.BranchView{
		ID:        uuid.MustParse("018f0000-0000-7000-8000-000000000010"),
		Code:      "HCM-1",
		Name:      "Ho Chi Minh 1",
		Status:    constants.BranchStatusActive,
		CreatedAt: time.Date(2026, time.December, 5, 10, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.December, 5, 10, 0, 0, 0, time.UTC),
	}
}

func newRoleBranchTestEngine(roles RoleGrantUseCase, branches BranchUseCase, role roleslug.RoleSlug) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(testErrorHandler)
	engine.Use(func(c *gin.Context) {
		c.Set(contextutils.CtxUserId, uuid.MustParse("018f0000-0000-7000-8000-000000000001"))
		if role != "" {
			c.Set(contextutils.CtxRoles, []contextutils.Role{{Slug: role}})
		}
	})
	roleHandler := NewRoleHandler(roles)
	branchHandler := NewBranchHandler(branches)
	engine.GET("/identity/role-grants", presentation.WrapHandler(roleHandler.ListRoleGrants))
	engine.POST("/identity/role-grants", presentation.WrapHandler(roleHandler.GrantRole))
	engine.POST("/identity/role-grants/:grantId/revoke", presentation.WrapHandler(roleHandler.RevokeRoleGrant))
	engine.GET("/identity/accounts/:accountId/role-grants", presentation.WrapHandler(roleHandler.ListAccountRoleGrants))
	engine.GET("/identity/branches", presentation.WrapHandler(branchHandler.ListBranches))
	engine.GET("/identity/branches/:branchId", presentation.WrapHandler(branchHandler.GetBranch))
	engine.POST("/identity/branches", presentation.WrapHandler(branchHandler.CreateBranch))
	engine.PATCH("/identity/branches/:branchId", presentation.WrapHandler(branchHandler.UpdateBranch))
	engine.POST("/identity/branches/:branchId/disable", presentation.WrapHandler(branchHandler.DisableBranch))
	engine.POST("/identity/branches/:branchId/enable", presentation.WrapHandler(branchHandler.EnableBranch))
	return engine
}

func TestRoleHandlerGrantListAndRevoke(t *testing.T) {
	engine := newRoleBranchTestEngine(fakeRoleGrantUseCase{
		grantFn: func(_ context.Context, actor usecase.Actor, req identitydto.GrantRoleRequest) (*identitydto.RoleGrantView, error) {
			if !actor.Has(roleslug.Admin) || req.Email != "staff@example.com" {
				t.Fatalf("grant actor/request = %+v/%+v", actor, req)
			}
			view := roleGrantFixture()
			return &view, nil
		},
		listFn: func(_ context.Context, _ usecase.Actor, _ repositories.RoleGrantFilter, _ repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error) {
			return &identitydto.RoleGrantPage{Items: []identitydto.RoleGrantView{roleGrantFixture()}, Page: 1, Limit: 20, TotalItems: 1}, nil
		},
		revokeFn: func(_ context.Context, _ usecase.Actor, grantID uuid.UUID, _ *string) (*identitydto.RoleGrantView, error) {
			view := roleGrantFixture()
			view.ID = grantID
			now := time.Now().UTC()
			view.RevokedAt = &now
			return &view, nil
		},
	}, fakeBranchUseCase{}, roleslug.Admin)

	grantReq := httptest.NewRequest(http.MethodPost, "/identity/role-grants", strings.NewReader(`{"email":"staff@example.com","role":"STAFF","branchId":"018f0000-0000-7000-8000-000000000010"}`))
	grantReq.Header.Set("Content-Type", "application/json")
	grantRec := httptest.NewRecorder()
	engine.ServeHTTP(grantRec, grantReq)
	if grantRec.Code != http.StatusCreated {
		t.Fatalf("grant status = %d, body = %s", grantRec.Code, grantRec.Body.String())
	}

	listRec := httptest.NewRecorder()
	engine.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/identity/role-grants?page=1&limit=20", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	var listBody struct {
		Data struct {
			Items []struct {
				AccountEmail string `json:"accountEmail"`
			} `json:"items"`
			TotalItems int64 `json:"totalItems"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if listBody.Data.TotalItems != 1 || len(listBody.Data.Items) != 1 || listBody.Data.Items[0].AccountEmail != "staff@example.com" {
		t.Fatalf("list body = %+v", listBody.Data)
	}

	revokeRec := httptest.NewRecorder()
	engine.ServeHTTP(revokeRec, httptest.NewRequest(http.MethodPost, "/identity/role-grants/018f0000-0000-7000-8000-000000000020/revoke", nil))
	if revokeRec.Code != http.StatusOK {
		t.Fatalf("revoke status = %d, body = %s", revokeRec.Code, revokeRec.Body.String())
	}
}

func TestRoleHandlerAccountGrantsAndQueryErrors(t *testing.T) {
	engine := newRoleBranchTestEngine(fakeRoleGrantUseCase{
		accountFn: func(context.Context, usecase.Actor, uuid.UUID, repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error) {
			return &identitydto.RoleGrantPage{Items: []identitydto.RoleGrantView{roleGrantFixture()}, Page: 1, Limit: 20, TotalItems: 1}, nil
		},
		listFn: func(context.Context, usecase.Actor, repositories.RoleGrantFilter, repositories.AdminPageRequest) (*identitydto.RoleGrantPage, error) {
			return &identitydto.RoleGrantPage{}, nil
		},
	}, fakeBranchUseCase{}, roleslug.Admin)

	accountRec := httptest.NewRecorder()
	engine.ServeHTTP(accountRec, httptest.NewRequest(http.MethodGet, "/identity/accounts/018f0000-0000-7000-8000-000000000001/role-grants?page=1&limit=20", nil))
	if accountRec.Code != http.StatusOK {
		t.Fatalf("account grants status = %d, body = %s", accountRec.Code, accountRec.Body.String())
	}

	badRoleRec := httptest.NewRecorder()
	engine.ServeHTTP(badRoleRec, httptest.NewRequest(http.MethodGet, "/identity/role-grants?role=BAD", nil))
	if badRoleRec.Code != http.StatusBadRequest {
		t.Fatalf("bad role status = %d, body = %s", badRoleRec.Code, badRoleRec.Body.String())
	}

	badBranchRec := httptest.NewRecorder()
	engine.ServeHTTP(badBranchRec, httptest.NewRequest(http.MethodGet, "/identity/role-grants?branchId=bad", nil))
	if badBranchRec.Code != http.StatusBadRequest {
		t.Fatalf("bad branch status = %d, body = %s", badBranchRec.Code, badBranchRec.Body.String())
	}
}

func TestBranchHandlerCreateListAndStatus(t *testing.T) {
	engine := newRoleBranchTestEngine(fakeRoleGrantUseCase{}, fakeBranchUseCase{
		listFn: func(_ context.Context, includeDisabled bool, _ string, _ int) (*identitydto.BranchPage, error) {
			if !includeDisabled {
				t.Fatal("includeDisabled must reach the use case")
			}
			return &identitydto.BranchPage{Items: []identitydto.BranchView{branchFixture()}}, nil
		},
		createFn: func(_ context.Context, _ uuid.UUID, req identitydto.CreateBranchRequest) (*identitydto.BranchView, error) {
			view := branchFixture()
			view.Code = req.Code
			return &view, nil
		},
		updateFn: func(_ context.Context, _, _ uuid.UUID, req identitydto.UpdateBranchRequest) (*identitydto.BranchView, error) {
			view := branchFixture()
			if req.Name != nil {
				view.Name = *req.Name
			}
			return &view, nil
		},
		disableFn: func(_ context.Context, _, _ uuid.UUID, _ *string) (*identitydto.BranchView, error) {
			view := branchFixture()
			now := time.Now().UTC()
			view.Status = constants.BranchStatusDisabled
			view.DisabledAt = &now
			return &view, nil
		},
		enableFn: func(_ context.Context, _, _ uuid.UUID) (*identitydto.BranchView, error) {
			return &identitydto.BranchView{ID: branchFixture().ID, Code: "HCM-1", Name: "Ho Chi Minh 1", Status: constants.BranchStatusActive}, nil
		},
	}, roleslug.Admin)

	createReq := httptest.NewRequest(http.MethodPost, "/identity/branches", strings.NewReader(`{"code":"HCM-1","name":"Ho Chi Minh 1"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	engine.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createRec.Code, createRec.Body.String())
	}
	if loc := createRec.Header().Get("Location"); loc == "" {
		t.Fatal("create must set Location")
	}

	listRec := httptest.NewRecorder()
	engine.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/identity/branches?includeDisabled=true", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}

	name := "Updated"
	updateReq := httptest.NewRequest(http.MethodPatch, "/identity/branches/018f0000-0000-7000-8000-000000000010", strings.NewReader(`{"name":"Updated"}`))
	updateReq.Header.Set("Content-Type", "application/json")
	updateRec := httptest.NewRecorder()
	engine.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", updateRec.Code, updateRec.Body.String())
	}
	_ = name

	disableRec := httptest.NewRecorder()
	engine.ServeHTTP(disableRec, httptest.NewRequest(http.MethodPost, "/identity/branches/018f0000-0000-7000-8000-000000000010/disable", nil))
	if disableRec.Code != http.StatusOK {
		t.Fatalf("disable status = %d, body = %s", disableRec.Code, disableRec.Body.String())
	}

	enableRec := httptest.NewRecorder()
	engine.ServeHTTP(enableRec, httptest.NewRequest(http.MethodPost, "/identity/branches/018f0000-0000-7000-8000-000000000010/enable", nil))
	if enableRec.Code != http.StatusOK {
		t.Fatalf("enable status = %d, body = %s", enableRec.Code, enableRec.Body.String())
	}
}

func TestBranchHandlerIncludeDisabledRequiresAdmin(t *testing.T) {
	engine := newRoleBranchTestEngine(fakeRoleGrantUseCase{}, fakeBranchUseCase{
		listFn: func(context.Context, bool, string, int) (*identitydto.BranchPage, error) {
			return &identitydto.BranchPage{}, nil
		},
	}, roleslug.Guardian)

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/identity/branches?includeDisabled=true", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
