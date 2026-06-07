package collector

import (
	"log/slog"

	"github.com/johnchuks/strike/internal/events"
	"github.com/johnchuks/strike/internal/logger"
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
}
