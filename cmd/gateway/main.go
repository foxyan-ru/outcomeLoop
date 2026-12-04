package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/example/outcomeloop/internal/outcome"
	"github.com/example/outcomeloop/internal/workflow"
)

const escalationCostUSD = 4.0 // simulated cost of a human hand-off

func main() {
	eng := workflow.New()
	mux := http.NewServeMux()

	mux.HandleFunc("POST /v1/workflows/execute", func(w http.ResponseWriter, r *http.Request) {
		var req workflow.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		res, err := eng.Execute(r.Context(), req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, res)
	})

	mux.HandleFunc("POST /v1/outcomes", func(w http.ResponseWriter, r *http.Request) {
		var fb struct {
			TraceID string `json:"trace_id"`
			Outcome string `json:"outcome"`
		}
		if err := json.NewDecoder(r.Body).Decode(&fb); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !eng.Store.SetOutcome(fb.TraceID, fb.Outcome) {
			http.Error(w, "trace not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]string{"status": "recorded"})
	})

	mux.HandleFunc("GET /v1/report", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, outcome.Summarise(eng.Store.All(), escalationCostUSD))
	})

	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		for _, s := range outcome.Summarise(eng.Store.All(), escalationCostUSD) {
			fmt.Fprintf(w, "outcomeloop_requests_total{route=%q} %d\n", s.Route, s.N)
			fmt.Fprintf(w, "outcomeloop_success_rate{route=%q} %f\n", s.Route, s.SuccessRate)
			fmt.Fprintf(w, "outcomeloop_cost_per_success_usd{route=%q} %f\n", s.Route, s.CostPerSuccess)
		}
	})

	addr := ":" + getenv("PORT", "8080")
	log.Printf("OutcomeLoop gateway listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
