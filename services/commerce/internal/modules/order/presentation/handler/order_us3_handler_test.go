package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

func managerRoles(branchID uuid.UUID) []contextutils.Role {
	return []contextutils.Role{{Slug: roleslug.Manager, BranchID: &branchID}}
}

func TestManagerListOrdersPassesBranchGrant(t *testing.T) {
	branchID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	next := "cursor-page-2"
	list := &fakeListOrders{out: &orderdto.OrderPage{
		Items:      []*orderdto.OrderOutput{sampleOrder()},
		NextCursor: next,
		HasMore:    true,
	}}
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, list, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), managerRoles(branchID), func(e *gin.Engine) {
		e.GET("/api/v1/order/orders", presentation.WrapHandler(h.ListOrders))
	})

	rec := serveJSON(t, engine, http.MethodGet, "/api/v1/order/orders?limit=10", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !list.gotActor.HasBranchRole(roleslug.Manager, branchID) {
		t.Fatalf("manager branch grant missing from actor: %+v", list.gotActor.Grants)
	}
	data := decodeOrderEnvelope(t, rec)
	if got := data["hasMore"]; got != true {
		t.Fatalf("hasMore = %v, want true", got)
	}
	if got := data["nextCursor"]; got != next {
		t.Fatalf("nextCursor = %v, want %s", got, next)
	}
}

func TestManagerListOrdersRejectsInvalidCursor(t *testing.T) {
	branchID := uuid.New()
	list := &fakeListOrders{err: ordererrors.ErrInvalidInput("validation.param.invalid")}
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, list, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), managerRoles(branchID), func(e *gin.Engine) {
		e.GET("/api/v1/order/orders", presentation.WrapHandler(h.ListOrders))
	})

	rec := serveJSON(t, engine, http.MethodGet, "/api/v1/order/orders?cursor=broken", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestManagerGetOrderReturnsEnvelope(t *testing.T) {
	branchID := uuid.New()
	orderID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	get := &fakeGetOrder{out: sampleOrder()}
	h := newHandlerForTest(&fakeCreateOrder{}, get, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), managerRoles(branchID), func(e *gin.Engine) {
		e.GET("/api/v1/order/orders/:orderId", presentation.WrapHandler(h.GetOrder))
	})

	rec := serveJSON(t, engine, http.MethodGet, "/api/v1/order/orders/"+orderID.String(), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !get.gotActor.HasBranchRole(roleslug.Manager, branchID) {
		t.Fatalf("manager branch grant missing from actor: %+v", get.gotActor.Grants)
	}
	decodeOrderEnvelope(t, rec)
}
