#!/usr/bin/env bash
#
# simulate-load.sh — drive synthetic inference traffic at a running Strike agent.
#
# It POSTs randomized InferenceEvents to POST /v1/events so you can watch the
# cost engine and metrics react. Start the agent first with ./scripts/run-local.sh.
#
# Usage:
#   ./scripts/simulate-load.sh                 # 100 requests, 4 workers
#   REQUESTS=0 ./scripts/simulate-load.sh      # run forever (Ctrl-C to stop)
#   REQUESTS=500 CONCURRENCY=8 ./scripts/simulate-load.sh
#
# Environment:
#   STRIKE_URL    Base URL of the agent      (default http://localhost:5231)
#   REQUESTS      Total requests to send     (default 100; 0 = infinite)
#   CONCURRENCY   Parallel workers           (default 4)
#   DELAY         Seconds between requests    (default 0.1, per worker)

set -euo pipefail

STRIKE_URL="${STRIKE_URL:-http://localhost:5231}"
REQUESTS="${REQUESTS:-100}"
CONCURRENCY="${CONCURRENCY:-4}"
DELAY="${DELAY:-0.1}"

ENDPOINT="${STRIKE_URL%/}/v1/events"

# Models match the keys in internal/cost/pricing.go so costs are realistic.
MODELS=(gpt-4o gpt-4o-mini gpt-3.5-turbo llama-3-8b llama-3-70b mistral-7b mixtral-8x7b)
TENANTS=(acme globex initech umbrella hooli)

if ! command -v curl >/dev/null 2>&1; then
  echo "error: 'curl' is required" >&2
  exit 1
fi

# A unique-ish request id without depending on uuidgen being present.
gen_id() {
  if command -v uuidgen >/dev/null 2>&1; then
    uuidgen
  else
    printf 'req-%s-%s-%s' "$$" "${SECONDS}" "${RANDOM}"
  fi
}

# rand MIN MAX -> integer in [MIN, MAX].
rand() {
  local min=$1 max=$2
  echo $(( min + RANDOM % (max - min + 1) ))
}

send_one() {
  local id model tenant tokens_in tokens_out latency
  id="$(gen_id)"
  model="${MODELS[$((RANDOM % ${#MODELS[@]}))]}"
  tenant="${TENANTS[$((RANDOM % ${#TENANTS[@]}))]}"
  tokens_in="$(rand 50 2000)"
  tokens_out="$(rand 10 800)"
  latency="$(rand 40 3000)"

  curl -sS -o /dev/null -X POST "${ENDPOINT}" \
    -H 'Content-Type: application/json' \
    -d "{\"id\":\"${id}\",\"model\":\"${model}\",\"tokens_in\":${tokens_in},\"tokens_out\":${tokens_out},\"latency_ms\":${latency},\"tenant_id\":\"${tenant}\"}" \
    && echo "sent ${model} tenant=${tenant} in=${tokens_in} out=${tokens_out} ${latency}ms" \
    || echo "FAILED to POST to ${ENDPOINT}" >&2
}

# worker COUNT — send COUNT requests (COUNT<0 means run forever).
worker() {
  local count=$1 sent=0
  while [[ "${count}" -lt 0 || "${sent}" -lt "${count}" ]]; do
    send_one
    sent=$((sent + 1))
    sleep "${DELAY}"
  done
}

echo "simulate-load: target      ${ENDPOINT}"
echo "simulate-load: requests    ${REQUESTS} (0 = infinite)"
echo "simulate-load: concurrency ${CONCURRENCY}"
echo "simulate-load: delay       ${DELAY}s per worker"
echo

# Stop all workers if we get interrupted.
trap 'echo; echo "simulate-load: stopping..."; kill 0 2>/dev/null; exit 0' INT TERM

if [[ "${REQUESTS}" -eq 0 ]]; then
  per_worker=-1
else
  # Divide the total across workers; the first worker absorbs the remainder.
  per_worker=$(( REQUESTS / CONCURRENCY ))
  remainder=$(( REQUESTS % CONCURRENCY ))
fi

for i in $(seq 1 "${CONCURRENCY}"); do
  count="${per_worker}"
  if [[ "${REQUESTS}" -ne 0 && "${i}" -eq 1 ]]; then
    count=$(( per_worker + remainder ))
  fi
  worker "${count}" &
done

wait
echo
echo "simulate-load: done. Inspect results:"
echo "  curl -s ${STRIKE_URL%/}/v1/stats | jq ."
echo "  curl -s ${STRIKE_URL%/}/metrics   # if the Prometheus endpoint is wired up"
