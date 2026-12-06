package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	identitydto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/dto"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

type fakeAdminAccountUseCase struct {
	listFn    func(context.Context, identitydto.AdminAccountFilter, repositories.AdminPageRequest) (*identitydto.AdminAccountPage, error)
	getFn     func(context.Context, uuid.UUID) (*identitydto.AdminAccountView, error)
	disableFn func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.AdminAccountView, error)
	enableFn  func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.AdminAccountView, error)
	revokeFn  func(context.Context, uuid.UUID, uuid.UUID) error
}

func (f fakeAdminAccountUseCase) List(ctx context.Context, filter identitydto.AdminAccountFilter, page repositories.AdminPageRequest) (*identitydto.AdminAccountPage, error) {
	return f.listFn(ctx, filter, page)
}
func (f fakeAdminAccountUseCase) Get(ctx context.Context, accountID uuid.UUID) (*identitydto.AdminAccountView, error) {
	return f.getFn(ctx, accountID)
}
func (f fakeAdminAccountUseCase) Disable(ctx context.Context, actorID, accountID uuid.UUID) (*identitydto.AdminAccountView, error) {
	return f.disableFn(ctx, actorID, accountID)
}
func (f fakeAdminAccountUseCase) Enable(ctx context.Context, actorID, accountID uuid.UUID) (*identitydto.AdminAccountView, error) {
	return f.enableFn(ctx, actorID, accountID)
}
func (f fakeAdminAccountUseCase) RevokeSessions(ctx context.Context, actorID, accountID uuid.UUID) error {
	return f.revokeFn(ctx, actorID, accountID)
}

func adminAccountFixture() identitydto.AdminAccountView {
	return identitydto.AdminAccountView{
		ID:          uuid.MustParse("018f0000-0000-7000-8000-000000000070"),
		Email:       "user@example.com",
		DisplayName: "User",
		Status:      constants.AccountStatusActive,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

func newAdminAccountTestEngine(accounts AdminAccountUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(testErrorHandler)
	engine.Use(func(c *gin.Context) {
		c.Set(contextutils.CtxUserId, uuid.MustParse("018f0000-0000-7000-8000-000000000001"))
		c.Set(contextutils.CtxRoles, []contextutils.Role{{Slug: "ADMIN"}})
	})
	h := NewAdminAccountHandler(accounts)
	engine.GET("/identity/accounts", presentation.WrapHandler(h.ListAccounts))
	engine.GET("/identity/accounts/:accountId", presentation.WrapHandler(h.GetAccount))
	engine.POST("/identity/accounts/:accountId/disable", presentation.WrapHandler(h.DisableAccount))
	engine.POST("/identity/accounts/:accountId/enable", presentation.WrapHandler(h.EnableAccount))
	engine.POST("/identity/accounts/:accountId/revoke-sessions", presentation.WrapHandler(h.RevokeAccountSessions))
	return engine
}

func TestAdminAccountHandlerListGetAndMutations(t *testing.T) {
	engine := newAdminAccountTestEngine(fakeAdminAccountUseCase{
		listFn: func(context.Context, identitydto.AdminAccountFilter, repositories.AdminPageRequest) (*identitydto.AdminAccountPage, error) {
			return &identitydto.AdminAccountPage{Items: []identitydto.AdminAccountView{adminAccountFixture()}, Page: 1, Limit: 20, TotalItems: 1}, nil
		},
		getFn: func(context.Context, uuid.UUID) (*identitydto.AdminAccountView, error) {
			view := adminAccountFixture()
			return &view, nil
		},
		disableFn: func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.AdminAccountView, error) {
			view := adminAccountFixture()
			view.Status = constants.AccountStatusDisabled
			return &view, nil
		},
		enableFn: func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.AdminAccountView, error) {
			view := adminAccountFixture()
			return &view, nil
		},
		revokeFn: func(context.Context, uuid.UUID, uuid.UUID) error { return nil },
	})

	listRec := httptest.NewRecorder()
	engine.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/identity/accounts?page=1&limit=20", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}

	getRec := httptest.NewRecorder()
	engine.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/identity/accounts/018f0000-0000-7000-8000-000000000070", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d, body = %s", getRec.Code, getRec.Body.String())
	}

	for _, path := range []string{"/identity/accounts/018f0000-0000-7000-8000-000000000070/disable", "/identity/accounts/018f0000-0000-7000-8000-000000000070/enable"} {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", path, rec.Code, rec.Body.String())
		}
	}

	revokeRec := httptest.NewRecorder()
	engine.ServeHTTP(revokeRec, httptest.NewRequest(http.MethodPost, "/identity/accounts/018f0000-0000-7000-8000-000000000070/revoke-sessions", nil))
	if revokeRec.Code != http.StatusNoContent {
		t.Fatalf("revoke status = %d, body = %s", revokeRec.Code, revokeRec.Body.String())
	}
}
