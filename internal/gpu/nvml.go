package gpu

import (
	"context"
	"errors"
	"time"
)

// Sample is a point-in-time snapshot of a single GPU's utilization and health.
type Sample struct {
	Index          int       `json:"index"`
	Name           string    `json:"name"`
	UUID           string    `json:"uuid"`
	UtilizationPct float64   `json:"utilization_pct"` // compute utilization, 0-100
	MemoryUsedMB   float64   `json:"memory_used_mb"`
	MemoryTotalMB  float64   `json:"memory_total_mb"`
	TemperatureC   float64   `json:"temperature_c"`
	PowerWatts     float64   `json:"power_watts"`
	Timestamp      time.Time `json:"timestamp"`
}

// MemoryUtilizationPct returns memory usage as a percentage of total, or 0 if
// total capacity is unknown.
func (s Sample) MemoryUtilizationPct() float64 {
	if s.MemoryTotalMB <= 0 {
		return 0
	}
	return (s.MemoryUsedMB / s.MemoryTotalMB) * 100
}

// Sampler reads the current state of the GPUs on the host. Implementations may
// use NVML bindings, the nvidia-smi CLI, or any other backend.
type Sampler interface {
	// Sample returns one entry per visible GPU. It returns an error if the
	// backend is unavailable (e.g. no NVIDIA driver present).
	Sample(ctx context.Context) ([]Sample, error)
	// Name identifies the backend, for logging/diagnostics.
	Name() string
}

// ErrNotImplemented is returned by backends that are not built/available.
var ErrNotImplemented = errors.New("gpu: sampler backend not implemented")

// NVMLSampler samples GPU state via the NVIDIA Management Library (NVML).
//
// A real NVML integration requires cgo bindings against libnvidia-ml; until
// that build is wired up, this backend is a stub so that callers can select it
// behind the Sampler interface and fall back to the nvidia-smi backend.
type NVMLSampler struct{}

// NewNVMLSampler returns an NVML-backed sampler.
func NewNVMLSampler() *NVMLSampler { return &NVMLSampler{} }

func (n *NVMLSampler) Name() string { return "nvml" }

func (n *NVMLSampler) Sample(ctx context.Context) ([]Sample, error) {
	return nil, ErrNotImplemented
}
