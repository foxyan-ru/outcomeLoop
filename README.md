# OutcomeLoop

Feedback-driven routing and evaluation layer for AI workflows.
Optimises **cost per successful workflow**, not cost per request.

> All providers, tools and revenue numbers are mocked/simulated. No API keys needed.

## Quick start
```bash
make run            # start gateway on :8080 (stdlib Go only, no deps)
make demo           # send a sample request
make eval           # replay dataset through two routes and compare
make test           # unit tests
docker compose up   # gateway + Postgres + Redis + Prometheus + Grafana
```

## API
`POST /v1/workflows/execute`
```json
{"workflow":"support_refund_request","customer_tier":"pro",
 "input":"I was charged twice for my subscription",
 "business_goal":"resolve_without_human_escalation",
 "max_cost_usd":0.02,"latency_budget_ms":2500}
```
`POST /v1/outcomes` – record feedback (`correct|incorrect|escalated|user_corrected`)
`GET  /v1/report`    – cost per successful workflow by route
`GET  /metrics`      – Prometheus text metrics

## Layout
```
cmd/gateway        HTTP gateway (Layer 1)
cmd/outcomeloop    CLI: evaluate / compare routes, release gate (Layer 2)
internal/router    route scoring + epsilon-greedy bandit (Layer 3)
internal/workflow  workflow registry + execution engine + traces
internal/providers mock LLMs + OpenAI-compatible adapter stub
internal/recovery  circuit breaker, retry-only-if-worth-it policy
internal/cache     cacheability-aware response cache
internal/tools     mock payment-status tool + idempotency guard
internal/outcome   outcome store + cost-per-success summariser
datasets           100 synthetic support cases
deploy             Postgres schema, Prometheus config
```

## Failure injection (Demo 2)
`MOCK_FAIL_RATE=0.3 MOCK_TIMEOUT_RATE=0.2 make run` – watch circuit breakers open and fallbacks fire in the `trace`.

## Next steps
- Persist to Postgres (schema in `deploy/schema.sql`), move cache/rate limits to Redis
- Implement the OpenAI-compatible adapter
- Replace keyword cache key with embeddings for a semantic cache
- Add failure clustering for Demo 4
