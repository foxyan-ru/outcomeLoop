package providers

import (
	"context"
	"errors"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

var ErrTimeout = errors.New("provider timeout")
var ErrRateLimited = errors.New("rate limited")

type Response struct {
	Text      string
	Intent    string
	CostUSD   float64
	LatencyMs int
}

// Provider is the interface every model adapter implements.
// Applications never see it: they only call /v1/workflows/execute.
type Provider interface {
	Name() string
	Complete(ctx context.Context, prompt string, input string) (Response, error)
}

// Mock simulates a model with a quality, cost and latency profile.
type Mock struct {
	ID        string
	Accuracy  float64 // probability the intent is classified correctly
	CostUSD   float64
	LatencyMs int
}

func envFloat(k string) float64 { f, _ := strconv.ParseFloat(os.Getenv(k), 64); return f }

func (m *Mock) Name() string { return m.ID }

func (m *Mock) Complete(ctx context.Context, prompt, input string) (Response, error) {
	if rand.Float64() < envFloat("MOCK_TIMEOUT_RATE") {
		return Response{}, ErrTimeout
	}
	if rand.Float64() < envFloat("MOCK_FAIL_RATE") {
		return Response{}, ErrRateLimited
	}
	lat := m.LatencyMs + rand.Intn(m.LatencyMs/2+1)
	select {
	case <-time.After(time.Duration(lat/50) * time.Millisecond): // compressed time for demos
	case <-ctx.Done():
		return Response{}, ErrTimeout
	}
	intent := Classify(input)
	if rand.Float64() > m.Accuracy {
		intent = "unknown"
	}
	return Response{Text: "[" + m.ID + "] handled: " + intent, Intent: intent, CostUSD: m.CostUSD, LatencyMs: lat}, nil
}

// Classify is a deterministic keyword classifier standing in for the "true" intent.
func Classify(input string) string {
	s := strings.ToLower(input)
	has := func(k string) bool { return strings.Contains(s, k) }
	switch {
	case has("charged twice"), has("duplicate"):
		return "duplicate_payment"
	case has("deducted"), has("payment failed"):
		return "failed_payment"
	case has("refund"):
		return "refund_request"
	case has("laptop"), has("recommend"):
		return "product_recommendation"
	}
	return "general"
}

// Default registry of available providers.
func Default() map[string]Provider {
	return map[string]Provider{
		"frontier-model-v2": &Mock{ID: "frontier-model-v2", Accuracy: 0.95, CostUSD: 0.018, LatencyMs: 3000},
		"task-model-v1":     &Mock{ID: "task-model-v1", Accuracy: 0.88, CostUSD: 0.003, LatencyMs: 1100},
	}
}
