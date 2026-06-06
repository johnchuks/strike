package cost

import "strings"

// ModelPricing defines the cost of running a model, expressed in USD per
// 1,000 tokens. Input (prompt) and output (generated) tokens are priced
// separately, mirroring how most inference providers bill.
type ModelPricing struct {
	// USD per 1K input/prompt tokens.
	InputPer1K float64
	// USD per 1K output/generated tokens.
	OutputPer1K float64
}

// CostOf returns the cost in USD for the given number of input and output
// tokens under this pricing.
func (p ModelPricing) CostOf(tokensIn, tokensOut int) float64 {
	return (float64(tokensIn)/1000.0)*p.InputPer1K +
		(float64(tokensOut)/1000.0)*p.OutputPer1K
}

// defaultPricing is the fallback applied when a model has no explicit entry.
// It is intentionally non-zero so that unknown models are still attributed
// some cost rather than silently reporting $0.
var defaultPricing = ModelPricing{InputPer1K: 0.0005, OutputPer1K: 0.0015}

// pricingTable maps a model name to its pricing. Keys are matched
// case-insensitively against the event's Model field.
var pricingTable = map[string]ModelPricing{
	"gpt-4o":        {InputPer1K: 0.0050, OutputPer1K: 0.0150},
	"gpt-4o-mini":   {InputPer1K: 0.00015, OutputPer1K: 0.00060},
	"gpt-3.5-turbo": {InputPer1K: 0.0005, OutputPer1K: 0.0015},
	"llama-3-8b":    {InputPer1K: 0.0002, OutputPer1K: 0.0002},
	"llama-3-70b":   {InputPer1K: 0.0009, OutputPer1K: 0.0009},
	"mistral-7b":    {InputPer1K: 0.00015, OutputPer1K: 0.00015},
	"mixtral-8x7b":  {InputPer1K: 0.00045, OutputPer1K: 0.00045},
}

// PricingFor returns the pricing for the given model name, falling back to
// defaultPricing when the model is unknown. Lookup is case-insensitive.
func PricingFor(model string) ModelPricing {
	if p, ok := pricingTable[strings.ToLower(strings.TrimSpace(model))]; ok {
		return p
	}
	return defaultPricing
}
