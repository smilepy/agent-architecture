// Package tools provides the built-in tool implementations and the ToolExecutor interface.
package tools

import (
	"context"
	"encoding/json"
)

// Tool is the interface all tool implementations must satisfy.
type Tool interface {
	Spec() ToolSpec
	Execute(ctx context.Context, input json.RawMessage) (ToolResult, error)
}

// ToolSpec describes a tool to the LLM.
type ToolSpec struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// ToolResult encapsulates the output of a tool invocation.
type ToolResult struct {
	Content   string `json:"content"`
	IsError   bool   `json:"is_error,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// ToolCall represents a tool invocation requested by the model.
type ToolCall struct {
	ID    string          `json:"id"`
	Name  string          `json:"name"`
	Input json.RawMessage `json:"input"`
}

// ToolExecutor dispatches tool calls to their registered implementations.
type ToolExecutor interface {
	Execute(ctx context.Context, call ToolCall) (ToolResult, error)
	ListTools() []ToolSpec
	RegisterTool(tool Tool)
}
