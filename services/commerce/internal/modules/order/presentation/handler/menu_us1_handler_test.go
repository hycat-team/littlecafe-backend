package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

func TestListMenuReturnsEffectivePage(t *testing.T) {
	branchID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	list := &fakeListMenu{out: &orderdto.MenuPage{
		Items: []*orderdto.EffectiveMenuItemOutput{{
			MenuItemID:     uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			Name:           "Cà phê sữa",
			EffectivePrice: 30000,
			PriceSource:    "OVERRIDE",
			Available:      true,
		}},
		NextCursor: "next-page",
		HasMore:    true,
	}}
	h := NewMenuPublicHandler(list, &fakeListPickupSlots{})
	engine := newMenuTestEngine(uuid.Nil, nil, func(e *gin.Engine) {
		e.GET("/api/v1/order/menu", presentation.WrapHandler(h.ListMenu))
	})

	rec := serveMenuJSON(t, engine, http.MethodGet, "/api/v1/order/menu?branchId="+branchID.String()+"&limit=5&cursor=abc", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if list.gotInput.BranchID != branchID || list.gotInput.Limit != 5 || list.gotInput.Cursor != "abc" {
		t.Fatalf("input = %+v", list.gotInput)
	}
	data := decodeMenuEnvelope(t, rec)
	if got := data["hasMore"]; got != true {
		t.Fatalf("hasMore = %v, want true", got)
	}
	items, ok := data["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items = %#v", data["items"])
	}
	item := items[0].(map[string]any)
	if got := item["effectivePrice"]; got != float64(30000) {
		t.Fatalf("effectivePrice = %v", got)
	}
	if got := item["priceSource"]; got != "OVERRIDE" {
		t.Fatalf("priceSource = %v", got)
	}
}

func TestListMenuRejectsMissingBranch(t *testing.T) {
	h := NewMenuPublicHandler(&fakeListMenu{out: &orderdto.MenuPage{}}, &fakeListPickupSlots{})
	engine := newMenuTestEngine(uuid.Nil, nil, func(e *gin.Engine) {
		e.GET("/api/v1/order/menu", presentation.WrapHandler(h.ListMenu))
	})

	rec := serveMenuJSON(t, engine, http.MethodGet, "/api/v1/order/menu", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestListPickupSlotsReturnsPage(t *testing.T) {
	branchID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	list := &fakeListPickupSlots{out: &orderdto.PickupSlotPage{
		Items: []*orderdto.PickupSlotOutput{menuSamplePickupSlot()},
	}}
	h := NewMenuPublicHandler(&fakeListMenu{}, list)
	engine := newMenuTestEngine(uuid.Nil, nil, func(e *gin.Engine) {
		e.GET("/api/v1/order/pickup-slots", presentation.WrapHandler(h.ListPickupSlots))
	})

	rec := serveMenuJSON(t, engine, http.MethodGet,
		"/api/v1/order/pickup-slots?branchId="+branchID.String()+"&from=2026-12-07T00:00:00Z", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if list.gotInput.BranchID != branchID || list.gotInput.From == nil {
		t.Fatalf("input = %+v", list.gotInput)
	}
	data := decodeMenuEnvelope(t, rec)
	if items, ok := data["items"].([]any); !ok || len(items) != 1 {
		t.Fatalf("items = %#v", data["items"])
	}
}

func TestListPickupSlotsRejectsInvalidRange(t *testing.T) {
	h := NewMenuPublicHandler(&fakeListMenu{}, &fakeListPickupSlots{})
	engine := newMenuTestEngine(uuid.Nil, nil, func(e *gin.Engine) {
		e.GET("/api/v1/order/pickup-slots", presentation.WrapHandler(h.ListPickupSlots))
	})

	rec := serveMenuJSON(t, engine, http.MethodGet,
		"/api/v1/order/pickup-slots?branchId="+uuid.New().String()+"&from=not-a-time", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}
