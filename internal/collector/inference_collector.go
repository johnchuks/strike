package collector

import (
	"log/slog"

	"github.com/johnbosco/strike/internal/events"
	"github.com/johnbosco/strike/internal/logger"
	"github.com/johnbosco/strike/pkg/types"
)

type InferenceCollector struct {
	logger *slog.Logger
}

func NewInferenceCollector() events.Consumer {
	return &InferenceCollector{
		logger: logger.Get(),
	}
}

func (c *InferenceCollector) Handle(event types.InferenceEvent) {
	c.logger.Info("inference event received",
		"request_id", event.RequestID,
		"model", event.Model,
		"tenant_id", event.TenantID,
	)
}
