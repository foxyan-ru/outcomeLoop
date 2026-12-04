CREATE TABLE workflow_runs (
  trace_id TEXT PRIMARY KEY, workflow TEXT, route TEXT, prompt_version TEXT,
  intent TEXT, cost_usd NUMERIC, latency_ms INT, outcome TEXT,
  steps JSONB, created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE feedback (trace_id TEXT REFERENCES workflow_runs, label TEXT, note TEXT, created_at TIMESTAMPTZ DEFAULT now());
CREATE TABLE evaluations (id SERIAL PRIMARY KEY, workflow TEXT, version TEXT, success_rate NUMERIC,
  escalation_rate NUMERIC, cost_per_success NUMERIC, p95_ms INT, gate TEXT, created_at TIMESTAMPTZ DEFAULT now());
