package gpu

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/NVIDIA/go-nvml/pkg/nvml"
	"github.com/johnchuks/strike/internal/logger"
	"github.com/johnchuks/strike/pkg/schema"
)

// ErrNotImplemented is returned by backends that are not built/available.
var ErrNotImplemented = errors.New("gpu: sampler backend not implemented")

var NameNVML = "nvml"

type Sampler interface {
	// Sample collects GPU samples. It may return an error if the sampling fails,
	// but it should return partial results if some samples could be collected.
	Sample(ctx context.Context) ([]schema.GpuSample, error)

	// Name returns a human-friendly name for the sampler backend, for logging/diagnostics.
	Name() string
}

// NVMLSampler samples GPU state via the NVIDIA Management Library (NVML),
// reading utilization, memory, temperature, and power directly from the driver
// through the go-nvml bindings. NVML is initialized once (lazily, on the first
// Sample) and must be released with Close when the sampler is done.
type NVMLSampler struct {
	name   string
	logger *slog.Logger

	initOnce    sync.Once
	initErr     error
	initialized bool // true only after nvml.Init succeeded
}

// NewNVMLSampler returns an NVML-backed sampler.
func NewNVMLSampler() Sampler {
	return &NVMLSampler{
		name:   NameNVML,
		logger: logger.Get(),
	}
}

// Init initializes NVML exactly once; subsequent calls return the first result.
func (n *NVMLSampler) Init() error {
	n.initOnce.Do(func() {
		if ret := nvml.Init(); ret != nvml.SUCCESS {
			n.initErr = fmt.Errorf("nvml: init failed: %s", nvml.ErrorString(ret))
			n.logger.Error("failed to initialize NVML", "error", nvml.ErrorString(ret))
			return
		}
		n.initialized = true
	})
	return n.initErr
}

// Close releases NVML resources. It is a no-op if NVML was never successfully
// initialized, so it is safe to call on hosts without an NVIDIA driver (calling
// nvml.Shutdown without a loaded library aborts the process).
func (n *NVMLSampler) Close() error {
	if !n.initialized {
		return nil
	}
	if ret := nvml.Shutdown(); ret != nvml.SUCCESS {
		return fmt.Errorf("nvml: shutdown failed: %s", nvml.ErrorString(ret))
	}
	return nil
}

func (n *NVMLSampler) Sample(ctx context.Context) ([]schema.GpuSample, error) {
	n.logger.Debug("sampling GPUs via NVML")
	if err := n.Init(); err != nil {
		return nil, err
	}

	gpuCount := n.deviceCount()
	if gpuCount == 0 {
		return nil, errors.New("nvml: no GPUs found or failed to retrieve device count")
	}

	now := time.Now()
	samples := make([]schema.GpuSample, 0, gpuCount)
	for i := int32(0); i < gpuCount; i++ {
		d, err := n.deviceGetHandleByIndex(i)
		if err != nil {
			n.logger.Error("skipping GPU sample due to error retrieving device handle", "index", i, "error", err)
			continue
		}
		memoryUsedMB, memoryTotalMB := n.getMemoryInfo(d)
		var memoryUtilPct float64
		if memoryTotalMB > 0 {
			memoryUtilPct = (memoryUsedMB / memoryTotalMB) * 100
		}

		sample := schema.GpuSample{
			Index:                int(i),
			UUID:                 n.deviceUUID(d),
			Name:                 n.getName(d),
			DriverVersion:        n.systemDriverVersion(),
			MemoryUsedMB:         memoryUsedMB,
			MemoryTotalMB:        memoryTotalMB,
			GPUUtilizationPct:    n.getUtilizationRates(d),
			MemoryUtilizationPct: memoryUtilPct,
			TemperatureC:         n.getTemperature(d),
			PowerWatts:           n.getPowerUsage(d),
			Timestamp:            now,
		}
		samples = append(samples, sample)
	}
	return samples, nil
}

// Name identifies the backend, for logging/diagnostics.
func (n *NVMLSampler) Name() string {
	return n.name
}

// deviceCount returns the number of visible NVIDIA GPUs, or 0 if it cannot be retrieved.
func (n *NVMLSampler) deviceCount() int32 {
	count, ret := nvml.DeviceGetCount()
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get device count from NVML", "error", nvml.ErrorString(ret))
		return 0
	}
	return int32(count)
}

// deviceUUID returns the stable UUID for the given NVML device, or an empty string if it cannot be retrieved.
func (n *NVMLSampler) deviceUUID(d nvml.Device) string {
	uuid, ret := nvml.DeviceGetUUID(d)
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get device UUID from NVML", "error", nvml.ErrorString(ret))
		return ""
	}
	return uuid
}

func (n *NVMLSampler) systemDriverVersion() string {
	version, ret := nvml.SystemGetDriverVersion()
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get driver version from NVML", "error", nvml.ErrorString(ret))
		return ""
	}
	return version
}

func (n *NVMLSampler) getMemoryInfo(d nvml.Device) (usedMB, totalMB float64) {
	memInfo, ret := nvml.DeviceGetMemoryInfo(d)
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get memory info from NVML", "error", nvml.ErrorString(ret))
		return 0, 0
	}
	return float64(memInfo.Used) / (1024 * 1024), float64(memInfo.Total) / (1024 * 1024)
}

func (n *NVMLSampler) getUtilizationRates(d nvml.Device) (gpuUtilPct float64) {
	util, ret := nvml.DeviceGetUtilizationRates(d)
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get utilization rates from NVML", "error", nvml.ErrorString(ret))
		return 0
	}
	return float64(util.Gpu)
}

func (n *NVMLSampler) getTemperature(d nvml.Device) float64 {
	temp, ret := nvml.DeviceGetTemperature(d, nvml.TEMPERATURE_GPU)
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get temperature from NVML", "error", nvml.ErrorString(ret))
		return 0
	}
	return float64(temp)
}

func (n *NVMLSampler) getPowerUsage(d nvml.Device) float64 {
	powerMilliWatts, ret := nvml.DeviceGetPowerUsage(d)
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get power usage from NVML", "error", nvml.ErrorString(ret))
		return 0
	}
	return float64(powerMilliWatts) / 1000 // convert mW to W
}

func (n *NVMLSampler) getName(d nvml.Device) string {
	name, ret := nvml.DeviceGetName(d)
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get device name from NVML", "error", nvml.ErrorString(ret))
		return "unknown"
	}
	return name
}

func (n *NVMLSampler) deviceGetHandleByIndex(index int32) (nvml.Device, error) {
	d, ret := nvml.DeviceGetHandleByIndex(int(index))
	if ret != nvml.SUCCESS {
		n.logger.Error("failed to get device handle from NVML", "error", nvml.ErrorString(ret), "index", index)
		return nil, errors.New("nvml: failed to get device handle")
	}
	return d, nil
}
