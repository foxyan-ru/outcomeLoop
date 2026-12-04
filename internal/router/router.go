package router

import (
	"math/rand"
	"sync"
)

// Route is a complete decision: prompt version + model + fallback + escalation threshold.
type Route struct {
	ID                  string  `json:"id"`
	PromptVersion       string  `json:"prompt_version"`
	Provider            string  `json:"provider"`
	Fallback            string  `json:"fallback"`
	EscalationThreshold float64 `json:"escalation_threshold"`
}

type arm struct {
	n, success int
	cost       float64
}

// Bandit is an epsilon-greedy bandit keyed by workflow (the "context").
// It picks the route with the lowest estimated cost per successful workflow
// among routes that fit the request budget, and explores Epsilon of the time.
type Bandit struct {
	mu      sync.Mutex
	Epsilon float64
	stats   map[string]map[string]*arm
}

func NewBandit() *Bandit { return &Bandit{Epsilon: 0.1, stats: map[string]map[string]*arm{}} }

func (b *Bandit) Choose(workflow string, routes []Route, budget float64, costOf func(Route) float64) Route {
	b.mu.Lock()
	defer b.mu.Unlock()
	var eligible []Route
	for _, r := range routes {
		if budget <= 0 || costOf(r) <= budget {
			eligible = append(eligible, r)
		}
	}
	if len(eligible) == 0 {
		eligible = routes
	}
	if rand.Float64() < b.Epsilon {
		return eligible[rand.Intn(len(eligible))] // explore
	}
	best, bestScore := eligible[0], 1e18
	for _, r := range eligible {
		a := b.arm(workflow, r.ID)
		score := 0.0 // untried routes are tried first
		if a.n > 0 {
			sr := (float64(a.success) + 1) / (float64(a.n) + 2) // Laplace smoothing
			score = (a.cost / float64(a.n)) / sr                 // est. cost per success
		}
		if score < bestScore {
			best, bestScore = r, score
		}
	}
	return best
}

func (b *Bandit) Update(workflow, routeID string, success bool, cost float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	a := b.arm(workflow, routeID)
	a.n++
	a.cost += cost
	if success {
		a.success++
	}
}

func (b *Bandit) arm(w, r string) *arm {
	if b.stats[w] == nil {
		b.stats[w] = map[string]*arm{}
	}
	if b.stats[w][r] == nil {
		b.stats[w][r] = &arm{}
	}
	return b.stats[w][r]
}
