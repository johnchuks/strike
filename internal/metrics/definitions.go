package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	// GpuUtilizationGauge is a Prometheus gauge vector that tracks GPU utilization percentage for each GPU.
	GpuUtilizationGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "strike_gpu_utilization_pct",
			Help: "GPU utilization percentage (0-100) for each GPU",
		},
		[]string{"gpu_uuid", "gpu_name"},
	)

	// GpuMemoryUtilizationGauge is a Prometheus gauge vector that tracks GPU memory utilization percentage for each GPU.
	GpuMemoryUtilizationGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "strike_gpu_memory_utilization_pct",
			Help: "GPU memory utilization percentage (0-100) for each GPU",
		},
		[]string{"gpu_uuid", "gpu_name"},
	)

	// GpuMemoryUsedGauge is a Prometheus gauge vector that tracks GPU memory used in MB for each GPU.
	GpuMemoryUsedGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "strike_gpu_memory_used_mb",
			Help: "GPU memory used in MB for each GPU",
		},
		[]string{"gpu_uuid", "gpu_name", "driver_version"},
	)

	// GpuMemoryTotalGauge is a Prometheus gauge vector that tracks total GPU memory in MB for each GPU.
	GpuMemoryTotalGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "strike_gpu_memory_total_mb",
			Help: "Total GPU memory in MB for each GPU",
		},
		[]string{"gpu_uuid", "gpu_name", "driver_version"},
	)

	// GpuTemperatureGauge is a Prometheus gauge vector that tracks GPU temperature in Celsius for each GPU.
	GpuTemperatureGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "strike_gpu_temperature_c",
			Help: "GPU temperature in Celsius for each GPU",
		},
		[]string{"gpu_uuid", "gpu_name", "driver_version"},
	)

	// GpuPowerGauge is a Prometheus gauge vector that tracks GPU power usage in watts for each GPU.
	GpuPowerGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "strike_gpu_power_watts",
			Help: "GPU power usage in watts for each GPU",
		},
		[]string{"gpu_uuid", "gpu_name", "driver_version"},
	)

	// InferenceCostCounter is a Prometheus counter vector that tracks total inference cost in USD, partitioned by tenant and model.
	InferenceCostCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "strike_inference_cost_usd_total",
			Help: "Total inference cost in USD, partitioned by tenant and model",
		},
		[]string{"tenant_id", "model"},
	)

	InferenceRequestTotalCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "strike_inference_requests_total",
			Help: "Total number of inference requests, partitioned by tenant and model",
		},
		[]string{"tenant_id", "model"},
	)

	InferenceTokensCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "strike_inference_tokens_total",
			Help: "Total number of tokens processed in inference requests, partitioned by tenant and model",
		},
		[]string{"tenant_id", "model", "direction"}, // direction is "in" or "out"
	)

	InferenceRequestDurationHistogram = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "strike_inference_request_duration_seconds",
			Help:    "Duration of inference requests in seconds, partitioned by tenant and model",
			Buckets: prometheus.ExponentialBuckets(0.01, 2, 15), // 10ms to ~5hr
		},
		[]string{"tenant_id", "model"},
	)

	InferenceCostSummary = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name:       "strike_inference_cost_usd_summary",
			Help:       "Summary of inference cost in USD, partitioned by tenant and model",
			Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
		},
		[]string{"tenant_id", "model"},
	)

	InferenceCostHistogram = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "strike_inference_cost_usd_histogram",
			Help:    "Histogram of inference cost in USD, partitioned by tenant and model",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 20), // $1m to $1k
		},
		[]string{"tenant_id", "model"},
	)

	InferenceLatencySummary = prometheus.NewSummaryVec(
		prometheus.SummaryOpts{
			Name:       "strike_inference_latency_ms_summary",
			Help:       "Summary of inference latency in milliseconds, partitioned by tenant and model",
			Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
		},
		[]string{"tenant_id", "model"},
	)

	InferenceLatencyHistogram = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "strike_inference_latency_ms_histogram",
			Help:    "Histogram of inference latency in milliseconds, partitioned by tenant and model",
			Buckets: prometheus.ExponentialBuckets(1, 2, 20), // 1ms to ~17hr
		},
		[]string{"tenant_id", "model"},
	)
)
