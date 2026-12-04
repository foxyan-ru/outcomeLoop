package workflow

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/example/outcomeloop/internal/cache"
	"github.com/example/outcomeloop/internal/outcome"
	"github.com/example/outcomeloop/internal/providers"
	"github.com/example/outcomeloop/internal/recovery"
	"github.com/example/outcomeloop/internal/router"
	"github.com/example/outcomeloop/internal/tools"
)

type Request struct {
	Workflow        string  `json:"workflow"`
	CustomerTier    string  `json:"customer_tier"`
	CustomerRef     string  `json:"customer_ref"`
	Input           string  `json:"input"`
	BusinessGoal    string  `json:"business_goal"`
	MaxCostUSD      float64 `json:"max_cost_usd"`
	LatencyBudgetMs int     `json:"latency_budget_ms"`
	ForceRoute      string  `json:"force_route,omitempty"` // used by the evaluator
}

type Result struct {
	TraceID string   `json:"trace_id"`
	Route   string   `json:"route"`
	Answer  string   `json:"answer"`
	Action  string   `json:"action"`
	Outcome string   `json:"outcome"`
	CostUSD float64  `json:"cost_usd"`
	Latency int      `json:"latency_ms"`
	Steps   []string `json:"trace"`
}

// Registry maps each workflow to its candidate routes.
var Registry = map[string][]router.Route{
	"support_refund_request": {
		{ID: "route-frontier", PromptVersion: "prompt-v3", Provider: "frontier-model-v2", Fallback: "task-model-v1", EscalationThreshold: 0.5},
		{ID: "route-task", PromptVersion: "prompt-v4", Provider: "task-model-v1", Fallback: "frontier-model-v2", EscalationThreshold: 0.5},
	},
}

type Engine struct {
	Providers map[string]providers.Provider
	Bandit    *router.Bandit
	Breaker   *recovery.Breaker
	Cache     *cache.Cache
	Store     *outcome.Store
}

func New() *Engine {
	return &Engine{providers.Default(), router.NewBandit(), recovery.NewBreaker(), cache.New(), outcome.NewStore()}
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (e *Engine) providerCost(r router.Route) float64 {
	if m, ok := e.Providers[r.Provider].(*providers.Mock); ok {
		return m.CostUSD
	}
	return 0
}

// Execute runs one workflow end to end: cache -> route -> model -> recovery -> tool -> decision -> outcome.
func (e *Engine) Execute(ctx context.Context, req Request) (Result, error) {
	routes, ok := Registry[req.Workflow]
	if !ok {
		return Result{}, fmt.Errorf("unknown workflow %q", req.Workflow)
	}
	res := Result{TraceID: newID()}
	step := func(s string, a ...any) { res.Steps = append(res.Steps, fmt.Sprintf(s, a...)) }

	if v, hit := e.Cache.Get(req.Workflow, req.Input); hit {
		step("cache hit")
		res.Answer, res.Outcome, res.Route, res.Action = v, "resolved", "cache", "answer"
		return res, nil
	}

	route := routes[0]
	if req.ForceRoute != "" {
		for _, r := range routes {
			if r.ID == req.ForceRoute {
				route = r
			}
		}
	} else {
		route = e.Bandit.Choose(req.Workflow, routes, req.MaxCostUSD, e.providerCost)
	}
	res.Route = route.ID
	step("route=%s prompt=%s provider=%s", route.ID, route.PromptVersion, route.Provider)

	budget := time.Duration(req.LatencyBudgetMs) * time.Millisecond
	if budget == 0 {
		budget = 2500 * time.Millisecond
	}
	cctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()

	resp, err := e.call(cctx, route.Provider, req, step)
	if err != nil {
		// Recover only when it is worth it (simulated $5 value of a resolved case).
		if recovery.ShouldRetry(0.8, 5.0, 0.02, 1.0) && e.Breaker.Allow(route.Fallback) {
			step("recovery: fallback to %s", route.Fallback)
			resp, err = e.call(cctx, route.Fallback, req, step)
		}
	}
	if err != nil {
		step("unrecoverable: %v -> escalate", err)
		res.Outcome, res.Action = "escalated", "escalate_to_human"
		e.record(req, &res, "")
		return res, nil
	}
	res.CostUSD += resp.CostUSD
	res.Latency += resp.LatencyMs
	step("classified intent=%s", resp.Intent)

	switch resp.Intent {
	case "duplicate_payment", "failed_payment", "refund_request":
		status := tools.PaymentStatus(req.CustomerRef)
		step("tool payment_status=%s", status)
		switch status {
		case "pending":
			res.Action = "wait_and_notify"
		case "failed":
			res.Action = "initiate_reconciliation"
			if !tools.ExecuteOnce(req.CustomerRef+":reconcile:"+req.Input, func() {}) {
				step("duplicate reconciliation suppressed (idempotency)")
			}
		default:
			res.Action = "explain_successful_charge"
		}
		res.Outcome = "resolved"
	case "unknown":
		res.Action, res.Outcome = "escalate_to_human", "escalated"
	default:
		res.Action, res.Outcome = "answer", "resolved"
	}
	res.Answer = resp.Text + " -> " + res.Action
	e.Cache.Put(req.Workflow, req.Input, resp.Intent, res.Answer)
	e.record(req, &res, resp.Intent)
	return res, nil
}

func (e *Engine) call(ctx context.Context, p string, req Request, step func(string, ...any)) (providers.Response, error) {
	if !e.Breaker.Allow(p) {
		step("circuit open for %s", p)
		return providers.Response{}, fmt.Errorf("circuit open: %s", p)
	}
	r, err := e.Providers[p].Complete(ctx, "", req.Input)
	if e.Breaker.Record(p, err == nil) {
		step("circuit OPENED for %s", p)
	}
	if err != nil {
		step("provider %s error: %v", p, err)
	}
	return r, err
}

func (e *Engine) record(req Request, res *Result, intent string) {
	e.Store.Add(&outcome.Record{TraceID: res.TraceID, Workflow: req.Workflow, Route: res.Route, Intent: intent,
		CostUSD: res.CostUSD, LatencyMs: res.Latency, Outcome: res.Outcome, Steps: res.Steps, At: time.Now()})
	e.Bandit.Update(req.Workflow, res.Route, res.Outcome == "resolved", res.CostUSD)
}
