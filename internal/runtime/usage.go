package runtime

// This file is intentionally minimal. Token usage tracking is handled
// by the telemetry package (internal/telemetry). This file provides
// runtime-level helpers that reference the telemetry package.

import "github.com/smilepy/agent-architecture/internal/telemetry"

// newUsageTracker creates a telemetry.UsageTracker for the given session.
func newUsageTracker(sessionID, model string) *telemetry.UsageTracker {
	return telemetry.NewUsageTracker(sessionID, model)
}
