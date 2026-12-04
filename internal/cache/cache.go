package cache

import (
	"strings"
	"sync"
	"time"
)

type entry struct {
	val     string
	expires time.Time
}

// Cache is a cacheability-aware response cache.
// Account-specific intents (balances, payment status) are NEVER cached.
type Cache struct {
	mu   sync.RWMutex
	data map[string]entry
	TTL  time.Duration
}

func New() *Cache { return &Cache{data: map[string]entry{}, TTL: 10 * time.Minute} }

var neverCache = map[string]bool{"duplicate_payment": true, "failed_payment": true, "refund_request": true, "unknown": true}

func Cacheable(intent string) bool { return !neverCache[intent] }

// key normalises input. A real semantic cache would compare embeddings.
func key(workflow, input string) string {
	return workflow + "|" + strings.Join(strings.Fields(strings.ToLower(input)), " ")
}

func (c *Cache) Get(workflow, input string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.data[key(workflow, input)]
	if !ok || time.Now().After(e.expires) {
		return "", false
	}
	return e.val, true
}

func (c *Cache) Put(workflow, input, intent, val string) {
	if !Cacheable(intent) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key(workflow, input)] = entry{val, time.Now().Add(c.TTL)}
}
