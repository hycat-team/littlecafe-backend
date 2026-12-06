package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

func TestListMenuItemsReturnsPage(t *testing.T) {
	list := &fakeListMenuItems{out: &orderdto.MenuItemPage{
		Items: []*orderdto.MenuItemOutput{menuSampleMenuItem()},
	}}
	h := NewMenuAdminHandler(list, &fakeCreateMenuItem{}, &fakeUpdateMenuItem{}, &fakeMenuItemTransition{}, &fakeMenuItemTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Admin, nil), func(e *gin.Engine) {
		e.GET("/api/v1/order/menu-items", presentation.WrapHandler(h.ListMenuItems))
	})

	rec := serveMenuJSON(t, engine, http.MethodGet, "/api/v1/order/menu-items?limit=5&cursor=abc", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !list.gotActor.HasRole(roleslug.Admin) || list.gotInput.Limit != 5 || list.gotInput.Cursor != "abc" {
		t.Fatalf("actor/input = %+v / %+v", list.gotActor, list.gotInput)
	}
	data := decodeMenuEnvelope(t, rec)
	if items, ok := data["items"].([]any); !ok || len(items) != 1 {
		t.Fatalf("items = %#v", data["items"])
	}
}

func TestCreateMenuItemReturnsCreatedEnvelope(t *testing.T) {
	create := &fakeCreateMenuItem{out: menuSampleMenuItem()}
	h := NewMenuAdminHandler(&fakeListMenuItems{}, create, &fakeUpdateMenuItem{}, &fakeMenuItemTransition{}, &fakeMenuItemTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Admin, nil), func(e *gin.Engine) {
		e.POST("/api/v1/order/menu-items", presentation.WrapHandler(h.CreateMenuItem))
	})

	body := openapi.CreateMenuItemRequest{Name: "Cà phê sữa", Price: 25000}
	rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/menu-items", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/api/v1/order/menu-items/11111111-1111-1111-1111-111111111111" {
		t.Fatalf("Location = %q", got)
	}
	if create.gotInput.Name != "Cà phê sữa" || create.gotInput.Price != 25000 {
		t.Fatalf("input = %+v", create.gotInput)
	}
}

func TestCreateMenuItemMapsForbidden(t *testing.T) {
	create := &fakeCreateMenuItem{err: ordererrors.ErrForbidden()}
	h := NewMenuAdminHandler(&fakeListMenuItems{}, create, &fakeUpdateMenuItem{}, &fakeMenuItemTransition{}, &fakeMenuItemTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Manager, ptrUUID(uuid.New())), func(e *gin.Engine) {
		e.POST("/api/v1/order/menu-items", presentation.WrapHandler(h.CreateMenuItem))
	})

	rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/menu-items", openapi.CreateMenuItemRequest{Name: "x", Price: 1})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
	}
}

func TestUpdateMenuItemReturnsEnvelope(t *testing.T) {
	menuItemID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	name := "Cà phê đen"
	update := &fakeUpdateMenuItem{out: menuSampleMenuItem()}
	h := NewMenuAdminHandler(&fakeListMenuItems{}, &fakeCreateMenuItem{}, update, &fakeMenuItemTransition{}, &fakeMenuItemTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Admin, nil), func(e *gin.Engine) {
		e.PATCH("/api/v1/order/menu-items/:menuItemId", presentation.WrapHandler(h.UpdateMenuItem))
	})

	rec := serveMenuJSON(t, engine, http.MethodPatch, "/api/v1/order/menu-items/"+menuItemID.String(), openapi.UpdateMenuItemRequest{Name: &name})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if update.gotID != menuItemID || update.gotInput.Name == nil || *update.gotInput.Name != name {
		t.Fatalf("id/input = %s / %+v", update.gotID, update.gotInput)
	}
}

func TestPublishAndArchiveMenuItemReturnEnvelope(t *testing.T) {
	menuItemID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	publish := &fakeMenuItemTransition{out: menuSampleMenuItem()}
	archive := &fakeMenuItemTransition{out: menuSampleMenuItem()}
	h := NewMenuAdminHandler(&fakeListMenuItems{}, &fakeCreateMenuItem{}, &fakeUpdateMenuItem{}, publish, archive)
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Admin, nil), func(e *gin.Engine) {
		e.POST("/api/v1/order/menu-items/:menuItemId/publish", presentation.WrapHandler(h.PublishMenuItem))
		e.POST("/api/v1/order/menu-items/:menuItemId/archive", presentation.WrapHandler(h.ArchiveMenuItem))
	})

	for _, action := range []string{"publish", "archive"} {
		rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/menu-items/"+menuItemID.String()+"/"+action, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200: %s", action, rec.Code, rec.Body.String())
		}
		decodeMenuEnvelope(t, rec)
	}
	if publish.gotID != menuItemID || archive.gotID != menuItemID {
		t.Fatalf("publish/archive id = %s / %s", publish.gotID, archive.gotID)
	}
}

func ptrUUID(value uuid.UUID) *uuid.UUID { return &value }
