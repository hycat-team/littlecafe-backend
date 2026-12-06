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

type menuStubLogger struct{}

func (menuStubLogger) Debug(string, ...zap.Field) {}
func (menuStubLogger) Info(string, ...zap.Field)  {}
func (menuStubLogger) Warn(string, ...zap.Field)  {}
func (menuStubLogger) Error(string, ...zap.Field) {}
func (menuStubLogger) Fatal(string, ...zap.Field) {}

type fakeListMenu struct {
	out      *orderdto.MenuPage
	err      error
	gotInput orderdto.ListMenuInput
}

func (f *fakeListMenu) Execute(_ context.Context, input orderdto.ListMenuInput) (*orderdto.MenuPage, error) {
	f.gotInput = input
	return f.out, f.err
}

type fakeListPickupSlots struct {
	out      *orderdto.PickupSlotPage
	err      error
	gotInput orderdto.ListPickupSlotsInput
}

func (f *fakeListPickupSlots) Execute(_ context.Context, input orderdto.ListPickupSlotsInput) (*orderdto.PickupSlotPage, error) {
	f.gotInput = input
	return f.out, f.err
}

type fakeListMenuItems struct {
	out      *orderdto.MenuItemPage
	err      error
	gotActor orderdto.Actor
	gotInput orderdto.ListMenuItemsInput
}

func (f *fakeListMenuItems) Execute(_ context.Context, actor orderdto.Actor, input orderdto.ListMenuItemsInput) (*orderdto.MenuItemPage, error) {
	f.gotActor = actor
	f.gotInput = input
	return f.out, f.err
}

type fakeCreateMenuItem struct {
	out      *orderdto.MenuItemOutput
	err      error
	gotInput orderdto.CreateMenuItemInput
}

func (f *fakeCreateMenuItem) Execute(_ context.Context, _ orderdto.Actor, input orderdto.CreateMenuItemInput) (*orderdto.MenuItemOutput, error) {
	f.gotInput = input
	return f.out, f.err
}

type fakeUpdateMenuItem struct {
	out      *orderdto.MenuItemOutput
	err      error
	gotID    uuid.UUID
	gotInput orderdto.UpdateMenuItemInput
}

func (f *fakeUpdateMenuItem) Execute(_ context.Context, _ orderdto.Actor, id uuid.UUID, input orderdto.UpdateMenuItemInput) (*orderdto.MenuItemOutput, error) {
	f.gotID = id
	f.gotInput = input
	return f.out, f.err
}

type fakeMenuItemTransition struct {
	out    *orderdto.MenuItemOutput
	err    error
	called string
	gotID  uuid.UUID
}

func (f *fakeMenuItemTransition) Execute(_ context.Context, _ orderdto.Actor, id uuid.UUID) (*orderdto.MenuItemOutput, error) {
	f.gotID = id
	return f.out, f.err
}

type fakeListOverrides struct {
	out       *orderdto.OverridePage
	err       error
	gotItem   uuid.UUID
	gotBranch uuid.UUID
}

func (f *fakeListOverrides) Execute(_ context.Context, _ orderdto.Actor, menuItemID, branchID uuid.UUID) (*orderdto.OverridePage, error) {
	f.gotItem = menuItemID
	f.gotBranch = branchID
	return f.out, f.err
}

type fakeProposeOverride struct {
	out      *orderdto.OverrideOutput
	err      error
	gotInput orderdto.ProposeOverrideInput
}

func (f *fakeProposeOverride) Execute(_ context.Context, _ orderdto.Actor, input orderdto.ProposeOverrideInput) (*orderdto.OverrideOutput, error) {
	f.gotInput = input
	return f.out, f.err
}

type fakeOverrideTransition struct {
	out    *orderdto.OverrideOutput
	err    error
	called string
	gotID  uuid.UUID
}

func (f *fakeOverrideTransition) Execute(_ context.Context, _ orderdto.Actor, id uuid.UUID) (*orderdto.OverrideOutput, error) {
	f.gotID = id
	return f.out, f.err
}

type fakeCreatePickupSlot struct {
	out      *orderdto.PickupSlotOutput
	err      error
	gotInput orderdto.CreatePickupSlotInput
}

func (f *fakeCreatePickupSlot) Execute(_ context.Context, _ orderdto.Actor, input orderdto.CreatePickupSlotInput) (*orderdto.PickupSlotOutput, error) {
	f.gotInput = input
	return f.out, f.err
}

type fakeUpdatePickupSlot struct {
	out      *orderdto.PickupSlotOutput
	err      error
	gotID    uuid.UUID
	gotInput orderdto.UpdatePickupSlotInput
}

func (f *fakeUpdatePickupSlot) Execute(_ context.Context, _ orderdto.Actor, id uuid.UUID, input orderdto.UpdatePickupSlotInput) (*orderdto.PickupSlotOutput, error) {
	f.gotID = id
	f.gotInput = input
	return f.out, f.err
}

type fakePickupSlotTransition struct {
	out    *orderdto.PickupSlotOutput
	err    error
	called string
	gotID  uuid.UUID
}

func (f *fakePickupSlotTransition) Execute(_ context.Context, _ orderdto.Actor, id uuid.UUID) (*orderdto.PickupSlotOutput, error) {
	f.gotID = id
	return f.out, f.err
}

func menuSampleMenuItem() *orderdto.MenuItemOutput {
	return &orderdto.MenuItemOutput{
		ID:        uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		Name:      "Cà phê sữa",
		Price:     25000,
		Status:    orderconstants.MenuItemStatusPublished,
		Available: true,
		CreatedAt: time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC),
	}
}

func menuSampleOverride() *orderdto.OverrideOutput {
	return &orderdto.OverrideOutput{
		ID:          uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		MenuItemID:  uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		BranchID:    uuid.MustParse("33333333-3333-3333-3333-333333333333"),
		Price:       30000,
		EffectiveAt: time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC),
		Status:      orderconstants.OverrideStatusApproved,
		ProposedBy:  uuid.MustParse("44444444-4444-4444-4444-444444444444"),
		CreatedAt:   time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC),
	}
}

func menuSamplePickupSlot() *orderdto.PickupSlotOutput {
	return &orderdto.PickupSlotOutput{
		ID:        uuid.MustParse("55555555-5555-5555-5555-555555555555"),
		BranchID:  uuid.MustParse("33333333-3333-3333-3333-333333333333"),
		StartAt:   time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC),
		EndAt:     time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC),
		Capacity:  10,
		Reserved:  2,
		Available: 8,
		Status:    orderconstants.PickupSlotStatusPublished,
		CreatedAt: time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 12, 6, 1, 0, 0, 0, time.UTC),
	}
}

func menuRoles(slug roleslug.RoleSlug, branchID *uuid.UUID) []contextutils.Role {
	return []contextutils.Role{{Slug: slug, BranchID: branchID}}
}

func newMenuTestEngine(userID uuid.UUID, roles []contextutils.Role, register func(*gin.Engine)) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(middleware.GlobalErrorHandler(menuStubLogger{}, "test"))
	engine.Use(func(c *gin.Context) {
		if userID != uuid.Nil {
			contextutils.SetAuth(c, userID, "", roles, "access-token")
		}
		c.Next()
	})
	register(engine)
	return engine
}

func serveMenuJSON(t *testing.T, engine *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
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

func decodeMenuEnvelope(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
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

func decodeMenuProblem(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var problem map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	return problem
}
