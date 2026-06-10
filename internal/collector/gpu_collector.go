package collector

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/johnchuks/strike/internal/gpu"
	"github.com/johnchuks/strike/internal/logger"
	"github.com/johnchuks/strike/internal/metrics"
)

// defaultSampleInterval is used when NewGPUCollector is given a non-positive interval.
const defaultSampleInterval = 5 * time.Second

type GPUCollector struct {
	logger   *slog.Logger
	samplers []gpu.Sampler
	interval time.Duration
}

func NewGPUCollector(interval time.Duration) *GPUCollector {
	if interval <= 0 {
		interval = defaultSampleInterval
	}
	return &GPUCollector{
		logger:   logger.Get(),
		interval: interval,
	}
}

func (c *GPUCollector) Register(sampler gpu.Sampler) {
	c.samplers = append(c.samplers, sampler)
}

// Close releases resources held by any registered sampler that supports it
// (e.g. the NVML backend calls nvml.Shutdown). It should be called after Start
// has returned so no sample is in flight. Samplers without a Close are skipped.
func (c *GPUCollector) Close() error {
	var errs []error
	for _, sampler := range c.samplers {
		closer, ok := sampler.(interface{ Close() error })
		if !ok {
			continue
		}
		if err := closer.Close(); err != nil {
			c.logger.Error("failed to close sampler", "sampler", sampler.Name(), "error", err)
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Start samples every registered sampler immediately and then once per interval
// until ctx is cancelled.
func (c *GPUCollector) Start(ctx context.Context) {
	c.logger.Info("gpu collector started", "interval", c.interval)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.collect(ctx) // sample once up front instead of waiting a full interval

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("gpu collector stopping", "reason", ctx.Err())
			return
		case <-ticker.C:
			c.collect(ctx)
		}
	}
}

// collect samples each registered sampler once. An error from one sampler is
// logged and skipped so it neither aborts the tick nor stops the collector.
func (c *GPUCollector) collect(ctx context.Context) {
	for _, sampler := range c.samplers {
		samples, err := sampler.Sample(ctx)
		if err != nil {
			c.logger.Error("failed to collect gpu samples", "sampler", sampler.Name(), "error", err)
			continue
		}

		for _, sample := range samples {
			c.logger.Info("gpu sample collected",
				"sampler", sampler.Name(),
				"index", sample.Index,
				"name", sample.Name,
				"uuid", sample.UUID,
				"driver_version", sample.DriverVersion,
				"gpu_utilization_pct", sample.GPUUtilizationPct,
				"memory_utilization_pct", sample.MemoryUtilizationPct,
				"memory_used_mb", sample.MemoryUsedMB,
				"memory_total_mb", sample.MemoryTotalMB,
				"temperature_c", sample.TemperatureC,
				"power_watts", sample.PowerWatts,
			)
			metrics.GpuUtilizationGauge.WithLabelValues(sample.UUID, sample.Name).Set(sample.GPUUtilizationPct)
			metrics.GpuMemoryUtilizationGauge.WithLabelValues(sample.UUID, sample.Name).Set(sample.MemoryUtilizationPct)
			metrics.GpuMemoryUsedGauge.WithLabelValues(sample.UUID, sample.Name, sample.DriverVersion).Set(sample.MemoryUsedMB)
			metrics.GpuMemoryTotalGauge.WithLabelValues(sample.UUID, sample.Name, sample.DriverVersion).Set(sample.MemoryTotalMB)
			metrics.GpuTemperatureGauge.WithLabelValues(sample.UUID, sample.Name, sample.DriverVersion).Set(sample.TemperatureC)
			metrics.GpuPowerGauge.WithLabelValues(sample.UUID, sample.Name, sample.DriverVersion).Set(sample.PowerWatts)
		}
	}
}
