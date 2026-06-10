package collector

import (
	"log/slog"

	"github.com/johnchuks/strike/internal/events"
	"github.com/johnchuks/strike/internal/logger"
	"github.com/johnchuks/strike/internal/metrics"
	"github.com/johnchuks/strike/pkg/schema"
)

type InferenceCollector struct {
	logger *slog.Logger
}

func NewInferenceCollector() events.Consumer {
	return &InferenceCollector{
		logger: logger.Get(),
	}
}

func (c *InferenceCollector) Handle(event schema.InferenceEvent) {
	c.logger.Info("inference event received",
		"request_id", event.RequestID,
		"model", event.Model,
		"tenant_id", event.TenantID,
	)
	// record metrics — label order must match the definitions: (tenant_id, model[, direction])
	metrics.InferenceTokensCounter.WithLabelValues(event.TenantID, event.Model, "in").Add(float64(event.TokensIn))
	metrics.InferenceTokensCounter.WithLabelValues(event.TenantID, event.Model, "out").Add(float64(event.TokensOut))
	metrics.InferenceRequestTotalCounter.WithLabelValues(event.TenantID, event.Model).Inc()
	metrics.InferenceLatencySummary.WithLabelValues(event.TenantID, event.Model).Observe(float64(event.LatencyMs))
	metrics.InferenceLatencyHistogram.WithLabelValues(event.TenantID, event.Model).Observe(float64(event.LatencyMs))
}
