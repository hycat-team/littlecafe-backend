package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

func TestFulfillmentActionsReturnEnvelope(t *testing.T) {
	orderID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	fulfill := &fakeFulfillment{out: sampleOrder()}
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, &fakeListOrders{}, &fakeCancelOrder{}, fulfill, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), staffRoles(uuid.New()), func(e *gin.Engine) {
		e.POST("/api/v1/order/orders/:orderId/accept", presentation.WrapHandler(h.AcceptOrder))
		e.POST("/api/v1/order/orders/:orderId/serve", presentation.WrapHandler(h.ServeOrder))
		e.POST("/api/v1/order/orders/:orderId/complete", presentation.WrapHandler(h.CompleteOrder))
	})

	cases := []struct {
		action string
		want   string
	}{
		{action: "accept", want: "accept"},
		{action: "serve", want: "serve"},
		{action: "complete", want: "complete"},
	}
	for _, tc := range cases {
		t.Run(tc.action, func(t *testing.T) {
			rec := serveJSON(t, engine, http.MethodPost, "/api/v1/order/orders/"+orderID.String()+"/"+tc.action, nil)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
			}
			if fulfill.called != tc.want {
				t.Fatalf("called = %q, want %q", fulfill.called, tc.want)
			}
			decodeOrderEnvelope(t, rec)
		})
	}
}

func TestFulfillmentMapsInvalidState(t *testing.T) {
	fulfill := &fakeFulfillment{err: ordererrors.ErrInvalidState()}
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, &fakeListOrders{}, &fakeCancelOrder{}, fulfill, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), staffRoles(uuid.New()), func(e *gin.Engine) {
		e.POST("/api/v1/order/orders/:orderId/accept", presentation.WrapHandler(h.AcceptOrder))
	})

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/order/orders/"+uuid.New().String()+"/accept", nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	problem := decodeProblem(t, rec)
	if got := problem["code"]; got != ordererrors.CodeOrderInvalidState {
		t.Fatalf("problem.code = %v, want %s", got, ordererrors.CodeOrderInvalidState)
	}
}

func TestCreateWalkInOrderReturnsCreatedEnvelope(t *testing.T) {
	branchID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	menuItemID := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	walkIn := &fakeWalkInOrder{out: sampleOrder()}
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, walkIn)
	engine := newTestEngine(uuid.New(), staffRoles(branchID), func(e *gin.Engine) {
		e.POST("/api/v1/order/walk-in-orders", presentation.WrapHandler(h.CreateWalkInOrder))
	})

	body := openapi.CreateWalkInOrderRequest{
		BranchId:      branchID,
		PaymentMethod: openapi.PaymentMethod("CASH"),
		Items:         []openapi.CreateOrderItem{{MenuItemId: menuItemID, Quantity: 1}},
	}
	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/order/walk-in-orders", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if walkIn.gotInput.ServiceMode != orderconstants.ServiceModeWalkIn {
		t.Fatalf("serviceMode = %q, want WALK_IN", walkIn.gotInput.ServiceMode)
	}
	if walkIn.gotInput.BranchID != branchID {
		t.Fatalf("branchID = %s, want %s", walkIn.gotInput.BranchID, branchID)
	}
	decodeOrderEnvelope(t, rec)
}

func TestCreateWalkInOrderMapsForbidden(t *testing.T) {
	walkIn := &fakeWalkInOrder{err: ordererrors.ErrForbidden()}
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, walkIn)
	engine := newTestEngine(uuid.New(), staffRoles(uuid.New()), func(e *gin.Engine) {
		e.POST("/api/v1/order/walk-in-orders", presentation.WrapHandler(h.CreateWalkInOrder))
	})

	body := openapi.CreateWalkInOrderRequest{
		BranchId:      uuid.New(),
		PaymentMethod: openapi.PaymentMethod("CASH"),
		Items:         []openapi.CreateOrderItem{{MenuItemId: uuid.New(), Quantity: 1}},
	}
	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/order/walk-in-orders", body)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
	}
}
