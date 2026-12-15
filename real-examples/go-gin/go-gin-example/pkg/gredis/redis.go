package gredis

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"
)

// ErrNotFound is returned when a key does not exist or has expired.
var ErrNotFound = errors.New("gredis: key not found")

type cacheEntry struct {
	value     []byte
	expiresAt time.Time
}

var (
	mu    sync.RWMutex
	store = make(map[string]cacheEntry)
)

// Setup initializes the in-memory cache. No Redis connection is used.
func Setup() error {
	mu.Lock()
	if store == nil {
		store = make(map[string]cacheEntry)
	}
	mu.Unlock()
	return nil
}

// Set a key/value with a TTL in seconds (ttl <= 0 means no expiration).
func Set(key string, data interface{}, ttl int) error {
	value, err := json.Marshal(data)
	if err != nil {
		return err
	}

	entry := cacheEntry{value: value}
	if ttl > 0 {
		entry.expiresAt = time.Now().Add(time.Duration(ttl) * time.Second)
	}

	mu.Lock()
	store[key] = entry
	mu.Unlock()
	return nil
}

// Exists check a key
func Exists(key string) bool {
	mu.RLock()
	entry, ok := store[key]
	mu.RUnlock()
	if !ok {
		return false
	}
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		mu.Lock()
		delete(store, key)
		mu.Unlock()
		return false
	}
	return true
}

// Get get a key
func Get(key string) ([]byte, error) {
	if !Exists(key) {
		return nil, ErrNotFound
	}

	mu.RLock()
	entry, ok := store[key]
	mu.RUnlock()
	if !ok {
		return nil, ErrNotFound
	}

	copied := make([]byte, len(entry.value))
	copy(copied, entry.value)
	return copied, nil
}

// Delete delete a key
func Delete(key string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()

	if _, ok := store[key]; !ok {
		return false, nil
	}
	delete(store, key)
	return true, nil
}

// LikeDeletes batch delete keys containing the given substring.
func LikeDeletes(key string) error {
	mu.Lock()
	defer mu.Unlock()

	for k := range store {
		if strings.Contains(k, key) {
			delete(store, k)
		}
	}
	return nil
}
