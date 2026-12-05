package messaging

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	sharedrepos "github.com/hycat-team/littlecafe-backend/shared/domain/repositories"
)

type fakeOutbox struct {
	records []sharedrepos.OutboxRecord
	err     error
}

func (f *fakeOutbox) Create(_ context.Context, record *sharedrepos.OutboxRecord) error {
	if f.err != nil {
		return f.err
	}
	f.records = append(f.records, *record)
	return nil
}
func (f *fakeOutbox) ClaimToPublish(context.Context, int, int, time.Duration) ([]sharedrepos.OutboxRecord, error) {
	return nil, nil
}
func (f *fakeOutbox) MarkPublished(context.Context, uuid.UUID) error     { return nil }
func (f *fakeOutbox) MarkFailed(context.Context, uuid.UUID, error) error { return nil }
func (f *fakeOutbox) DeletePublishedBefore(context.Context, time.Time) (int64, error) {
	return 0, nil
}
func (f *fakeOutbox) CountPending(context.Context) (int64, error) { return 0, nil }
func (f *fakeOutbox) CountFailed(context.Context) (int64, error)  { return 0, nil }
func (f *fakeOutbox) OldestPendingAge(context.Context) (time.Duration, error) {
	return 0, nil
}
func (f *fakeOutbox) SendNotification(context.Context) error { return nil }

type fakeAuthStateStore struct {
	deleted []uuid.UUID
	err     error
}

func (f *fakeAuthStateStore) Get(context.Context, uuid.UUID) (*ports.AuthState, error) {
	return nil, ports.ErrAuthStateNotFound
}
func (f *fakeAuthStateStore) Set(context.Context, uuid.UUID, ports.AuthState) error { return nil }
func (f *fakeAuthStateStore) Delete(_ context.Context, accountID uuid.UUID) error {
	if f.err != nil {
		return f.err
	}
	f.deleted = append(f.deleted, accountID)
	return nil
}

func TestAuthStateInvalidatorCreatesLocalOutboxRecord(t *testing.T) {
	outbox := &fakeOutbox{}
	invalidator := NewAuthStateInvalidator(outbox)
	accountID := uuid.New()

	if err := invalidator.Invalidate(context.Background(), accountID); err != nil {
		t.Fatalf("Invalidate: %v", err)
	}
	if len(outbox.records) != 1 {
		t.Fatalf("records = %d", len(outbox.records))
	}
	record := outbox.records[0]
	if record.Topic != ports.AuthStateInvalidationTopic {
		t.Fatalf("topic = %q", record.Topic)
	}
	if record.Status != sharedrepos.OutboxStatusPending {
		t.Fatalf("status = %q", record.Status)
	}
	if string(record.Payload) != `{"accountId":"`+accountID.String()+`"}` {
		t.Fatalf("payload = %s", record.Payload)
	}
}

func TestAuthStateInvalidatorPropagatesOutboxError(t *testing.T) {
	invalidator := NewAuthStateInvalidator(&fakeOutbox{err: errors.New("db down")})
	if err := invalidator.Invalidate(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

func TestAuthStateInvalidationHandlerDeletesCache(t *testing.T) {
	store := &fakeAuthStateStore{}
	handler := NewAuthStateInvalidationHandler(store)
	accountID := uuid.New()
	record := sharedrepos.OutboxRecord{
		Topic:   ports.AuthStateInvalidationTopic,
		Payload: sharedrepos.JSONField(`{"accountId":"` + accountID.String() + `"}`),
	}

	if err := handler.Handle(context.Background(), record); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if len(store.deleted) != 1 || store.deleted[0] != accountID {
		t.Fatalf("deleted = %v", store.deleted)
	}
}

func TestAuthStateInvalidationHandlerRejectsBadPayload(t *testing.T) {
	handler := NewAuthStateInvalidationHandler(&fakeAuthStateStore{})
	if err := handler.Handle(context.Background(), sharedrepos.OutboxRecord{Payload: sharedrepos.JSONField(`{"accountId":"bad"}`)}); err == nil {
		t.Fatal("expected invalid account id error")
	}
	if err := handler.Handle(context.Background(), sharedrepos.OutboxRecord{Payload: sharedrepos.JSONField(`not-json`)}); err == nil {
		t.Fatal("expected invalid payload error")
	}
}

func TestAuthStateInvalidationHandlerPropagatesDeleteError(t *testing.T) {
	store := &fakeAuthStateStore{err: errors.New("redis down")}
	handler := NewAuthStateInvalidationHandler(store)
	record := sharedrepos.OutboxRecord{Payload: sharedrepos.JSONField(`{"accountId":"` + uuid.NewString() + `"}`)}
	if err := handler.Handle(context.Background(), record); err == nil {
		t.Fatal("expected delete error")
	}
}

var _ sharedrepos.OutboxRepository = (*fakeOutbox)(nil)
var _ ports.AuthStateStore = (*fakeAuthStateStore)(nil)
