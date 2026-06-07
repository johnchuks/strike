package main

import (
	"github.com/johnchuks/strike/internal/api"
	"github.com/johnchuks/strike/internal/collector"
	"github.com/johnchuks/strike/internal/cost"
	"github.com/johnchuks/strike/internal/events"
	"github.com/johnchuks/strike/internal/logger"
	"github.com/johnchuks/strike/pkg/schema"
)

var inferenceEventChan = make(chan schema.InferenceEvent, 1024)

func main() {
	log := logger.Get()

	// Initialize event processor and register consumers
	eventProcessor := events.NewEventProcessor(inferenceEventChan)
	eventProcessor.RegisterConsumer(collector.NewInferenceCollector())
	eventProcessor.RegisterConsumer(cost.NewCostCalculator())

	// Start event processor in a separate goroutine
	go eventProcessor.Run()

	// Initialize collectors
	gpuCollector := collector.NewGPUCollector()
	go gpuCollector.Start()

	// Start API server (receives events on inferenceEventChan via POST /v1/events)
	apiServer := api.NewServer(api.DefaultConfig(), inferenceEventChan)
	if err := apiServer.Start(); err != nil {
		log.Error("failed to start Strike Server", "error", err)
	}
}