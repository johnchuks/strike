# syntax=docker/dockerfile:1
#
# Build context must be the repo root, e.g.:
#   docker build -f deployments/docker/Dockerfile -t strike-agent .

# ---- Build stage ----
FROM golang:1.23-bookworm AS build

# cgo is REQUIRED: the NVIDIA go-nvml bindings do not compile with CGO disabled.
# The golang:*-bookworm image already includes gcc, so no extra packages needed.
ENV CGO_ENABLED=1 \
    GOOS=linux

WORKDIR /src

# Download dependencies first so this layer is cached unless go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

# Build the agent.
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/strike-agent ./cmd/agent

# ---- Runtime stage ----
# Debian (glibc) is required because the cgo build is dynamically linked; a
# static/distroless base would not run it. The NVIDIA container runtime injects
# libnvidia-ml.so / nvidia-smi at container start, so we do NOT bundle the driver.
FROM debian:bookworm-slim AS runtime

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

# Run as an unprivileged user.
RUN useradd --system --uid 10001 strike
USER 10001

COPY --from=build /out/strike-agent /usr/local/bin/strike-agent

# Default API/metrics port (override with STRIKE_SERVER_ADDR).
EXPOSE 5231

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -fsS http://localhost:5231/healthz || exit 1

ENTRYPOINT ["/usr/local/bin/strike-agent"]
