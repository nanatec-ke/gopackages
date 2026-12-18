package peleza

import (
	"sync"
	"time"
)

// Package peleza provides a generic cache implementation with support for
// time-to-live (TTL) expiration, used to cache the OAuth access token.

// item represents a cache item with a value and an expiration time.
type item[V any] struct {
	value  V         // The cached value
	expiry time.Time // Expiration timestamp for this item
}

// isExpired reports whether the cache item has expired.
func (i item[V]) isExpired() bool {
	return time.Now().After(i.expiry)
}

// TokenStorage defines the interface for token storage operations.
type TokenStorage interface {
	Set(key string, value string, ttl time.Duration)
	Get(key string) (string, bool)
	Remove(key string)
	Pop(key string) (string, bool)
}

// TTLCache is a generic, thread-safe cache with TTL expiration and background
// cleanup of expired entries.
type TTLCache[K comparable, V any] struct {
	items map[K]item[V]
	mu    sync.Mutex
}

// NewTTL creates a new TTLCache and starts a goroutine to periodically remove
// expired items. The cleanup interval is the provided TTL duration.
func NewTTL[K comparable, V any](ttl time.Duration) *TTLCache[K, V] {
	c := &TTLCache[K, V]{
		items: make(map[K]item[V]),
	}

	go func() {
		for range time.Tick(ttl) {
			c.mu.Lock()
			for key, it := range c.items {
				if it.isExpired() {
					delete(c.items, key)
				}
			}
			c.mu.Unlock()
		}
	}()

	return c
}

// Set adds or overwrites an item with the given key, value and TTL.
func (c *TTLCache[K, V]) Set(key K, value V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = item[V]{
		value:  value,
		expiry: time.Now().Add(ttl),
	}
}

// Get returns the value for key and true if present and not expired. Expired
// items are removed on access.
func (c *TTLCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	it, found := c.items[key]
	if !found {
		return it.value, false
	}
	if it.isExpired() {
		delete(c.items, key)
		return it.value, false
	}
	return it.value, true
}

// Remove deletes the item with the given key.
func (c *TTLCache[K, V]) Remove(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

// Pop removes and returns the item with the given key.
func (c *TTLCache[K, V]) Pop(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	it, found := c.items[key]
	if !found {
		return it.value, false
	}
	delete(c.items, key)
	if it.isExpired() {
		return it.value, false
	}
	return it.value, true
}
