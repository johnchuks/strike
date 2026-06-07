package schema

import "time"

// Sample is a point-in-time snapshot of a single GPU's utilization and health.
type GpuSample struct {
	Index          int       `json:"index"`
	Name           string    `json:"name"`
	UUID           string    `json:"uuid"`
	DriverVersion  string    `json:"driver_version"`
	GPUUtilizationPct float64 `json:"gpu_utilization_pct"` // GPU compute utilization, 0-100
	MemoryUtilizationPct float64   `json:"utilization_pct"` // compute utilization, 0-100
	MemoryUsedMB   float64   `json:"memory_used_mb"`
	MemoryTotalMB  float64   `json:"memory_total_mb"`
	TemperatureC   float64   `json:"temperature_c"`
	PowerWatts     float64   `json:"power_watts"`
	Timestamp      time.Time `json:"timestamp"`
}
