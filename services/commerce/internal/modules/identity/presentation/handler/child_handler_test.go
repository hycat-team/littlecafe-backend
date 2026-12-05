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
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

type fakeChildUseCase struct {
	listFn   func(context.Context, uuid.UUID, string, int) (*identitydto.ChildPage, error)
	createFn func(context.Context, uuid.UUID, identitydto.CreateChildRequest) (*identitydto.ChildView, error)
	getFn    func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.ChildView, error)
	updateFn func(context.Context, uuid.UUID, uuid.UUID, identitydto.UpdateChildRequest) (*identitydto.ChildView, error)
}

func (f fakeChildUseCase) List(ctx context.Context, guardianID uuid.UUID, cursor string, limit int) (*identitydto.ChildPage, error) {
	return f.listFn(ctx, guardianID, cursor, limit)
}

func (f fakeChildUseCase) Create(ctx context.Context, guardianID uuid.UUID, req identitydto.CreateChildRequest) (*identitydto.ChildView, error) {
	return f.createFn(ctx, guardianID, req)
}

func (f fakeChildUseCase) Get(ctx context.Context, guardianID, childID uuid.UUID) (*identitydto.ChildView, error) {
	return f.getFn(ctx, guardianID, childID)
}

func (f fakeChildUseCase) Update(ctx context.Context, guardianID, childID uuid.UUID, req identitydto.UpdateChildRequest) (*identitydto.ChildView, error) {
	return f.updateFn(ctx, guardianID, childID, req)
}

type fakeGuardianLinkUseCase struct {
	inviteFn func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.GuardianInviteView, error)
	acceptFn func(context.Context, uuid.UUID, string) (*identitydto.GuardianLinkView, error)
	revokeFn func(context.Context, usecase.Actor, uuid.UUID, uuid.UUID) error
}

func (f fakeGuardianLinkUseCase) CreateInvite(ctx context.Context, guardianID, childID uuid.UUID) (*identitydto.GuardianInviteView, error) {
	return f.inviteFn(ctx, guardianID, childID)
}

func (f fakeGuardianLinkUseCase) AcceptInvite(ctx context.Context, guardianID uuid.UUID, code string) (*identitydto.GuardianLinkView, error) {
	return f.acceptFn(ctx, guardianID, code)
}

func (f fakeGuardianLinkUseCase) RevokeLink(ctx context.Context, actor usecase.Actor, childID, linkID uuid.UUID) error {
	return f.revokeFn(ctx, actor, childID, linkID)
}

func childFixture() identitydto.ChildView {
	return identitydto.ChildView{
		ID:          uuid.MustParse("018f0000-0000-7000-8000-000000000030"),
		Nickname:    "Bé An",
		DateOfBirth: time.Date(2020, time.May, 1, 0, 0, 0, 0, time.UTC),
		Gender:      constants.GenderFemale,
		Status:      constants.ChildStatusActive,
		CreatedAt:   time.Date(2026, time.December, 5, 10, 0, 0, 0, time.UTC),
		GuardianLinks: []identitydto.GuardianLinkView{{
			LinkID:     uuid.MustParse("018f0000-0000-7000-8000-000000000040"),
			ChildID:    uuid.MustParse("018f0000-0000-7000-8000-000000000030"),
			GuardianID: uuid.MustParse("018f0000-0000-7000-8000-000000000001"),
			Status:     constants.GuardianLinkStatusActive,
			CreatedAt:  time.Date(2026, time.December, 5, 10, 0, 0, 0, time.UTC),
		}},
	}
}

func newChildTestEngine(children ChildUseCase, links GuardianLinkUseCase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(testErrorHandler)
	engine.Use(func(c *gin.Context) {
		c.Set(contextutils.CtxUserId, uuid.MustParse("018f0000-0000-7000-8000-000000000001"))
		c.Set(contextutils.CtxRoles, []contextutils.Role{{Slug: "GUARDIAN"}})
	})
	h := NewChildHandler(children, links)
	engine.GET("/identity/children", presentation.WrapHandler(h.ListChildren))
	engine.POST("/identity/children", presentation.WrapHandler(h.CreateChild))
	engine.GET("/identity/children/:childId", presentation.WrapHandler(h.GetChild))
	engine.PATCH("/identity/children/:childId", presentation.WrapHandler(h.UpdateChild))
	engine.POST("/identity/children/:childId/guardian-invites", presentation.WrapHandler(h.CreateGuardianInvite))
	engine.POST("/identity/guardian-invites/accept", presentation.WrapHandler(h.AcceptGuardianInvite))
	engine.DELETE("/identity/children/:childId/guardian-links/:linkId", presentation.WrapHandler(h.RevokeGuardianLink))
	return engine
}

func TestChildHandlerCreateGetAndUpdate(t *testing.T) {
	engine := newChildTestEngine(fakeChildUseCase{
		listFn: func(context.Context, uuid.UUID, string, int) (*identitydto.ChildPage, error) {
			return &identitydto.ChildPage{Items: []identitydto.ChildView{childFixture()}}, nil
		},
		createFn: func(_ context.Context, _ uuid.UUID, req identitydto.CreateChildRequest) (*identitydto.ChildView, error) {
			view := childFixture()
			view.Nickname = req.Nickname
			return &view, nil
		},
		getFn: func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.ChildView, error) {
			view := childFixture()
			return &view, nil
		},
		updateFn: func(_ context.Context, _, _ uuid.UUID, req identitydto.UpdateChildRequest) (*identitydto.ChildView, error) {
			view := childFixture()
			if req.Nickname != nil {
				view.Nickname = *req.Nickname
			}
			return &view, nil
		},
	}, fakeGuardianLinkUseCase{})

	createReq := httptest.NewRequest(http.MethodPost, "/identity/children", strings.NewReader(`{"nickname":"Bé An","dateOfBirth":"2020-05-01","gender":"FEMALE"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	engine.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", createRec.Code, createRec.Body.String())
	}
	if createRec.Header().Get("Location") == "" {
		t.Fatal("create must set Location")
	}

	getRec := httptest.NewRecorder()
	engine.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/identity/children/018f0000-0000-7000-8000-000000000030", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("get status = %d, body = %s", getRec.Code, getRec.Body.String())
	}

	updateReq := httptest.NewRequest(http.MethodPatch, "/identity/children/018f0000-0000-7000-8000-000000000030", strings.NewReader(`{"nickname":"Bé Bình"}`))
	updateReq.Header.Set("Content-Type", "application/json")
	updateRec := httptest.NewRecorder()
	engine.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", updateRec.Code, updateRec.Body.String())
	}
}

func TestChildHandlerListAndErrorPaths(t *testing.T) {
	engine := newChildTestEngine(fakeChildUseCase{
		listFn: func(context.Context, uuid.UUID, string, int) (*identitydto.ChildPage, error) {
			return &identitydto.ChildPage{Items: []identitydto.ChildView{childFixture()}}, nil
		},
		updateFn: func(context.Context, uuid.UUID, uuid.UUID, identitydto.UpdateChildRequest) (*identitydto.ChildView, error) {
			view := childFixture()
			return &view, nil
		},
	}, fakeGuardianLinkUseCase{})

	listRec := httptest.NewRecorder()
	engine.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/identity/children", nil))
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body = %s", listRec.Code, listRec.Body.String())
	}

	badIDRec := httptest.NewRecorder()
	engine.ServeHTTP(badIDRec, httptest.NewRequest(http.MethodGet, "/identity/children/not-a-uuid", nil))
	if badIDRec.Code != http.StatusBadRequest {
		t.Fatalf("bad id status = %d, body = %s", badIDRec.Code, badIDRec.Body.String())
	}

	badBodyReq := httptest.NewRequest(http.MethodPatch, "/identity/children/018f0000-0000-7000-8000-000000000030", strings.NewReader(`{`))
	badBodyReq.Header.Set("Content-Type", "application/json")
	badBodyRec := httptest.NewRecorder()
	engine.ServeHTTP(badBodyRec, badBodyReq)
	if badBodyRec.Code != http.StatusBadRequest {
		t.Fatalf("bad body status = %d, body = %s", badBodyRec.Code, badBodyRec.Body.String())
	}
}

func TestChildHandlerInviteAcceptAndRevoke(t *testing.T) {
	engine := newChildTestEngine(fakeChildUseCase{}, fakeGuardianLinkUseCase{
		inviteFn: func(context.Context, uuid.UUID, uuid.UUID) (*identitydto.GuardianInviteView, error) {
			return &identitydto.GuardianInviteView{Code: "invite-code", ExpiresAt: time.Now().Add(48 * time.Hour)}, nil
		},
		acceptFn: func(_ context.Context, _ uuid.UUID, code string) (*identitydto.GuardianLinkView, error) {
			if code != "invite-code" {
				t.Fatalf("code = %q", code)
			}
			return &identitydto.GuardianLinkView{
				LinkID:     uuid.MustParse("018f0000-0000-7000-8000-000000000040"),
				ChildID:    uuid.MustParse("018f0000-0000-7000-8000-000000000030"),
				GuardianID: uuid.MustParse("018f0000-0000-7000-8000-000000000001"),
				Status:     constants.GuardianLinkStatusActive,
				CreatedAt:  time.Now().UTC(),
			}, nil
		},
		revokeFn: func(_ context.Context, actor usecase.Actor, _, _ uuid.UUID) error {
			if !actor.Has("GUARDIAN") {
				t.Fatal("actor must be a Guardian")
			}
			return nil
		},
	})

	inviteRec := httptest.NewRecorder()
	engine.ServeHTTP(inviteRec, httptest.NewRequest(http.MethodPost, "/identity/children/018f0000-0000-7000-8000-000000000030/guardian-invites", nil))
	if inviteRec.Code != http.StatusCreated {
		t.Fatalf("invite status = %d, body = %s", inviteRec.Code, inviteRec.Body.String())
	}

	acceptReq := httptest.NewRequest(http.MethodPost, "/identity/guardian-invites/accept", strings.NewReader(`{"code":"invite-code"}`))
	acceptReq.Header.Set("Content-Type", "application/json")
	acceptRec := httptest.NewRecorder()
	engine.ServeHTTP(acceptRec, acceptReq)
	if acceptRec.Code != http.StatusOK {
		t.Fatalf("accept status = %d, body = %s", acceptRec.Code, acceptRec.Body.String())
	}

	var body struct {
		Data struct {
			ChildID string `json:"childId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(acceptRec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode accept: %v", err)
	}
	if body.Data.ChildID != "018f0000-0000-7000-8000-000000000030" {
		t.Fatalf("accepted child = %q", body.Data.ChildID)
	}

	revokeRec := httptest.NewRecorder()
	engine.ServeHTTP(revokeRec, httptest.NewRequest(http.MethodDelete, "/identity/children/018f0000-0000-7000-8000-000000000030/guardian-links/018f0000-0000-7000-8000-000000000040", nil))
	if revokeRec.Code != http.StatusNoContent {
		t.Fatalf("revoke status = %d, body = %s", revokeRec.Code, revokeRec.Body.String())
	}
}
