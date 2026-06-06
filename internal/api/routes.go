package api

import "net/http"

func RegisterRoutes(mux *http.ServeMux, h *Handler) {
	mux.HandleFunc("GET /healthz", h.Health)
	mux.HandleFunc("GET /readyz", h.Ready)
	mux.HandleFunc("GET /version", h.Version)

	mux.HandleFunc("POST /v1/events", h.IngestEvent)
	mux.HandleFunc("GET /v1/stats", h.Stats)
}
