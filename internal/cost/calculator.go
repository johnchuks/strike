package cost

import (
	"log/slog"
	"sync"

	"github.com/johnbosco/strike/internal/events"
	"github.com/johnbosco/strike/internal/logger"
	"github.com/johnbosco/strike/pkg/types"
)

// CostCalculator consumes inference events, prices each one, and tracks
// running cost totals broken down by tenant and model.
type CostCalculator struct {
	logger *slog.Logger

	mu           sync.RWMutex
	totalCost    float64
	costByTenant map[string]float64
	costByModel  map[string]float64
}

func NewCostCalculator() events.Consumer {
	return &CostCalculator{
		logger:       logger.Get(),
		costByTenant: make(map[string]float64),
		costByModel:  make(map[string]float64),
	}
}

// Handle prices a single inference event and accumulates the running totals.
func (c *CostCalculator) Handle(event types.InferenceEvent) {
	cost := c.calculateCost(event)
	c.record(event, cost)

	c.logger.Info("priced inference event",
		"request_id", event.RequestID,
		"model", event.Model,
		"tenant_id", event.TenantID,
		"tokens_in", event.TokensIn,
		"tokens_out", event.TokensOut,
		"cost_usd", cost,
	)
}

// calculateCost prices a single inference event from its token usage.
func (c *CostCalculator) calculateCost(event types.InferenceEvent) float64 {
	return PricingFor(event.Model).CostOf(event.TokensIn, event.TokensOut)
}

// record accumulates the cost into the running totals.
func (c *CostCalculator) record(event types.InferenceEvent, cost float64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.totalCost += cost
	c.costByModel[event.Model] += cost
	if event.TenantID != "" {
		c.costByTenant[event.TenantID] += cost
	}
}

// TotalCost returns the cumulative cost in USD across all priced events.
func (c *CostCalculator) TotalCost() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.totalCost
}

// CostByTenant returns a snapshot of cumulative cost per tenant.
func (c *CostCalculator) CostByTenant() map[string]float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return cloneCostMap(c.costByTenant)
}

// CostByModel returns a snapshot of cumulative cost per model.
func (c *CostCalculator) CostByModel() map[string]float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return cloneCostMap(c.costByModel)
}

func cloneCostMap(m map[string]float64) map[string]float64 {
	out := make(map[string]float64, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
