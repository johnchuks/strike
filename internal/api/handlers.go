package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/johnchuks/strike/internal/logger"
	"github.com/johnchuks/strike/pkg/schema"
)

type Handler struct {
	logger             *slog.Logger
	startedAt          time.Time
	inferenceEventChan chan schema.InferenceEvent
}

func NewHandler(inferenceEventChan chan schema.InferenceEvent) *Handler {
	return &Handler{
		logger:             logger.Get(),
		startedAt:          time.Now(),
		inferenceEventChan: inferenceEventChan,
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (h *Handler) Version(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":    "strike-agent",
		"version": "0.1.0",
		"uptime":  time.Since(h.startedAt).String(),
	})
}

func (h *Handler) IngestEvent(w http.ResponseWriter, r *http.Request) {
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	defer r.Body.Close()

	event := schema.InferenceEvent{
		RequestID: payload["id"].(string),
		Model:     payload["model"].(string),
		TokensIn:  int(payload["tokens_in"].(float64)),
		TokensOut: int(payload["tokens_out"].(float64)),
		LatencyMs: int(payload["latency_ms"].(float64)),
		Timestamp: time.Now(),
	}
	// tenant_id is optional; carry it through if present (normalization happens
	// in the event processor).
	if tid, ok := payload["tenant_id"].(string); ok {
		event.TenantID = tid
	}

	// send event to collector
	h.inferenceEventChan <- event

	h.logger.Info("event received", "payload", payload)
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"uptime": time.Since(h.startedAt).String(),
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
