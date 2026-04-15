package tools

import (
	"context"
	"encoding/json"
)

// WebSearchTool performs web searches.
// Currently returns a stub - integrate with a search API as needed.
type WebSearchTool struct{}

func NewWebSearchTool() *WebSearchTool { return &WebSearchTool{} }

type webSearchInput struct {
	Query string `json:"query"`
}

func (t *WebSearchTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "WebSearch",
		Description: "Search the web for information.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"query": {"type": "string", "description": "Search query"}
			},
			"required": ["query"]
		}`),
	}
}

func (t *WebSearchTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var inp webSearchInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}
	// Stub: return a message indicating search is not configured
	return ToolResult{
		Content: "WebSearch: no search provider configured. Set SEARCH_API_KEY to enable.",
	}, nil
}
