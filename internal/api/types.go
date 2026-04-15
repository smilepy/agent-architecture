package api

import "encoding/json"

// MessageRequest is the request body sent to the Anthropic /v1/messages endpoint.
type MessageRequest struct {
	Model     string       `json:"model"`
	MaxTokens int          `json:"max_tokens"`
	System    string       `json:"system,omitempty"`
	Messages  []APIMessage `json:"messages"`
	Tools     []APITool    `json:"tools,omitempty"`
	Stream    bool         `json:"stream"`
}

// APIMessage is a message in the Anthropic API format.
type APIMessage struct {
	Role    string            `json:"role"`
	Content []APIContentBlock `json:"content"`
}

// APIContentBlock is a polymorphic content block.
type APIContentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   any             `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

// APITool is a tool description sent to the model.
type APITool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// MessageResponse is the full (non-streaming) response.
type MessageResponse struct {
	ID           string            `json:"id"`
	Type         string            `json:"type"`
	Role         string            `json:"role"`
	Content      []APIContentBlock `json:"content"`
	Model        string            `json:"model"`
	StopReason   string            `json:"stop_reason"`
	StopSequence *string           `json:"stop_sequence"`
	Usage        APIUsage          `json:"usage"`
}

// APIUsage contains token counts returned by the API.
type APIUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}
