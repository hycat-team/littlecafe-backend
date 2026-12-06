package caching

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	sharedcaching "github.com/hycat-team/littlecafe-backend/shared/infrastructure/caching"
)

type fakeCacheEntry struct {
	value string
	ttl   time.Duration
}

type fakeCache struct {
	mu      sync.Mutex
	entries map[string]fakeCacheEntry
}

func newFakeCache() *fakeCache {
	return &fakeCache{entries: make(map[string]fakeCacheEntry)}
}

func (f *fakeCache) Get(_ context.Context, key string, dest interface{}) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry, ok := f.entries[key]
	if !ok {
		return sharedcaching.ErrKeyNotFound
	}
	return json.Unmarshal([]byte(entry.value), dest)
}

func (f *fakeCache) Set(_ context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	f.setRaw(key, string(data), ttl)
	return nil
}

func (f *fakeCache) GetRaw(_ context.Context, key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry, ok := f.entries[key]
	if !ok {
		return "", sharedcaching.ErrKeyNotFound
	}
	return entry.value, nil
}

func (f *fakeCache) TakeRaw(_ context.Context, key string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry, ok := f.entries[key]
	if !ok {
		return "", sharedcaching.ErrKeyNotFound
	}
	delete(f.entries, key)
	return entry.value, nil
}

func (f *fakeCache) SetRaw(_ context.Context, key string, value string, ttl time.Duration) error {
	f.setRaw(key, value, ttl)
	return nil
}

func (f *fakeCache) Del(_ context.Context, keys ...string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, key := range keys {
		delete(f.entries, key)
	}
	return nil
}

func (f *fakeCache) Exists(_ context.Context, keys ...string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, key := range keys {
		if _, ok := f.entries[key]; ok {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeCache) MGet(context.Context, interface{}, ...string) error {
	return errors.New("fake cache: MGet is not implemented")
}

func (f *fakeCache) setRaw(key, value string, ttl time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.entries[key] = fakeCacheEntry{value: value, ttl: ttl}
}

func (f *fakeCache) entry(key string) (fakeCacheEntry, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry, ok := f.entries[key]
	return entry, ok
}

func (f *fakeCache) has(key string) bool {
	_, ok := f.entry(key)
	return ok
}

var _ sharedcaching.ICacheService = (*fakeCache)(nil)
