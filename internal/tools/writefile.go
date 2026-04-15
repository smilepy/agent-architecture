package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// WriteFileTool writes or overwrites a file.
type WriteFileTool struct{}

func NewWriteFileTool() *WriteFileTool { return &WriteFileTool{} }

type writeFileInput struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

func (t *WriteFileTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "WriteFile",
		Description: "Write content to a file, creating parent directories as needed.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"file_path": {"type": "string", "description": "Absolute path to write"},
				"content": {"type": "string", "description": "File content"}
			},
			"required": ["file_path", "content"]
		}`),
	}
}

func (t *WriteFileTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var inp writeFileInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	if err := os.MkdirAll(filepath.Dir(inp.FilePath), 0o755); err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("create dirs: %v", err)}, nil
	}

	if err := os.WriteFile(inp.FilePath, []byte(inp.Content), 0o644); err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("write file: %v", err)}, nil
	}

	return ToolResult{Content: fmt.Sprintf("Written %d bytes to %s", len(inp.Content), inp.FilePath)}, nil
}
