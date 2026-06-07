package collector

import (
	"context"
	"log/slog"

	"github.com/johnchuks/strike/internal/logger"
	"github.com/johnchuks/strike/pkg/schema"
)

// Sampler reads the current state of the GPUs on the host. Implementations may
// use NVML bindings, the nvidia-smi CLI, or any other backend.
type Sampler interface {
	// Sample returns one entry per visible GPU. It returns an error if the
	// backend is unavailable (e.g. no NVIDIA driver present).
	Sample(ctx context.Context) ([]schema.GpuSample, error)
	// Name identifies the backend, for logging/diagnostics.
	Name() string
}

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
