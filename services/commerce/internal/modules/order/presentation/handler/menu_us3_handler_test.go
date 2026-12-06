package handler

import (
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

func TestListBranchOverridesReturnsPage(t *testing.T) {
	branchID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	menuItemID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	list := &fakeListOverrides{out: &orderdto.OverridePage{
		Items: []*orderdto.OverrideOutput{menuSampleOverride()},
	}}
	h := NewMenuOverrideHandler(list, &fakeProposeOverride{}, &fakeOverrideTransition{}, &fakeOverrideTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Manager, &branchID), func(e *gin.Engine) {
		e.GET("/api/v1/order/menu-items/:menuItemId/overrides", presentation.WrapHandler(h.ListBranchOverrides))
	})

	rec := serveMenuJSON(t, engine, http.MethodGet,
		"/api/v1/order/menu-items/"+menuItemID.String()+"/overrides?branchId="+branchID.String(), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if list.gotItem != menuItemID || list.gotBranch != branchID {
		t.Fatalf("item/branch = %s / %s", list.gotItem, list.gotBranch)
	}
	decodeMenuEnvelope(t, rec)
}

func TestProposeOverrideReturnsCreatedEnvelope(t *testing.T) {
	menuItemID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	branchID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	effectiveAt := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	propose := &fakeProposeOverride{out: menuSampleOverride()}
	h := NewMenuOverrideHandler(&fakeListOverrides{}, propose, &fakeOverrideTransition{}, &fakeOverrideTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Manager, &branchID), func(e *gin.Engine) {
		e.POST("/api/v1/order/menu-items/:menuItemId/overrides", presentation.WrapHandler(h.ProposeOverride))
	})

	body := openapi.ProposeOverrideRequest{BranchId: branchID, Price: 30000, EffectiveAt: effectiveAt}
	rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/menu-items/"+menuItemID.String()+"/overrides", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/api/v1/order/menu-overrides/22222222-2222-2222-2222-222222222222" {
		t.Fatalf("Location = %q", got)
	}
	if propose.gotInput.MenuItemID != menuItemID || propose.gotInput.BranchID != branchID || propose.gotInput.Price != 30000 {
		t.Fatalf("input = %+v", propose.gotInput)
	}
}

func TestApproveAndRejectOverrideReturnEnvelope(t *testing.T) {
	overrideID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	approve := &fakeOverrideTransition{out: menuSampleOverride()}
	reject := &fakeOverrideTransition{out: menuSampleOverride()}
	h := NewMenuOverrideHandler(&fakeListOverrides{}, &fakeProposeOverride{}, approve, reject)
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Admin, nil), func(e *gin.Engine) {
		e.POST("/api/v1/order/menu-overrides/:overrideId/approve", presentation.WrapHandler(h.ApproveOverride))
		e.POST("/api/v1/order/menu-overrides/:overrideId/reject", presentation.WrapHandler(h.RejectOverride))
	})

	for _, action := range []string{"approve", "reject"} {
		rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/menu-overrides/"+overrideID.String()+"/"+action, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200: %s", action, rec.Code, rec.Body.String())
		}
		decodeMenuEnvelope(t, rec)
	}
	if approve.gotID != overrideID || reject.gotID != overrideID {
		t.Fatalf("approve/reject id = %s / %s", approve.gotID, reject.gotID)
	}
}

func TestProposeOverrideMapsConflict(t *testing.T) {
	menuItemID := uuid.New()
	branchID := uuid.New()
	propose := &fakeProposeOverride{err: ordererrors.ErrOverrideConflict()}
	h := NewMenuOverrideHandler(&fakeListOverrides{}, propose, &fakeOverrideTransition{}, &fakeOverrideTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Manager, &branchID), func(e *gin.Engine) {
		e.POST("/api/v1/order/menu-items/:menuItemId/overrides", presentation.WrapHandler(h.ProposeOverride))
	})

	body := openapi.ProposeOverrideRequest{BranchId: branchID, Price: 1, EffectiveAt: time.Now().UTC()}
	rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/menu-items/"+menuItemID.String()+"/overrides", body)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	problem := decodeMenuProblem(t, rec)
	if got := problem["code"]; got != ordererrors.CodeOverrideConflict {
		t.Fatalf("problem.code = %v, want %s", got, ordererrors.CodeOverrideConflict)
	}
}
