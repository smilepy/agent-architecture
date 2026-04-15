package tools

import (
	"context"
	"fmt"
)

// DefaultExecutor implements ToolExecutor using a Registry.
type DefaultExecutor struct {
	registry *Registry
}

// NewDefaultExecutor creates an executor with all built-in tools registered.
func NewDefaultExecutor(workspaceRoot string, bashTimeout int) *DefaultExecutor {
	reg := NewRegistry()
	e := &DefaultExecutor{registry: reg}

	// Register built-in tools
	e.RegisterTool(NewBashTool(bashTimeout))
	e.RegisterTool(NewReadFileTool())
	e.RegisterTool(NewWriteFileTool())
	e.RegisterTool(NewEditFileTool())
	e.RegisterTool(NewGlobSearchTool())
	e.RegisterTool(NewGrepSearchTool())
	e.RegisterTool(NewWebFetchTool())
	e.RegisterTool(NewWebSearchTool())
	e.RegisterTool(NewTodoWriteTool())
	e.RegisterTool(NewNotebookEditTool())

	return e
}

// Execute dispatches a tool call to its implementation.
func (e *DefaultExecutor) Execute(ctx context.Context, call ToolCall) (ToolResult, error) {
	t, ok := e.registry.Get(call.Name)
	if !ok {
		return ToolResult{IsError: true, Content: fmt.Sprintf("unknown tool: %q", call.Name)}, nil
	}
	return t.Execute(ctx, call.Input)
}

// ListTools returns specs of all registered tools.
func (e *DefaultExecutor) ListTools() []ToolSpec {
	return e.registry.List()
}

// RegisterTool adds a tool to the executor.
func (e *DefaultExecutor) RegisterTool(t Tool) {
	e.registry.Register(t)
}
