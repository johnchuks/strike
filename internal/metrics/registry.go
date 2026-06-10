package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

// RegisterMetrics registers all Prometheus metrics with the default registry.
func RegisterMetrics() {
	prometheus.MustRegister(
		GpuUtilizationGauge,
		GpuMemoryUtilizationGauge,
		GpuMemoryUsedGauge,
		GpuMemoryTotalGauge,
		GpuTemperatureGauge,
		GpuPowerGauge,
		InferenceTokensCounter,
		InferenceRequestTotalCounter,
		InferenceCostCounter,
		InferenceCostSummary,
		InferenceCostHistogram,
		InferenceLatencySummary,
		InferenceLatencyHistogram,
	)
}
