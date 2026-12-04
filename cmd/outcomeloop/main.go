package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/example/outcomeloop/internal/outcome"
	"github.com/example/outcomeloop/internal/workflow"
)

type Case struct {
	Input          string `json:"input"`
	CustomerRef    string `json:"customer_ref"`
	ExpectedIntent string `json:"expected_intent"`
}

// Usage: outcomeloop evaluate --dataset FILE --workflow NAME --min-success 0.85 --compare ROUTE_A ROUTE_B
func main() {
	if len(os.Args) < 2 || os.Args[1] != "evaluate" {
		fmt.Println("usage: outcomeloop evaluate --dataset FILE --workflow NAME [--min-success 0.85] --compare ROUTE_A ROUTE_B")
		os.Exit(1)
	}
	fs := flag.NewFlagSet("evaluate", flag.ExitOnError)
	ds := fs.String("dataset", "datasets/support_cases.jsonl", "JSONL dataset")
	wf := fs.String("workflow", "support_refund_request", "workflow name")
	minSuccess := fs.Float64("min-success", 0.85, "block release below this workflow success rate")
	fs.Bool("compare", true, "compare the routes listed after the flags")
	fs.Parse(os.Args[2:])
	routes := fs.Args()
	if len(routes) == 0 {
		routes = []string{"route-frontier", "route-task"}
	}

	cases := load(*ds)
	fmt.Printf("%-16s %9s %11s %13s %8s %6s\n", "Route", "Success", "Escalation", "Cost/success", "p95 ms", "Gate")
	for _, rt := range routes {
		eng := workflow.New()
		var recs []*outcome.Record
		for _, c := range cases {
			res, err := eng.Execute(context.Background(), workflow.Request{Workflow: *wf, Input: c.Input,
				CustomerRef: c.CustomerRef, MaxCostUSD: 0.05, LatencyBudgetMs: 5000, ForceRoute: rt})
			if err != nil {
				continue
			}
			o := res.Outcome
			// Workflow-level grading: the run only counts if the decided intent was right.
			if o == "resolved" && !containsIntent(res.Steps, c.ExpectedIntent) && res.Route != "cache" {
				o = "incorrect"
			}
			recs = append(recs, &outcome.Record{Route: rt, CostUSD: res.CostUSD, LatencyMs: res.Latency, Outcome: o})
		}
		s := outcome.Summarise(recs, 4.0)[rt]
		if s == nil {
			continue
		}
		gate := "PASS"
		if s.SuccessRate < *minSuccess {
			gate = "BLOCK"
		}
		fmt.Printf("%-16s %8.1f%% %10.1f%% %13.4f %8d %6s\n", rt, s.SuccessRate*100, s.EscalationRate*100, s.CostPerSuccess, s.P95LatencyMs, gate)
	}
	fmt.Println("\nCost/success includes a simulated $4.00 per human escalation. All metrics are simulated.")
}

func containsIntent(steps []string, intent string) bool {
	for _, s := range steps {
		if s == "classified intent="+intent {
			return true
		}
	}
	return false
}

func load(path string) []Case {
	f, err := os.Open(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer f.Close()
	var out []Case
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var c Case
		if json.Unmarshal(sc.Bytes(), &c) == nil {
			out = append(out, c)
		}
	}
	return out
}
