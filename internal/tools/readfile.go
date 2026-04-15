package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ReadFileTool reads file contents with line numbers.
type ReadFileTool struct{}

func NewReadFileTool() *ReadFileTool { return &ReadFileTool{} }

type readFileInput struct {
	FilePath string `json:"file_path"`
	Offset   int    `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

func (t *ReadFileTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "ReadFile",
		Description: "Read file contents. Returns lines with line numbers in cat -n format.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"file_path": {"type": "string", "description": "Absolute path to the file"},
				"offset": {"type": "integer", "description": "Start at this line (1-indexed)"},
				"limit": {"type": "integer", "description": "Maximum lines to read"}
			},
			"required": ["file_path"]
		}`),
	}
}

func (t *ReadFileTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var inp readFileInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	data, err := os.ReadFile(inp.FilePath)
	if err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("read %s: %v", inp.FilePath, err)}, nil
	}

	lines := strings.Split(string(data), "\n")
	start := 0
	end := len(lines)

	if inp.Offset > 0 {
		start = inp.Offset - 1
		if start >= len(lines) {
			start = len(lines) - 1
		}
	}
	if inp.Limit > 0 && start+inp.Limit < end {
		end = start + inp.Limit
	}

	var sb strings.Builder
	for i, line := range lines[start:end] {
		sb.WriteString(fmt.Sprintf("%6d\t%s\n", start+i+1, line))
	}

	// Check total size
	out := sb.String()
	if len(out) > MaxBashOutputBytes {
		return ToolResult{
			Content:   out[:MaxBashOutputBytes] + "\n[truncated]",
			Truncated: true,
		}, nil
	}

	return ToolResult{Content: out}, nil
}

func formatLineNum(n int) string { return strconv.Itoa(n) }
var _ = formatLineNum // suppress unused warning
