#!/usr/bin/env bash
#
# run-local.sh — build and run the Strike sidecar agent locally.
#
# Usage:
#   ./scripts/run-local.sh            # run via `go run ./cmd/agent`
#   ./scripts/run-local.sh --build    # compile to ./bin/strike-agent, then run
#
# The agent serves its HTTP API on :5231 (see api.DefaultConfig). Once it is
# up, drive traffic at it with ./scripts/simulate-load.sh.

set -euo pipefail

# Resolve repo root from this script's location so it works from anywhere.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${ROOT_DIR}"

if ! command -v go >/dev/null 2>&1; then
  echo "error: 'go' is not installed or not on PATH" >&2
  exit 1
fi

echo "strike: repo root   ${ROOT_DIR}"
echo "strike: go version  $(go version)"
echo "strike: API addr    :5231"
echo "strike: endpoints   GET /healthz  GET /readyz  GET /version  POST /v1/events  GET /v1/stats"
echo

if [[ "${1:-}" == "--build" ]]; then
  mkdir -p bin
  echo "strike: building ./bin/strike-agent ..."
  go build -o bin/strike-agent ./cmd/agent
  echo "strike: starting ./bin/strike-agent"
  exec ./bin/strike-agent
else
  echo "strike: starting agent via 'go run ./cmd/agent'"
  exec go run ./cmd/agent
fi
