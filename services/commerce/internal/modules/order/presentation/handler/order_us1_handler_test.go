package handler

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

func TestCreateOrderReturnsCreatedEnvelopeWithLocation(t *testing.T) {
	branchID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	menuItemID := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	slotID := uuid.MustParse("55555555-5555-5555-5555-555555555555")
	accountID := uuid.MustParse("66666666-6666-6666-6666-666666666666")

	create := &fakeCreateOrder{out: sampleOrder()}
	h := newHandlerForTest(create, &fakeGetOrder{}, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(accountID, guardianRoles(), func(e *gin.Engine) {
		e.POST("/api/v1/order/orders", presentation.WrapHandler(h.CreateOrder))
	})

	body := openapi.CreateOrderRequest{
		BranchId:      branchID,
		ServiceMode:   openapi.ServiceMode("PRE_ORDER"),
		PaymentMethod: openapi.PaymentMethod("CASH"),
		PickupSlotId:  &slotID,
		Items:         []openapi.CreateOrderItem{{MenuItemId: menuItemID, Quantity: 2}},
	}
	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/order/orders", body)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/api/v1/order/orders/11111111-1111-1111-1111-111111111111" {
		t.Fatalf("Location = %q", got)
	}
	data := decodeOrderEnvelope(t, rec)
	if got := data["id"]; got != "11111111-1111-1111-1111-111111111111" {
		t.Fatalf("data.id = %v", got)
	}
	if create.gotActor.AccountID != accountID {
		t.Fatalf("actor = %s, want %s", create.gotActor.AccountID, accountID)
	}
	if create.gotInput.PickupSlotID == nil || *create.gotInput.PickupSlotID != slotID {
		t.Fatalf("pickupSlotId = %v, want %s", create.gotInput.PickupSlotID, slotID)
	}
	if len(create.gotInput.Items) != 1 || create.gotInput.Items[0].Quantity != 2 {
		t.Fatalf("items = %+v", create.gotInput.Items)
	}
}

func TestCreateOrderRejectsInvalidBody(t *testing.T) {
	h := newHandlerForTest(&fakeCreateOrder{out: sampleOrder()}, &fakeGetOrder{}, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), guardianRoles(), func(e *gin.Engine) {
		e.POST("/api/v1/order/orders", presentation.WrapHandler(h.CreateOrder))
	})

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/order/orders", map[string]any{"serviceMode": "PRE_ORDER"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestCreateOrderMapsUseCaseConflict(t *testing.T) {
	create := &fakeCreateOrder{err: ordererrors.ErrPickupSlotUnavailable()}
	h := newHandlerForTest(create, &fakeGetOrder{}, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), guardianRoles(), func(e *gin.Engine) {
		e.POST("/api/v1/order/orders", presentation.WrapHandler(h.CreateOrder))
	})

	body := openapi.CreateOrderRequest{
		BranchId:      uuid.New(),
		ServiceMode:   openapi.ServiceMode("COUNTER_COLLECTION"),
		PaymentMethod: openapi.PaymentMethod("CASH"),
		Items:         []openapi.CreateOrderItem{{MenuItemId: uuid.New(), Quantity: 1}},
	}
	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/order/orders", body)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	problem := decodeProblem(t, rec)
	if got := problem["code"]; got != ordererrors.CodePickupSlotUnavailable {
		t.Fatalf("problem.code = %v, want %s", got, ordererrors.CodePickupSlotUnavailable)
	}
}

func TestGetOrderReturnsEnvelope(t *testing.T) {
	orderID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	get := &fakeGetOrder{out: sampleOrder()}
	h := newHandlerForTest(&fakeCreateOrder{}, get, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), guardianRoles(), func(e *gin.Engine) {
		e.GET("/api/v1/order/orders/:orderId", presentation.WrapHandler(h.GetOrder))
	})

	rec := serveJSON(t, engine, http.MethodGet, "/api/v1/order/orders/"+orderID.String(), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if get.gotID != orderID {
		t.Fatalf("orderID = %s, want %s", get.gotID, orderID)
	}
	data := decodeOrderEnvelope(t, rec)
	if got := data["status"]; got != string(sampleOrder().Status) {
		t.Fatalf("data.status = %v", got)
	}
}

func TestGetOrderRejectsInvalidID(t *testing.T) {
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{out: sampleOrder()}, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), guardianRoles(), func(e *gin.Engine) {
		e.GET("/api/v1/order/orders/:orderId", presentation.WrapHandler(h.GetOrder))
	})

	rec := serveJSON(t, engine, http.MethodGet, "/api/v1/order/orders/not-a-uuid", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestListOrdersBindsQuery(t *testing.T) {
	branchID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	list := &fakeListOrders{out: &orderdto.OrderPage{Items: []*orderdto.OrderOutput{}, HasMore: false}}
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, list, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), guardianRoles(), func(e *gin.Engine) {
		e.GET("/api/v1/order/orders", presentation.WrapHandler(h.ListOrders))
	})

	rec := serveJSON(t, engine, http.MethodGet, "/api/v1/order/orders?limit=5&status=PAID&branchId="+branchID.String(), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if list.gotInput.Limit != 5 {
		t.Fatalf("limit = %d, want 5", list.gotInput.Limit)
	}
	if list.gotInput.Status == nil || string(*list.gotInput.Status) != "PAID" {
		t.Fatalf("status filter = %v", list.gotInput.Status)
	}
	if list.gotInput.BranchID == nil || *list.gotInput.BranchID != branchID {
		t.Fatalf("branch filter = %v", list.gotInput.BranchID)
	}
}

func TestListOrdersRejectsInvalidQuery(t *testing.T) {
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, &fakeListOrders{out: &orderdto.OrderPage{}}, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), guardianRoles(), func(e *gin.Engine) {
		e.GET("/api/v1/order/orders", presentation.WrapHandler(h.ListOrders))
	})

	rec := serveJSON(t, engine, http.MethodGet, "/api/v1/order/orders?limit=not-a-number", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestCancelOrderReturnsEnvelope(t *testing.T) {
	orderID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	cancel := &fakeCancelOrder{out: sampleOrder()}
	h := newHandlerForTest(&fakeCreateOrder{}, &fakeGetOrder{}, &fakeListOrders{}, cancel, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.New(), guardianRoles(), func(e *gin.Engine) {
		e.POST("/api/v1/order/orders/:orderId/cancel", presentation.WrapHandler(h.CancelOrder))
	})

	rec := serveJSON(t, engine, http.MethodPost, "/api/v1/order/orders/"+orderID.String()+"/cancel", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if cancel.gotID != orderID {
		t.Fatalf("orderID = %s, want %s", cancel.gotID, orderID)
	}
}

func TestHandlersRequireAuthentication(t *testing.T) {
	h := newHandlerForTest(&fakeCreateOrder{out: sampleOrder()}, &fakeGetOrder{out: sampleOrder()}, &fakeListOrders{}, &fakeCancelOrder{}, &fakeFulfillment{}, &fakeWalkInOrder{})
	engine := newTestEngine(uuid.Nil, nil, func(e *gin.Engine) {
		e.GET("/api/v1/order/orders/:orderId", presentation.WrapHandler(h.GetOrder))
	})

	rec := serveJSON(t, engine, http.MethodGet, "/api/v1/order/orders/"+uuid.New().String(), nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401: %s", rec.Code, rec.Body.String())
	}
}
