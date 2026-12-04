package security

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
	"github.com/hycat-team/littlecafe-backend/shared/application/constants/apperror"
)

type fakeAuthStateStore struct {
	state *ports.AuthState
	err   error
	set   bool
}

func (f *fakeAuthStateStore) Get(context.Context, uuid.UUID) (*ports.AuthState, error) {
	return f.state, f.err
}

func (f *fakeAuthStateStore) Set(_ context.Context, _ uuid.UUID, _ ports.AuthState) error {
	f.set = true
	return nil
}

func (f *fakeAuthStateStore) Delete(context.Context, uuid.UUID) error { return nil }

type fakeAccountRepo struct {
	domainrepositories.AccountRepository
	account *entities.Account
	err     error
}

func (f fakeAccountRepo) GetByID(context.Context, uuid.UUID) (*entities.Account, error) {
	return f.account, f.err
}

func TestAuthStateCheckerCacheHit(t *testing.T) {
	accountID := uuid.New()
	checker := NewAuthStateChecker(
		&fakeAuthStateStore{state: &ports.AuthState{Version: 3, Status: constants.AccountStatusActive}},
		fakeAccountRepo{},
	)
	if err := checker.Check(context.Background(), accountID, 3); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestAuthStateCheckerVersionMismatch(t *testing.T) {
	checker := NewAuthStateChecker(
		&fakeAuthStateStore{state: &ports.AuthState{Version: 3, Status: constants.AccountStatusActive}},
		fakeAccountRepo{},
	)
	err := checker.Check(context.Background(), uuid.New(), 2)
	if appErr := apperror.From(err); appErr == nil || appErr.Status != http.StatusUnauthorized {
		t.Fatalf("error = %v, want 401", err)
	}
}

func TestAuthStateCheckerDisabled(t *testing.T) {
	checker := NewAuthStateChecker(
		&fakeAuthStateStore{state: &ports.AuthState{Version: 3, Status: constants.AccountStatusDisabled}},
		fakeAccountRepo{},
	)
	err := checker.Check(context.Background(), uuid.New(), 3)
	if appErr := apperror.From(err); appErr == nil || appErr.Status != http.StatusForbidden {
		t.Fatalf("error = %v, want 403", err)
	}
}

func TestAuthStateCheckerCacheMissLoadsDB(t *testing.T) {
	accountID := uuid.New()
	store := &fakeAuthStateStore{err: ports.ErrAuthStateNotFound}
	account := &entities.Account{Status: constants.AccountStatusActive, TokenVersion: 4}
	checker := NewAuthStateChecker(store, fakeAccountRepo{account: account})

	if err := checker.Check(context.Background(), accountID, 4); err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !store.set {
		t.Fatal("cache miss must populate the auth-state cache")
	}
}

func TestAuthStateCheckerRedisFailureFallsBackToDB(t *testing.T) {
	account := &entities.Account{Status: constants.AccountStatusActive, TokenVersion: 5}
	checker := NewAuthStateChecker(
		&fakeAuthStateStore{err: errors.New("redis down")},
		fakeAccountRepo{account: account},
	)
	if err := checker.Check(context.Background(), uuid.New(), 5); err != nil {
		t.Fatalf("Check: %v", err)
	}
}

func TestAuthStateCheckerDBFailureIsUnavailable(t *testing.T) {
	checker := NewAuthStateChecker(
		&fakeAuthStateStore{err: errors.New("redis down")},
		fakeAccountRepo{err: errors.New("db down")},
	)
	err := checker.Check(context.Background(), uuid.New(), 1)
	if appErr := apperror.From(err); appErr == nil || appErr.Status != http.StatusServiceUnavailable {
		t.Fatalf("error = %v, want 503", err)
	}
}
