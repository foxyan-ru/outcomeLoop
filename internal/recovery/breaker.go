package recovery

import (
	"sync"
	"time"
)

// Breaker is a simple per-provider circuit breaker.
type Breaker struct {
	mu        sync.Mutex
	failures  map[string]int
	openUntil map[string]time.Time
	Threshold int
	Cooldown  time.Duration
}

func NewBreaker() *Breaker {
	return &Breaker{failures: map[string]int{}, openUntil: map[string]time.Time{}, Threshold: 3, Cooldown: 10 * time.Second}
}

func (b *Breaker) Allow(p string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return time.Now().After(b.openUntil[p])
}

// Record returns true when this failure opened the circuit.
func (b *Breaker) Record(p string, ok bool) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ok {
		b.failures[p] = 0
		return false
	}
	b.failures[p]++
	if b.failures[p] >= b.Threshold {
		b.openUntil[p] = time.Now().Add(b.Cooldown)
		b.failures[p] = 0
		return true
	}
	return false
}

// ShouldRetry is the Stripe-style rule: only recover when the expected value is positive.
// pSuccess = estimated success probability of the recovery action,
// valueUSD = business value of a successful outcome, costUSD = cost of the attempt.
func ShouldRetry(pSuccess, valueUSD, costUSD, remainingBudgetUSD float64) bool {
	if costUSD > remainingBudgetUSD {
		return false
	}
	return pSuccess*valueUSD > costUSD
}
