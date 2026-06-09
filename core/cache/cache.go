package cache

import (
	"sync"
	"time"
)

type entry struct {
	value     interface{}
	expiredAt time.Time
}

type MemoryCache struct {
	mu       sync.RWMutex
	data     map[string]*entry
	capacity int
	ttl      time.Duration
}

func NewMemoryCache(capacity int, ttlSeconds int) *MemoryCache {
	c := &MemoryCache{
		data:     make(map[string]*entry),
		capacity: capacity,
		ttl:      time.Duration(ttlSeconds) * time.Second,
	}
	go c.cleanup()
	return c
}

func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.data[key]
	if !ok || time.Now().After(e.expiredAt) {
		return nil, false
	}
	return e.value, true
}

func (c *MemoryCache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.data) >= c.capacity {
		for k := range c.data {
			delete(c.data, k)
			break
		}
	}
	c.data[key] = &entry{value: value, expiredAt: time.Now().Add(c.ttl)}
}

func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

func (c *MemoryCache) cleanup() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for k, e := range c.data {
			if now.After(e.expiredAt) {
				delete(c.data, k)
			}
		}
		c.mu.Unlock()
	}
}
