package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/johnchuks/strike/internal/api"
	"github.com/johnchuks/strike/internal/collector"
	"github.com/johnchuks/strike/internal/config"
	"github.com/johnchuks/strike/internal/cost"
	"github.com/johnchuks/strike/internal/events"
	"github.com/johnchuks/strike/internal/gpu"
	"github.com/johnchuks/strike/internal/logger"
	"github.com/johnchuks/strike/internal/metrics"
	"github.com/johnchuks/strike/pkg/schema"
)

func main() {
	log := logger.Get()

	// Load configuration from the environment (STRIKE_* vars, with defaults).
	cfg, err := config.Load()
	if err != nil {
		log.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}
	log.Info("loaded configuration",
		"server_addr", cfg.ServerAddr,
		"event_buffer_size", cfg.EventBufferSize,
		"gpu_sample_interval", cfg.GPUSampleInterval,
	)

	inferenceEventChan := make(chan schema.InferenceEvent, cfg.EventBufferSize)

	// Register Prometheus metrics so they are exported on GET /metrics.
	metrics.RegisterMetrics()

	// ctx is cancelled on SIGINT/SIGTERM, which drives graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Initialize event processor and register consumers
	eventProcessor := events.NewEventProcessor(inferenceEventChan)
	eventProcessor.RegisterConsumer(collector.NewInferenceCollector())
	eventProcessor.RegisterConsumer(cost.NewCostCalculator())

	// Start event processor in a separate goroutine
	go eventProcessor.Run()

	// Initialize GPU collector; track it with a WaitGroup so we can wait for the
	// sampling loop to stop before closing the samplers (avoids closing NVML
	// while a Sample is in flight).
	gpuCollector := collector.NewGPUCollector(cfg.GPUSampleInterval)
	gpuCollector.Register(gpu.NewNVMLSampler())

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		gpuCollector.Start(ctx)
	}()

	// Start API server (receives events on inferenceEventChan via POST /v1/events)
	apiServer := api.NewServer(api.Config{
		Addr:            cfg.ServerAddr,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		IdleTimeout:     cfg.IdleTimeout,
		ShutdownTimeout: cfg.ShutdownTimeout,
	}, inferenceEventChan)
	go func() {
		if err := apiServer.Start(); err != nil {
			log.Error("failed to start Strike Server", "error", err)
			stop() // server failed to come up; trigger shutdown
		}
	}()

	// Block until a shutdown signal (or a failed server start) cancels ctx.
	<-ctx.Done()
	log.Info("shutdown signal received, stopping strike agent")

	// Gracefully stop the API server.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := apiServer.Shutdown(shutdownCtx); err != nil {
		log.Error("error shutting down api server", "error", err)
	}

	// Wait for the GPU sampling loop to exit, then release sampler resources.
	wg.Wait()
	if err := gpuCollector.Close(); err != nil {
		log.Error("error closing gpu collector", "error", err)
	}

	log.Info("strike agent stopped")
}
