package tools

import (
	"hash/fnv"
	"sync"
)

// PaymentStatus is a mock business tool. Status is deterministic per customer.
func PaymentStatus(customerRef string) string {
	h := fnv.New32a()
	h.Write([]byte(customerRef))
	switch h.Sum32() % 3 {
	case 0:
		return "pending"
	case 1:
		return "failed"
	}
	return "succeeded"
}

var (
	mu   sync.Mutex
	done = map[string]bool{}
)

// ExecuteOnce guarantees a retried workflow never performs the same side effect twice.
func ExecuteOnce(idempotencyKey string, action func()) bool {
	mu.Lock()
	defer mu.Unlock()
	if done[idempotencyKey] {
		return false
	}
	done[idempotencyKey] = true
	action()
	return true
}
