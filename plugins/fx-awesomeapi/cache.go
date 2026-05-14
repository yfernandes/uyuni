package main

import (
	"sync"
)

// RateCache provides thread-safe in-memory caching of FX rates
type RateCache struct {
	mu    sync.RWMutex
	cache map[string]float64 // key: "base/symbol/month" -> rate
}

// NewRateCache creates a new rate cache
func NewRateCache() *RateCache {
	return &RateCache{
		cache: make(map[string]float64),
	}
}

// Get retrieves a rate from the cache, returns ok=false if not found
func (c *RateCache) Get(base, symbol, month string) (float64, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	key := base + "/" + symbol + "/" + month
	rate, ok := c.cache[key]
	return rate, ok
}

// Set stores a rate in the cache
func (c *RateCache) Set(base, symbol, month string, rate float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	key := base + "/" + symbol + "/" + month
	c.cache[key] = rate
}
