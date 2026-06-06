# Strike

**Strike is a lightweight Go sidecar agent that gives teams running self-hosted
LLM inference real-time visibility into what each request costs and how their
GPUs are being used.**

Teams serving models on their own hardware (vLLM, TGI, a FastAPI wrapper, …)
can see GPU dashboards and request logs, but usually can't answer the questions
that matter to the business:

- How much did that request / customer / model cost us to serve?
- Which tenant is driving our GPU spend?
- Are our GPUs saturated, or are we paying for idle silicon?
- What is our cost-per-1K-tokens in practice, not in theory?

Strike sits next to the inference server, observes every request, continuously
samples the GPU, attributes a dollar cost to each unit of work, and exports it
as metrics.

> Full design rationale lives in [DESIGN.md](DESIGN.md).

## How it works

```
Client request → Inference server (vLLM / TGI / FastAPI)
                       │  hooks / middleware report each request
                       ▼
                 POST /v1/events
                       │
                 Strike agent
                   ├─ events.Processor  → fans each event out to consumers
                   │     ├─ cost engine     (prices tokens, aggregates by model/tenant)
                   │     └─ inference tracker (logging / forwarding)
                   └─ GPU collector     → samples nvidia-smi / NVML on a timer
                       │
                       ▼
                 Prometheus /metrics, logs
```

1. **Tracks inference requests** — each request is reported as an
   `InferenceEvent` (request ID, model, input/output token counts, latency,
   timestamp, optional tenant ID).
2. **Samples GPU utilization** — a background collector periodically reads GPU
   state (utilization, memory, temperature, power) via `nvidia-smi` (NVML
   backend planned).
3. **Prices each request** — the cost engine applies a per-model pricing table
   (USD per 1K input/output tokens) and keeps running totals by model and tenant.
4. **Exposes metrics** — costs and GPU stats are published for Prometheus and
   the bundled Grafana dashboard.

## Requirements

- **Go 1.22+** (the agent uses `log/slog`, which needs Go 1.21+).
- `curl` (for the load-test script).
- An NVIDIA GPU with `nvidia-smi` on `PATH` for real GPU samples. On a Mac or
  CPU-only host the GPU sampler simply reports that no backend is available;
  the rest of the agent runs fine.

## Quick start

Run the agent and drive synthetic traffic at it:

```bash
# Terminal 1 — build and run the agent (serves on :5231)
./scripts/run-local.sh

# Terminal 2 — fire randomized inference events at it
./scripts/simulate-load.sh
```

You should see the agent log each event being received, tracked, and priced,
e.g.:

```
level=INFO msg="priced inference event" request_id=req-1 model=gpt-4o tokens_in=1000 tokens_out=500 cost_usd=0.0125
```

### Send a single event by hand

```bash
curl -s -X POST http://localhost:5231/v1/events \
  -H 'Content-Type: application/json' \
  -d '{"id":"req-1","model":"gpt-4o","tokens_in":1000,"tokens_out":500,"latency_ms":850,"tenant_id":"acme"}'
```

## HTTP API

The agent serves on `:5231` by default (see `api.DefaultConfig`).

| Method | Path          | Description                              |
| ------ | ------------- | ---------------------------------------- |
| GET    | `/healthz`    | Liveness check                           |
| GET    | `/readyz`     | Readiness check                          |
| GET    | `/version`    | Agent name, version, uptime              |
| POST   | `/v1/events`  | Ingest an inference event (see below)    |
| GET    | `/v1/stats`   | Agent stats (uptime)                     |

### `POST /v1/events` payload

```json
{
  "id": "req-1",
  "model": "gpt-4o",
  "tokens_in": 1000,
  "tokens_out": 500,
  "latency_ms": 850,
  "tenant_id": "acme"
}
```

`id`, `model`, `tokens_in`, `tokens_out`, and `latency_ms` are required.

## Pricing

Per-model rates (USD per 1K input/output tokens) live in
[`internal/cost/pricing.go`](internal/cost/pricing.go). Unknown models fall back
to a non-zero default so they are still attributed some cost rather than
reporting `$0`. Cost for an event is:

```
(tokens_in / 1000) * input_rate + (tokens_out / 1000) * output_rate
```

## Scripts

- [`scripts/run-local.sh`](scripts/run-local.sh) — build/run the agent
  (`--build` compiles to `./bin/strike-agent` first).
- [`scripts/simulate-load.sh`](scripts/simulate-load.sh) — POST randomized
  events. Configurable via env: `STRIKE_URL`, `REQUESTS` (0 = infinite),
  `CONCURRENCY`, `DELAY`.

## Project layout

```
cmd/agent/          main — wires the agent together
internal/
  api/              HTTP server, routes, handlers
  collector/        inference + GPU collectors, sampler
  cost/             cost engine + per-model pricing table
  events/           event processor (fan-out to consumers)
  gpu/              GPU sampler backends (nvidia-smi, NVML)
  logger/           shared slog logger
  config/           configuration
  metrics/          Prometheus registry/definitions
pkg/types/          shared InferenceEvent type (API wire contract)
deployments/        Docker + k8s (sidecar / daemonset) manifests
dashboards/grafana/ Grafana dashboard
scripts/            run-local.sh, simulate-load.sh
```

See [DESIGN.md](DESIGN.md) for the architecture, the GPU-visibility model
(how the sidecar actually sees the GPU), and the event-processing layer.

## Status

Early stage. The end-to-end request → price → log path works. GPU sampling
backends and the Prometheus metrics export are still being built out.
