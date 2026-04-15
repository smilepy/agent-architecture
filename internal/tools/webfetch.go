package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-shiori/go-readability"
)

// WebFetchTool fetches and extracts web page content.
type WebFetchTool struct{}

func NewWebFetchTool() *WebFetchTool { return &WebFetchTool{} }

type webFetchInput struct {
	URL    string `json:"url"`
	Format string `json:"format,omitempty"` // "markdown" | "text" | "html"
}

func (t *WebFetchTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "WebFetch",
		Description: "Fetch a URL and extract readable text content.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"url": {"type": "string", "description": "URL to fetch"},
				"format": {"type": "string", "enum": ["markdown", "text", "html"]}
			},
			"required": ["url"]
		}`),
	}
}

func (t *WebFetchTool) Execute(ctx context.Context, input json.RawMessage) (ToolResult, error) {
	var inp webFetchInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, inp.URL, nil)
	if err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("invalid URL: %v", err)}, nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; claw-agent/1.0)")

	resp, err := client.Do(req)
	if err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("fetch error: %v", err)}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return ToolResult{IsError: true, Content: fmt.Sprintf("HTTP %d", resp.StatusCode)}, nil
	}

	article, err := readability.FromReader(resp.Body, req.URL)
	if err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("parse error: %v", err)}, nil
	}

	content := article.TextContent
	if inp.Format == "html" {
		content = article.Content
	}

	content = strings.TrimSpace(content)
	if len(content) > MaxBashOutputBytes {
		content = content[:MaxBashOutputBytes] + "\n[truncated]"
	}

	return ToolResult{Content: content}, nil
}
