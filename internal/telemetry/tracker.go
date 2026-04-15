// Package telemetry tracks token usage, cost estimation, and session events.
package telemetry

import (
	"sync/atomic"
)

// Pricing per million tokens (USD).
var modelPricing = map[string][2]float64{
	// [input, output] per million tokens
	"claude-opus":   {15.0, 75.0},
	"claude-sonnet": {3.0, 15.0},
	"claude-haiku":  {0.8, 4.0},
}

func priceFor(model string) (inputPerM, outputPerM float64) {
	for prefix, price := range modelPricing {
		if len(model) >= len(prefix) && model[:len(prefix)] == prefix {
			return price[0], price[1]
		}
	}
	return 3.0, 15.0 // default to sonnet pricing
}

// UsageTracker atomically accumulates token counts for a session.
type UsageTracker struct {
	sessionID    string
	model        string
	inputTokens  atomic.Int64
	outputTokens atomic.Int64
	cacheRead    atomic.Int64
}

// NewUsageTracker creates a tracker for the given session and model.
func NewUsageTracker(sessionID, model string) *UsageTracker {
	return &UsageTracker{sessionID: sessionID, model: model}
}

// RecordUsage records token counts from a single API call.
func (t *UsageTracker) RecordUsage(input, output, cacheRead int) {
	t.inputTokens.Add(int64(input))
	t.outputTokens.Add(int64(output))
	t.cacheRead.Add(int64(cacheRead))
}

// UsageSummary holds aggregated usage data.
type UsageSummary struct {
	SessionID        string  `json:"session_id"`
	Model            string  `json:"model"`
	InputTokens      int64   `json:"input_tokens"`
	OutputTokens     int64   `json:"output_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
}

// Summary returns a snapshot of aggregated usage.
func (t *UsageTracker) Summary() UsageSummary {
	in := t.inputTokens.Load()
	out := t.outputTokens.Load()
	cache := t.cacheRead.Load()

	inputPerM, outputPerM := priceFor(t.model)
	cost := float64(in)/1_000_000*inputPerM + float64(out)/1_000_000*outputPerM

	return UsageSummary{
		SessionID:        t.sessionID,
		Model:            t.model,
		InputTokens:      in,
		OutputTokens:     out,
		CacheReadTokens:  cache,
		EstimatedCostUSD: cost,
	}
}

// TotalTokens returns combined input+output token count.
func (t *UsageTracker) TotalTokens() int64 {
	return t.inputTokens.Load() + t.outputTokens.Load()
}
