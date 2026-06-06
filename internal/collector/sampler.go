package collector

import (
	"log/slog"

	"github.com/johnchuks/strike/internal/logger"
)

type Sampler struct {
	logger *slog.Logger
}

func NewSampler() *Sampler {
	return &Sampler{
		logger: logger.Get(),
	}
}

func (c *Sampler) Start() {
	c.logger.Info("sampler started")
}
