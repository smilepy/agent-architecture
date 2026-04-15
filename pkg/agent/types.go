// Package agent provides the public API for running claw agents programmatically.
package agent

// RunRequest is the input for a single agent run.
type RunRequest struct {
	// Prompt is the user message to send.
	Prompt string `json:"prompt"`

	// SessionID is optional. If empty a new session is created.
	// Use "latest" to resume the most recent session.
	SessionID string `json:"session_id,omitempty"`

	// Model overrides the default model (optional).
	Model string `json:"model,omitempty"`

	// Stream indicates whether to use streaming output.
	Stream bool `json:"stream"`

	// MaxIterations caps the agent loop iterations (0 = default).
	MaxIterations int `json:"max_iterations,omitempty"`
}

// RunResponse is returned after a non-streaming run.
type RunResponse struct {
	// SessionID of the run.
	SessionID string `json:"session_id"`

	// Text is the final assistant text response.
	Text string `json:"text"`

	// StopReason is the API stop_reason of the last turn.
	StopReason string `json:"stop_reason"`

	// Usage holds token counts for the run.
	Usage RunUsage `json:"usage"`
}

// RunUsage holds token usage statistics.
type RunUsage struct {
	InputTokens      int64   `json:"input_tokens"`
	OutputTokens     int64   `json:"output_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
}

// StreamChunk is emitted during a streaming run.
type StreamChunk struct {
	// Type is one of "text", "tool_call", "tool_result", "done", "error".
	Type string `json:"type"`

	// Text is set for type="text".
	Text string `json:"text,omitempty"`

	// ToolName is set for type="tool_call".
	ToolName string `json:"tool_name,omitempty"`

	// Error is set for type="error".
	Error string `json:"error,omitempty"`
}
