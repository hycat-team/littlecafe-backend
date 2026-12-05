package handler

import (
	"context"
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

type fakeAccountInviteUseCase struct {
	createFn func(context.Context, usecase.Actor, identitydto.CreateAccountInviteRequest) (*identitydto.AccountInviteView, error)
	listFn   func(context.Context, usecase.Actor, repositories.AccountInviteFilter, repositories.AdminPageRequest) (*identitydto.AccountInvitePage, error)
	revokeFn func(context.Context, usecase.Actor, uuid.UUID) (*identitydto.AccountInviteView, error)
	resendFn func(context.Context, usecase.Actor, uuid.UUID) (*identitydto.AccountInviteView, error)
	acceptFn func(context.Context, uuid.UUID, identitydto.AcceptAccountInviteRequest) (*identitydto.AccountInviteAcceptance, error)
}

func (f fakeAccountInviteUseCase) Create(ctx context.Context, actor usecase.Actor, req identitydto.CreateAccountInviteRequest) (*identitydto.AccountInviteView, error) {
	return f.createFn(ctx, actor, req)
}

func (f fakeAccountInviteUseCase) List(ctx context.Context, actor usecase.Actor, filter repositories.AccountInviteFilter, page repositories.AdminPageRequest) (*identitydto.AccountInvitePage, error) {
	return f.listFn(ctx, actor, filter, page)
}

func (f fakeAccountInviteUseCase) Revoke(ctx context.Context, actor usecase.Actor, inviteID uuid.UUID) (*identitydto.AccountInviteView, error) {
	return f.revokeFn(ctx, actor, inviteID)
}

func (f fakeAccountInviteUseCase) Resend(ctx context.Context, actor usecase.Actor, inviteID uuid.UUID) (*identitydto.AccountInviteView, error) {
	return f.resendFn(ctx, actor, inviteID)
}

func (f fakeAccountInviteUseCase) Accept(ctx context.Context, actorID uuid.UUID, req identitydto.AcceptAccountInviteRequest) (*identitydto.AccountInviteAcceptance, error) {
	return f.acceptFn(ctx, actorID, req)
}

func inviteFixture() identitydto.AccountInviteView {
	return identitydto.AccountInviteView{
		ID:        uuid.MustParse("018f0000-0000-7000-8000-000000000050"),
		Email:     "staff@example.com",
		Role:      roleslug.Staff,
		BranchID:  uuid.MustParse("018f0000-0000-7000-8000-000000000010"),
		InvitedBy: uuid.MustParse("018f0000-0000-7000-8000-000000000001"),
		Status:    constants.InviteStatusPending,
		ExpiresAt: time.Now().Add(72 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}
}

func newAccountInviteTestEngine(invites AccountInviteUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(testErrorHandler)
	engine.Use(func(c *gin.Context) {
		c.Set(contextutils.CtxUserId, uuid.MustParse("018f0000-0000-7000-8000-000000000001"))
		c.Set(contextutils.CtxRoles, []contextutils.Role{{Slug: roleslug.Admin}})
	})
	h := NewAccountInviteHandler(invites)
	engine.GET("/identity/account-invites", presentation.WrapHandler(h.ListAccountInvites))
	engine.POST("/identity/account-invites", presentation.WrapHandler(h.CreateAccountInvite))
	engine.POST("/identity/account-invites/:inviteId/revoke", presentation.WrapHandler(h.RevokeAccountInvite))
	engine.POST("/identity/account-invites/:inviteId/resend", presentation.WrapHandler(h.ResendAccountInvite))
	engine.POST("/identity/account-invites/accept", presentation.WrapHandler(h.AcceptAccountInvite))
	return engine
}

func TestAccountInviteHandlerListFiltersAndMutations(t *testing.T) {
	engine := newAccountInviteTestEngine(fakeAccountInviteUseCase{
		listFn: func(_ context.Context, _ usecase.Actor, filter repositories.AccountInviteFilter, _ repositories.AdminPageRequest) (*identitydto.AccountInvitePage, error) {
			if !filter.Expired || filter.BranchID == nil || filter.Email != "staff@example.com" {
				t.Fatalf("filter = %+v", filter)
			}
			return &identitydto.AccountInvitePage{Items: []identitydto.AccountInviteView{inviteFixture()}, Page: 1, Limit: 20, TotalItems: 1}, nil
		},
		revokeFn: func(context.Context, usecase.Actor, uuid.UUID) (*identitydto.AccountInviteView, error) {
			view := inviteFixture()
			view.Status = constants.InviteStatusRevoked
			return &view, nil
		},
		resendFn: func(context.Context, usecase.Actor, uuid.UUID) (*identitydto.AccountInviteView, error) {
			view := inviteFixture()
			return &view, nil
		},
	})

	listRec := httptest.NewRecorder()
	engine.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/identity/account-invites?status=EXPIRED&branchId=018f0000-0000-7000-8000-000000000010&email=staff@example.com&page=1&limit=20", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}
	for _, path := range []string{"/identity/account-invites/018f0000-0000-7000-8000-000000000050/revoke", "/identity/account-invites/018f0000-0000-7000-8000-000000000050/resend"} {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestAccountInviteHandlerCreateListAndAccept(t *testing.T) {
	engine := newAccountInviteTestEngine(fakeAccountInviteUseCase{
		createFn: func(_ context.Context, actor usecase.Actor, req identitydto.CreateAccountInviteRequest) (*identitydto.AccountInviteView, error) {
			if !actor.Has(roleslug.Admin) || req.Email != "staff@example.com" || req.Role != roleslug.Staff {
				t.Fatalf("create actor/request = %+v/%+v", actor, req)
			}
			view := inviteFixture()
			return &view, nil
		},
		listFn: func(context.Context, usecase.Actor, repositories.AccountInviteFilter, repositories.AdminPageRequest) (*identitydto.AccountInvitePage, error) {
			return &identitydto.AccountInvitePage{Items: []identitydto.AccountInviteView{inviteFixture()}, Page: 1, Limit: 20, TotalItems: 1}, nil
		},
		acceptFn: func(_ context.Context, _ uuid.UUID, req identitydto.AcceptAccountInviteRequest) (*identitydto.AccountInviteAcceptance, error) {
			if req.Token != "invite-token" {
				t.Fatalf("accept token = %q", req.Token)
			}
			return &identitydto.AccountInviteAcceptance{
				InviteID:       uuid.MustParse("018f0000-0000-7000-8000-000000000050"),
				AccountID:      uuid.MustParse("018f0000-0000-7000-8000-000000000060"),
				AccountCreated: true,
				Role:           roleslug.Staff,
				BranchID:       uuid.MustParse("018f0000-0000-7000-8000-000000000010"),
			}, nil
		},
	})

	createReq := httptest.NewRequest(http.MethodPost, "/identity/account-invites", strings.NewReader(`{"email":"staff@example.com","role":"STAFF","branchId":"018f0000-0000-7000-8000-000000000010"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	engine.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createRec.Code, createRec.Body.String())
	}

	listRec := httptest.NewRecorder()
	engine.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/identity/account-invites?page=1&limit=20", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}

	acceptReq := httptest.NewRequest(http.MethodPost, "/identity/account-invites/accept", strings.NewReader(`{"token":"invite-token"}`))
	acceptReq.Header.Set("Content-Type", "application/json")
	acceptRec := httptest.NewRecorder()
	engine.ServeHTTP(acceptRec, acceptReq)
	if acceptRec.Code != http.StatusOK {
		t.Fatalf("accept status = %d, body = %s", acceptRec.Code, acceptRec.Body.String())
	}
}
