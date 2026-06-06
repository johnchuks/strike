# Strike

## What Strike is

**Strike is a lightweight Go sidecar agent that gives teams running self-hosted
LLM inference real-time visibility into what each request costs and how their
GPUs are being used.**

Teams serving models on their own hardware (vLLM, TGI, a FastAPI wrapper, etc.)
can see GPU dashboards and request logs, but they usually *can't* answer the
questions that actually matter to the business:

- How much did that request / customer / model cost us to serve?
- Which tenant is driving our GPU spend?
- Are our GPUs saturated, or are we paying for idle silicon?
- What is our cost-per-1K-tokens in practice, not in theory?

Strike answers these by sitting next to the inference server, observing every
request and continuously sampling the GPU, then attributing a dollar cost to
each unit of work and exporting it as metrics.

## What it does

1. **Tracks inference requests.** Each request the inference server handles is
   reported to Strike as an `InferenceEvent` (request ID, model, input/output
   token counts, latency, timestamp, and an optional tenant ID) via hooks or
   middleware in the serving layer.
2. **Samples GPU utilization.** A background sampler periodically reads GPU
   state (compute utilization, memory used/total, temperature, power draw) from
   `nvidia-smi` (with an NVML backend planned), so cost and capacity can be
   correlated with real hardware load.
3. **Prices each request.** The cost engine applies a per-model pricing table
   (USD per 1K input and output tokens) to every event and maintains running
   cost totals broken down by **model** and **tenant**.
4. **Exposes everything as metrics.** Costs and GPU stats are published on a
   Prometheus `/metrics` endpoint (with an optional OTEL exporter and an
   in-memory buffer for smoothing), ready to drop into the bundled Grafana
   dashboard.

## Why a sidecar

Running as a sidecar (same pod/host as the inference server) keeps Strike
out of the request hot path, language-agnostic toward the serving framework,
and trivially deployable as a Kubernetes sidecar or DaemonSet without modifying
the model server itself.

## Non-goals

Strike does not serve models, route traffic, or autoscale. It is an
observability and cost-attribution layer — it measures and reports; the
platform team acts on what it surfaces.

## Data flow

`InferenceEvent`s flow over an in-process channel to two consumers: the
inference collector (logging/forwarding) and the cost calculator (pricing +
aggregation). The GPU collector runs independently on a timer. Both feed the
metrics registry that backs the Prometheus endpoint.

## Architecture

                ┌────────────────────┐
Client Request → │ Inference Server  │ (vLLM / TGI / FastAPI)
                └─────────┬──────────┘
                          │
                          │ hooks / middleware
                          ▼
                ┌────────────────────┐
                │ Go Sidecar Agent   │  ← YOUR PRODUCT
                │                    │
                │ - request tracker  │
                │ - GPU sampler     │
                │ - cost engine      │
                └─────────┬──────────┘
                          │
          ┌───────────────┼────────────────┐
          ▼               ▼                ▼
   Prometheus      Optional OTEL      Local buffer
   /metrics        exporter           (in-memory queue)


## Project layout

strike/
│
├── cmd/
│   └── agent/
│       └── main.go
│
├── internal/
│   ├── api/
│   │   ├── server.go
│   │   ├── routes.go
│   │   └── handlers.go
│   │
│   ├── collector/
│   │   ├── inference_collector.go
│   │   ├── gpu_collector.go
│   │   └── sampler.go
│   │
│   ├── events/
│   │   └── processor.go
│   │
│   ├── metrics/
│   │   ├── prometheus.go
│   │   ├── registry.go
│   │   └── definitions.go
│   │
│   ├── cost/
│   │   ├── calculator.go
│   │   └── pricing.go
│   │
│   ├── gpu/
│   │   ├── nvml.go
│   │   └── nvidia_smi.go
│   │
│   ├── config/
│   │   └── config.go
│   │
│   └── logger/
│       └── logger.go
│
├── pkg/
│   └── types/
│       └── inference_event.go
│
├── deployments/
│   ├── docker/
│   │   ├── Dockerfile
│   │   └── docker-compose.yml
│   │
│   └── k8s/
│       ├── sidecar.yaml
│       └── daemonset.yaml
│
├── dashboards/
│   └── grafana/
│       └── inference-overview.json
│
├── scripts/
│   ├── run-local.sh
│   └── simulate-load.sh
│
├── go.mod
├── go.sum
└── README.md


## GPU visibility (how the sampler actually sees the GPU)

**The fundamental requirement: the GPU must be visible inside the sidecar's
container.** `nvidia-smi` (or NVML) only returns data if the container can see
the NVIDIA device files and driver libraries. A plain container can't — so the
deployment has to expose them.

### 1. Via the NVIDIA container runtime (the normal path)

- The host has the NVIDIA driver + `nvidia-container-toolkit` installed.
- The sidecar container requests GPU access. In Kubernetes that's either the
  `nvidia.com/gpu` resource (via the device plugin) or setting
  `NVIDIA_VISIBLE_DEVICES` / `NVIDIA_DRIVER_CAPABILITIES=utility`. In Docker
  it's `--gpus all`.
- The runtime then injects `nvidia-smi`, the driver libraries
  (`libnvidia-ml.so`), and the `/dev/nvidia*` device nodes into the sidecar
  container at start.
- Once injected, the sampler's exec of `nvidia-smi` (or an NVML `dlopen`) works
  exactly as it does on the host — it's reading the real driver, just from
  inside the container.

`NVIDIA_DRIVER_CAPABILITIES=utility` is the important one here: it's the
minimal capability that brings in `nvidia-smi`/NVML *without* needing the full
compute stack, since the sidecar only monitors — it doesn't run CUDA workloads.

### 2. Sidecar vs. DaemonSet — what each sees

- **Sidecar** (same pod as the inference server): it sees the GPU(s) assigned
  to that pod, so its `Sample()` returns rows for just those GPUs. This gives
  clean per-workload attribution — the GPU rows line up with the requests that
  pod is serving.
- **DaemonSet** (one agent per node): it's granted all GPUs on the node, so
  `Sample()` returns every GPU row for the whole host. This is node-level
  monitoring rather than per-pod attribution.

The repo's `deployments/k8s/` has both `sidecar.yaml` and `daemonset.yaml`,
which matches exactly these two modes.

### 3. What this means for the sampler abstraction

This is why the code hides capture behind the `Sampler` interface:

- `NvidiaSMISampler` needs the `nvidia-smi` binary present in the container
  image/PATH — cheap, requires only the `utility` capability.
- `NVMLSampler` needs `libnvidia-ml.so` mounted and would `dlopen` it via cgo —
  no subprocess, lower overhead, but a heavier build/runtime dependency.

If those device/driver mounts are absent (e.g. local dev on a Mac, or a
CPU-only node), `nvidia-smi` simply fails to run and `Sample()` returns an
error — which is the intended signal that "no NVIDIA backend is available here,"
and why the design pairs it with a fallback path.

**So: the sidecar doesn't get the GPU snapshot by virtue of being a sidecar —
it gets it because the deployment grants the container GPU visibility (device
nodes + driver libs via the NVIDIA runtime), and then `nvidia-smi`/NVML inside
the container reads the live driver to produce each `gpu.Sample`.**


## The `events` package (event-processing layer)

`internal/events` is the event-processing layer: the plumbing that currently
lives scattered across `main.go` and the raw channel. It was trimmed down to a
single file, `processor.go` — `model.go` and `buffer.go` were removed as
speculative until there's a concrete need for them.

### `processor.go` — the pipeline / dispatcher

This is where the fan-out currently hand-rolled in `main.go` belongs. Today
`main` has an anonymous goroutine copying events into `trackCh` and `costCh` —
that's pipeline logic leaking into `main`. `processor.go` should own:

- Reading from the ingest channel.
- Validating/normalizing each event (e.g. trim model name, default tenant,
  reject negative tokens). This is also the right home for the `tenant_id`
  normalization that the HTTP handler currently drops.
- Dispatching to registered consumers (cost engine, request tracker, metrics)
  via a `Register(consumer)` + fan-out API, so adding a consumer doesn't mean
  editing `main`.

With this in place, `main` shrinks to: create processor → register consumers →
start.

```
API handler ──► events.Processor ──► [validate/normalize]
                      │
                      └──► fan-out ──► cost engine
                                  └──► request tracker
                                  └──► metrics
```

### Why `model.go` and `buffer.go` were removed (for now)

- **`model.go`** would have held internal, validated/enriched event types,
  distinct from the `pkg/types` wire DTO. Deferred until events grow more than
  one shape; for now `pkg/types.InferenceEvent` is enough.
- **`buffer.go`** would have been the "Local buffer (in-memory queue)" from the
  architecture diagram — a bounded ring buffer that decouples ingest speed from
  processing/export speed, with an explicit backpressure / drop-oldest policy.
  Deferred until real bursts justify it; the current `make(chan, 1024)` is a
  good-enough buffer in the meantime.

The highest-value piece today is `processor.go`, because it removes real
duplication (the fan-out in `main`) and gives validation a home.


- Today (fan-out lives in main):
  API handler ──► inferenceEventChan ──► [main's anonymous goroutine copies to] ──► trackCh ──► inference collector
                                                                               └──► costCh  ──► cost engine

  After (fan-out lives in the processor):
  API handler ──► inferenceEventChan ──► events.Processor ──► fan-out ──► cost engine
                                                                     └──► request tracker
                                                                     └──► (metrics, …)

  So yes:
  1. The API handler still does the one thing it does now — decode JSON, build the InferenceEvent, push it onto inferenceEventChan. Unchanged.
  2. The events.Processor owns the consuming end of that channel. Its Start() ranges over inferenceEventChan, validates/normalizes each event (this is where the tenant_id
  fix lands), and fans out to every registered consumer.
  3. main shrinks to: create the processor, register the cost engine + inference collector as consumers, go processor.Start(), then pass inferenceEventChan to the API server
  as it does now.

  The key ownership shift: the consumers stop reading the channel directly. Right now cost.CostCalculator and collector.InferenceCollector each take a chan InferenceEvent
  and range over it themselves. In the new model, the processor is the only thing reading the channel, and it hands events to consumers through some consumer interface
  instead — something like:
   ```
   type Consumer interface {
         Handle(ev types.InferenceEvent)
   }
   ```
  That's the real design decision to make: does the processor push to consumers (call consumer.Handle(ev)), or fan out into a channel per consumer (what main does today)?

  - Push (Handle): simplest, no extra goroutines/channels. But one slow consumer blocks the others (synchronous).
  - Channel-per-consumer: each consumer keeps its own goroutine + buffered channel, so a slow one only backs up its own queue. More moving parts.

  For where you are now, push is the cleaner starting point — fewer concepts, and you can swap a consumer to its own channel later if one turns out to be slow. It also lets
  you delete the chan parameters from NewCostCalculator/NewInferenceCollector and have them just implement Handle.