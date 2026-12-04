package recovery

import "testing"

func TestBreakerOpensAfterThreshold(t *testing.T) {
	b := NewBreaker()
	for i := 0; i < 3; i++ {
		b.Record("p", false)
	}
	if b.Allow("p") {
		t.Fatal("breaker should be open")
	}
}

func TestShouldRetry(t *testing.T) {
	if ShouldRetry(0.01, 1, 0.02, 1) {
		t.Fatal("low-value retry should be skipped")
	}
	if !ShouldRetry(0.8, 5, 0.02, 1) {
		t.Fatal("high-value retry should run")
	}
}
