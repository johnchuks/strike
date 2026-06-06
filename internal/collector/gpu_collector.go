package collector

import (
	"log/slog"

	"github.com/johnchuks/strike/internal/logger"
)

type GPUCollector struct {
	logger *slog.Logger
}

func NewGPUCollector() *GPUCollector {
	return &GPUCollector{
		logger: logger.Get(),
	}
}

func (c *GPUCollector) Start() {
	c.logger.Info("gpu collector started")
}
