package outcome

import (
	"sort"
	"sync"
	"time"
)

type Record struct {
	TraceID   string    `json:"trace_id"`
	Workflow  string    `json:"workflow"`
	Route     string    `json:"route"`
	Intent    string    `json:"intent"`
	CostUSD   float64   `json:"cost_usd"`
	LatencyMs int       `json:"latency_ms"`
	Outcome   string    `json:"outcome"` // resolved | correct | escalated | incorrect | user_corrected
	Steps     []string  `json:"steps"`
	At        time.Time `json:"at"`
}

func (r Record) Success() bool { return r.Outcome == "resolved" || r.Outcome == "correct" }

type Store struct {
	mu   sync.RWMutex
	recs map[string]*Record
	list []*Record
}

func NewStore() *Store { return &Store{recs: map[string]*Record{}} }

func (s *Store) Add(r *Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.recs[r.TraceID] = r
	s.list = append(s.list, r)
}

// SetOutcome applies human/user feedback to a past trace.
func (s *Store) SetOutcome(id, o string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.recs[id]
	if ok {
		r.Outcome = o
	}
	return ok
}

func (s *Store) All() []*Record {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]*Record(nil), s.list...)
}

type RouteStats struct {
	Route          string  `json:"route"`
	N              int     `json:"n"`
	SuccessRate    float64 `json:"success_rate"`
	EscalationRate float64 `json:"escalation_rate"`
	TotalCost      float64 `json:"total_cost_usd"`
	CostPerSuccess float64 `json:"cost_per_successful_workflow_usd"`
	P95LatencyMs   int     `json:"p95_latency_ms"`
}

// Summarise computes the core metric: cost per SUCCESSFUL workflow, per route.
// escalationCostUSD prices a human hand-off so expensive outcomes count.
func Summarise(recs []*Record, escalationCostUSD float64) map[string]*RouteStats {
	out := map[string]*RouteStats{}
	lat := map[string][]int{}
	succ := map[string]int{}
	esc := map[string]int{}
	for _, r := range recs {
		st, ok := out[r.Route]
		if !ok {
			st = &RouteStats{Route: r.Route}
			out[r.Route] = st
		}
		st.N++
		st.TotalCost += r.CostUSD
		if r.Outcome == "escalated" {
			esc[r.Route]++
			st.TotalCost += escalationCostUSD
		}
		if r.Success() {
			succ[r.Route]++
		}
		lat[r.Route] = append(lat[r.Route], r.LatencyMs)
	}
	for k, st := range out {
		st.SuccessRate = float64(succ[k]) / float64(st.N)
		st.EscalationRate = float64(esc[k]) / float64(st.N)
		if succ[k] > 0 {
			st.CostPerSuccess = st.TotalCost / float64(succ[k])
		}
		st.P95LatencyMs = p95(lat[k])
	}
	return out
}

func p95(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	c := append([]int(nil), xs...)
	sort.Ints(c)
	return c[int(float64(len(c)-1)*0.95)]
}
