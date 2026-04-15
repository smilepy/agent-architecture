package tools

import (
	"context"
	"encoding/json"
)

// AgentToolFactory is a factory that creates a sub-agent runner.
// This breaks the import cycle between tools and runtime packages.
type AgentToolFactory interface {
	SpawnAgent(ctx context.Context, prompt, systemPrompt string) (string, error)
}

// AgentTool spawns a sub-agent to handle a sub-task.
type AgentTool struct {
	factory AgentToolFactory
}

// NewAgentTool creates an agent tool with the given factory.
func NewAgentTool(factory AgentToolFactory) *AgentTool {
	return &AgentTool{factory: factory}
}

type agentInput struct {
	Prompt       string `json:"prompt"`
	SystemPrompt string `json:"system_prompt,omitempty"`
	Description  string `json:"description,omitempty"`
}

func (t *AgentTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "Agent",
		Description: "Spawn a sub-agent to handle a complex sub-task autonomously.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"prompt": {"type": "string", "description": "The task for the sub-agent"},
				"system_prompt": {"type": "string", "description": "Optional additional instructions"},
				"description": {"type": "string", "description": "Brief description of the task"}
			},
			"required": ["prompt"]
		}`),
	}
}

func (t *AgentTool) Execute(ctx context.Context, input json.RawMessage) (ToolResult, error) {
	var inp agentInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	if t.factory == nil {
		return ToolResult{IsError: true, Content: "agent spawning not configured"}, nil
	}

	result, err := t.factory.SpawnAgent(ctx, inp.Prompt, inp.SystemPrompt)
	if err != nil {
		return ToolResult{IsError: true, Content: "agent error: " + err.Error()}, nil
	}

	return ToolResult{Content: result}, nil
}
