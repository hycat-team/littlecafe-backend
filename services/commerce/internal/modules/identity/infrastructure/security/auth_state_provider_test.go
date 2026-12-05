package security

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/application/ports"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/constants"
	"github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/entities"
	domainrepositories "github.com/hycat-team/littlecafe-backend/services/commerce/internal/modules/identity/domain/repositories"
)

type providerStore struct {
	state     *ports.AuthState
	getErr    error
	setErr    error
	deleteErr error
	sets      int
	deletes   int
}

func (s *providerStore) Get(context.Context, uuid.UUID) (*ports.AuthState, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.state == nil {
		return nil, ports.ErrAuthStateNotFound
	}
	copy := *s.state
	return &copy, nil
}
func (s *providerStore) Set(_ context.Context, _ uuid.UUID, state ports.AuthState) error {
	s.sets++
	s.state = &state
	return s.setErr
}
func (s *providerStore) Delete(context.Context, uuid.UUID) error {
	s.deletes++
	s.state = nil
	return s.deleteErr
}

type providerAccounts struct {
	domainrepositories.AccountRepository
	accounts []*entities.Account
	err      error
	calls    int
}

func (a *providerAccounts) GetByID(context.Context, uuid.UUID) (*entities.Account, error) {
	if a.err != nil {
		return nil, a.err
	}
	index := a.calls
	a.calls++
	if index >= len(a.accounts) {
		return a.accounts[len(a.accounts)-1], nil
	}
	return a.accounts[index], nil
}

type noopLogger struct{}

func (noopLogger) Debug(string, ...zap.Field) {}
func (noopLogger) Info(string, ...zap.Field)  {}
func (noopLogger) Warn(string, ...zap.Field)  {}
func (noopLogger) Error(string, ...zap.Field) {}
func (noopLogger) Fatal(string, ...zap.Field) {}

func providerAccount(version int64, status constants.AccountStatus) *entities.Account {
	return &entities.Account{TokenVersion: version, Status: status}
}

func TestAuthStateProviderCacheHitSkipsDB(t *testing.T) {
	store := &providerStore{state: &ports.AuthState{Version: 3, Status: constants.AccountStatusActive}}
	accounts := &providerAccounts{accounts: []*entities.Account{providerAccount(9, constants.AccountStatusDisabled)}}
	provider := NewAuthStateProvider(store, accounts, noopLogger{})

	state, err := provider.Load(context.Background(), uuid.New())
	if err != nil || state.Version != 3 {
		t.Fatalf("state = %+v, err = %v", state, err)
	}
	if accounts.calls != 0 {
		t.Fatalf("cache hit must not read DB, calls = %d", accounts.calls)
	}
}

func TestAuthStateProviderCacheMissSetsAndValidates(t *testing.T) {
	store := &providerStore{}
	accounts := &providerAccounts{accounts: []*entities.Account{
		providerAccount(4, constants.AccountStatusActive),
		providerAccount(4, constants.AccountStatusActive),
	}}
	provider := NewAuthStateProvider(store, accounts, noopLogger{})

	state, err := provider.Load(context.Background(), uuid.New())
	if err != nil || state.Version != 4 {
		t.Fatalf("state = %+v, err = %v", state, err)
	}
	if store.sets != 1 || store.deletes != 0 {
		t.Fatalf("sets = %d, deletes = %d", store.sets, store.deletes)
	}
}

func TestAuthStateProviderValidateAfterSetDeletesStaleValue(t *testing.T) {
	store := &providerStore{}
	accounts := &providerAccounts{accounts: []*entities.Account{
		providerAccount(4, constants.AccountStatusActive),
		providerAccount(5, constants.AccountStatusActive),
	}}
	provider := NewAuthStateProvider(store, accounts, noopLogger{})

	state, err := provider.Load(context.Background(), uuid.New())
	if err != nil || state.Version != 5 {
		t.Fatalf("state = %+v, err = %v", state, err)
	}
	if store.sets != 1 || store.deletes != 1 {
		t.Fatalf("sets = %d, deletes = %d", store.sets, store.deletes)
	}
}

func TestAuthStateProviderAccountNotFound(t *testing.T) {
	provider := NewAuthStateProvider(&providerStore{}, &providerAccounts{accounts: []*entities.Account{nil}}, noopLogger{})
	if _, err := provider.Load(context.Background(), uuid.New()); !errors.Is(err, ErrAccountNotFound) {
		t.Fatalf("err = %v, want ErrAccountNotFound", err)
	}
}

func TestAuthStateProviderRedisErrorFallsBackToDB(t *testing.T) {
	store := &providerStore{getErr: errors.New("redis down")}
	accounts := &providerAccounts{accounts: []*entities.Account{
		providerAccount(6, constants.AccountStatusActive),
		providerAccount(6, constants.AccountStatusActive),
	}}
	provider := NewAuthStateProvider(store, accounts, noopLogger{})

	state, err := provider.Load(context.Background(), uuid.New())
	if err != nil || state.Version != 6 {
		t.Fatalf("state = %+v, err = %v", state, err)
	}
}

func TestAuthStateProviderDelete(t *testing.T) {
	store := &providerStore{}
	provider := NewAuthStateProvider(store, &providerAccounts{}, noopLogger{})
	if err := provider.Delete(context.Background(), uuid.New()); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if store.deletes != 1 {
		t.Fatalf("deletes = %d", store.deletes)
	}
}
