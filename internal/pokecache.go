package internal

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

type Cache struct {
	entries map[string]cacheEntry
	mu sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		mu: sync.Mutex{},
		entries: make(map[string]cacheEntry),
	}

	cache.reapLoop(interval)

	return cache
}

func (c *Cache) Add(key string, val []byte) {
	newEntry := cacheEntry{
		createdAt: time.Now(),
		val: val,
	}

	c.mu.Lock()
	c.entries[key] = newEntry
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	entry, ok := c.entries[key]
	c.mu.Unlock()

	if !ok {
		return nil, false
	}
	return entry.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		for range ticker.C{
			for key, entry := range c.entries {
				if time.Since(entry.createdAt) > interval {
					c.mu.Lock()
					delete(c.entries, key)
					c.mu.Unlock()
				}
			}
		}
	}()
}