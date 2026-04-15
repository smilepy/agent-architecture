package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// TodoWriteTool manages a simple in-session task list.
type TodoWriteTool struct {
	todos []todoItem
}

type todoItem struct {
	Content    string `json:"content"`
	Status     string `json:"status"` // "pending" | "in_progress" | "completed"
	ActiveForm string `json:"activeForm"`
}

func NewTodoWriteTool() *TodoWriteTool { return &TodoWriteTool{} }

type todoWriteInput struct {
	Todos []todoItem `json:"todos"`
}

func (t *TodoWriteTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "TodoWrite",
		Description: "Manage a todo list for tracking task progress.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"todos": {
					"type": "array",
					"items": {
						"type": "object",
						"properties": {
							"content": {"type": "string"},
							"status": {"type": "string", "enum": ["pending", "in_progress", "completed"]},
							"activeForm": {"type": "string"}
						},
						"required": ["content", "status", "activeForm"]
					}
				}
			},
			"required": ["todos"]
		}`),
	}
}

func (t *TodoWriteTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var inp todoWriteInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	t.todos = inp.Todos

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Updated todo list (%d items):\n", len(t.todos)))
	for i, todo := range t.todos {
		sb.WriteString(fmt.Sprintf("%d. [%s] %s\n", i+1, todo.Status, todo.Content))
	}

	return ToolResult{Content: sb.String()}, nil
}
