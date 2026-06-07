package schema

import "time"

type InferenceEvent struct {
	RequestID        string    `json:"id"`
	Model string    `json:"model"`
	TokensIn int	   `json:"tokens_in"`
	TokensOut int	   `json:"tokens_out"`
	LatencyMs int	   `json:"latency_ms"`
	Timestamp time.Time `json:"timestamp"`
	TenantID string    `json:"tenant_id,omitempty"`
}

