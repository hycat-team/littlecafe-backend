package handler

import (
	"net/http"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/contracts/openapi"
	ordererrors "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/order/application/errors"
	"github.com/hycat-team/littlecafe-backend/shared/domain/constants/roleslug"
	"github.com/hycat-team/littlecafe-backend/shared/presentation"
)

func TestCreatePickupSlotReturnsCreatedEnvelope(t *testing.T) {
	branchID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	startAt := time.Date(2026, 12, 7, 1, 0, 0, 0, time.UTC)
	endAt := time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC)
	create := &fakeCreatePickupSlot{out: menuSamplePickupSlot()}
	h := NewMenuPickupSlotHandler(create, &fakeUpdatePickupSlot{}, &fakePickupSlotTransition{}, &fakePickupSlotTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Manager, &branchID), func(e *gin.Engine) {
		e.POST("/api/v1/order/pickup-slots", presentation.WrapHandler(h.CreatePickupSlot))
	})

	body := openapi.CreatePickupSlotRequest{BranchId: branchID, StartAt: startAt, EndAt: endAt, Capacity: 10}
	rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/pickup-slots", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Location"); got != "/api/v1/order/pickup-slots/55555555-5555-5555-5555-555555555555" {
		t.Fatalf("Location = %q", got)
	}
	if create.gotInput.BranchID != branchID || create.gotInput.Capacity != 10 {
		t.Fatalf("input = %+v", create.gotInput)
	}
}

func TestUpdatePickupSlotReturnsEnvelope(t *testing.T) {
	slotID := uuid.MustParse("55555555-5555-5555-5555-555555555555")
	branchID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	capacity := 12
	update := &fakeUpdatePickupSlot{out: menuSamplePickupSlot()}
	h := NewMenuPickupSlotHandler(&fakeCreatePickupSlot{}, update, &fakePickupSlotTransition{}, &fakePickupSlotTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Manager, &branchID), func(e *gin.Engine) {
		e.PATCH("/api/v1/order/pickup-slots/:slotId", presentation.WrapHandler(h.UpdatePickupSlot))
	})

	rec := serveMenuJSON(t, engine, http.MethodPatch, "/api/v1/order/pickup-slots/"+slotID.String(), openapi.UpdatePickupSlotRequest{Capacity: &capacity})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if update.gotID != slotID || update.gotInput.Capacity == nil || *update.gotInput.Capacity != capacity {
		t.Fatalf("id/input = %s / %+v", update.gotID, update.gotInput)
	}
}

func TestPublishAndArchivePickupSlotReturnEnvelope(t *testing.T) {
	slotID := uuid.MustParse("55555555-5555-5555-5555-555555555555")
	branchID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	publish := &fakePickupSlotTransition{out: menuSamplePickupSlot()}
	archive := &fakePickupSlotTransition{out: menuSamplePickupSlot()}
	h := NewMenuPickupSlotHandler(&fakeCreatePickupSlot{}, &fakeUpdatePickupSlot{}, publish, archive)
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Manager, &branchID), func(e *gin.Engine) {
		e.POST("/api/v1/order/pickup-slots/:slotId/publish", presentation.WrapHandler(h.PublishPickupSlot))
		e.POST("/api/v1/order/pickup-slots/:slotId/archive", presentation.WrapHandler(h.ArchivePickupSlot))
	})

	for _, action := range []string{"publish", "archive"} {
		rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/pickup-slots/"+slotID.String()+"/"+action, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200: %s", action, rec.Code, rec.Body.String())
		}
		decodeMenuEnvelope(t, rec)
	}
	if publish.gotID != slotID || archive.gotID != slotID {
		t.Fatalf("publish/archive id = %s / %s", publish.gotID, archive.gotID)
	}
}

func TestCreatePickupSlotMapsCapacityConflict(t *testing.T) {
	branchID := uuid.New()
	create := &fakeCreatePickupSlot{err: ordererrors.ErrCapacityBelowReserved()}
	h := NewMenuPickupSlotHandler(create, &fakeUpdatePickupSlot{}, &fakePickupSlotTransition{}, &fakePickupSlotTransition{})
	engine := newMenuTestEngine(uuid.New(), menuRoles(roleslug.Manager, &branchID), func(e *gin.Engine) {
		e.POST("/api/v1/order/pickup-slots", presentation.WrapHandler(h.CreatePickupSlot))
	})

	body := openapi.CreatePickupSlotRequest{
		BranchId: branchID,
		StartAt:  time.Now().UTC(),
		EndAt:    time.Now().UTC().Add(time.Hour),
		Capacity: 1,
	}
	rec := serveMenuJSON(t, engine, http.MethodPost, "/api/v1/order/pickup-slots", body)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
	problem := decodeMenuProblem(t, rec)
	if got := problem["code"]; got != ordererrors.CodeCapacityBelowReserved {
		t.Fatalf("problem.code = %v, want %s", got, ordererrors.CodeCapacityBelowReserved)
	}
}
