package telemetry

import "time"

// EventType enumerates session trace event types.
type EventType string

const (
	EventSessionStart  EventType = "session.start"
	EventSessionEnd    EventType = "session.end"
	EventToolCall      EventType = "tool.call"
	EventToolResult    EventType = "tool.result"
	EventAPIRequest    EventType = "api.request"
	EventAPIResponse   EventType = "api.response"
	EventAutoCompact   EventType = "session.compact"
)

// SessionTraceEvent is a single timestamped event in a session trace.
type SessionTraceEvent struct {
	Type      EventType              `json:"type"`
	SessionID string                 `json:"session_id"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data,omitempty"`
}
