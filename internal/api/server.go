package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/johnchuks/strike/internal/logger"
	"github.com/johnchuks/strike/pkg/schema"
)

type Config struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

func DefaultConfig() Config {
	return Config{
		Addr:            ":5231",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}
}

type Server struct {
	cfg    Config
	logger *slog.Logger
	http   *http.Server
}

// NewServer creates a new API server with the given configuration and inference event channel.
func NewServer(cfg Config, inferenceEventChan chan schema.InferenceEvent) *Server {
	h := NewHandler(inferenceEventChan)
	mux := http.NewServeMux()
	RegisterRoutes(mux, h)

	return &Server{
		cfg:    cfg,
		logger: logger.Get(),
		http: &http.Server{
			Addr:         cfg.Addr,
			Handler:      mux,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
	}
}

// Start runs the HTTP server and blocks until it exits. It returns any error
func (s *Server) Start() error {
	s.logger.Info("api server starting", "addr", s.cfg.Addr)
	if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown gracefully shuts down the server, waiting for in-flight requests to complete or the context to expire.
func (s *Server) Shutdown(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, s.cfg.ShutdownTimeout)
	defer cancel()
	s.logger.Info("api server shutting down")
	return s.http.Shutdown(shutdownCtx)
}
