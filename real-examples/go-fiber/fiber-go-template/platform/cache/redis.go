package cache

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MemoryResult mimics a minimal Redis command result.
type MemoryResult struct {
	err error
}

// Err returns the command error (always nil for the in-memory store).
func (r *MemoryResult) Err() error { return r.err }

// MemoryClient is an in-memory replacement for the Redis client.
type MemoryClient struct {
	mu   sync.RWMutex
	data map[string]string
}

var defaultClient = &MemoryClient{data: make(map[string]string)}

// RedisConnection returns the process-local in-memory token store.
// No external Redis connection is established.
func RedisConnection() (*MemoryClient, error) {
	return defaultClient, nil
}

// Set stores a value in memory.
func (c *MemoryClient) Set(_ context.Context, key string, value interface{}, _ time.Duration) *MemoryResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = fmt.Sprint(value)
	return &MemoryResult{}
}

// Del removes keys from memory.
func (c *MemoryClient) Del(_ context.Context, keys ...string) *MemoryResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, key := range keys {
		delete(c.data, key)
	}
	return &MemoryResult{}
}

// Get returns the stored value for a key.
func (c *MemoryClient) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.data[key]
	return value, ok
}
