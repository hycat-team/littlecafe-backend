package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	orderdto "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/dto"
	orderconstants "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/domain/constants"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/pkg/utils/contextutils"
	"github.com/hycat-team/littlecafe-backend/shared/presentation/middleware"
)

type stubLogger struct{}

func (stubLogger) Debug(string, ...zap.Field) {}
func (stubLogger) Info(string, ...zap.Field)  {}
func (stubLogger) Warn(string, ...zap.Field)  {}
func (stubLogger) Error(string, ...zap.Field) {}
func (stubLogger) Fatal(string, ...zap.Field) {}

type fakeCreateOrder struct {
	out      *orderdto.OrderOutput
	err      error
	gotActor orderdto.Actor
	gotInput orderdto.CreateOrderInput
}

func (f *fakeCreateOrder) Execute(_ context.Context, actor orderdto.Actor, input orderdto.CreateOrderInput) (*orderdto.OrderOutput, error) {
	f.gotActor = actor
	f.gotInput = input
	return f.out, f.err
}

type fakeGetOrder struct {
	out      *orderdto.OrderOutput
	err      error
	gotActor orderdto.Actor
	gotID    uuid.UUID
}

func (f *fakeGetOrder) Execute(_ context.Context, actor orderdto.Actor, orderID uuid.UUID) (*orderdto.OrderOutput, error) {
	f.gotActor = actor
	f.gotID = orderID
	return f.out, f.err
}

type fakeListOrders struct {
	out      *orderdto.OrderPage
	err      error
	gotActor orderdto.Actor
	gotInput orderdto.ListOrdersInput
}

func (f *fakeListOrders) Execute(_ context.Context, actor orderdto.Actor, input orderdto.ListOrdersInput) (*orderdto.OrderPage, error) {
	f.gotActor = actor
	f.gotInput = input
	return f.out, f.err
}

type fakeCancelOrder struct {
	out      *orderdto.OrderOutput
	err      error
	gotActor orderdto.Actor
	gotID    uuid.UUID
}

func (f *fakeCancelOrder) Execute(_ context.Context, actor orderdto.Actor, orderID uuid.UUID) (*orderdto.OrderOutput, error) {
	f.gotActor = actor
	f.gotID = orderID
	return f.out, f.err
}

type fakeFulfillment struct {
	out    *orderdto.OrderOutput
	err    error
	called string
}

func (f *fakeFulfillment) Accept(context.Context, orderdto.Actor, uuid.UUID) (*orderdto.OrderOutput, error) {
	f.called = "accept"
	return f.out, f.err
}

func (f *fakeFulfillment) Serve(context.Context, orderdto.Actor, uuid.UUID) (*orderdto.OrderOutput, error) {
	f.called = "serve"
	return f.out, f.err
}

func (f *fakeFulfillment) Complete(context.Context, orderdto.Actor, uuid.UUID) (*orderdto.OrderOutput, error) {
	f.called = "complete"
	return f.out, f.err
}

type fakeWalkInOrder struct {
	out      *orderdto.OrderOutput
	err      error
	gotInput orderdto.CreateOrderInput
}

func (f *fakeWalkInOrder) Execute(_ context.Context, _ orderdto.Actor, input orderdto.CreateOrderInput) (*orderdto.OrderOutput, error) {
	f.gotInput = input
	return f.out, f.err
}

func sampleOrder() *orderdto.OrderOutput {
	method := orderconstants.PaymentMethodCash
	return &orderdto.OrderOutput{
		ID:            uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		BranchID:      uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		ServiceMode:   orderconstants.ServiceModeCounterCollection,
		Status:        orderconstants.OrderStatusPendingPayment,
		Subtotal:      50000,
		Total:         50000,
		PaymentMethod: &method,
		Lines: []orderdto.OrderLineOutput{
			{
				ID:         uuid.MustParse("33333333-3333-3333-3333-333333333333"),
				MenuItemID: uuid.MustParse("44444444-4444-4444-4444-444444444444"),
				ItemName:   "Cà phê sữa",
				UnitPrice:  25000,
				Quantity:   2,
				LineTotal:  50000,
			},
		},
		CreatedAt: time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC),
	}
}

func guardianRoles() []contextutils.Role {
	return []contextutils.Role{{Slug: roleslug.Guardian}}
}

func staffRoles(branchID uuid.UUID) []contextutils.Role {
	return []contextutils.Role{{Slug: roleslug.Staff, BranchID: &branchID}}
}

func newTestEngine(userID uuid.UUID, roles []contextutils.Role, register func(*gin.Engine)) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(middleware.GlobalErrorHandler(stubLogger{}, "test"))
	engine.Use(func(c *gin.Context) {
		if userID != uuid.Nil {
			contextutils.SetAuth(c, userID, "guardian@example.com", roles, "access-token")
		}
		c.Next()
	})
	register(engine)
	return engine
}

func newHandlerForTest(
	create CreateOrderUseCase,
	get GetOrderUseCase,
	list ListOrdersUseCase,
	cancel CancelOrderUseCase,
	fulfill FulfillmentUseCase,
	walkIn WalkInOrderUseCase,
) *Handler {
	return NewHandler(create, get, list, cancel, fulfill, walkIn)
}

func serveJSON(t *testing.T, engine *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var payload []byte
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		payload = raw
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func decodeOrderEnvelope(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated {
		t.Fatalf("expected success status, got %d: %s", rec.Code, rec.Body.String())
	}
	var envelope map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	data, ok := envelope["data"].(map[string]any)
	if !ok {
		t.Fatalf("envelope data is not an object: %s", rec.Body.String())
	}
	return data
}

func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var problem map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	return problem
}
