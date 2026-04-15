package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/sergi/go-diff/diffmatchpatch"
)

// EditFileTool performs exact string replacement in files.
type EditFileTool struct{}

func NewEditFileTool() *EditFileTool { return &EditFileTool{} }

type editFileInput struct {
	FilePath   string `json:"file_path"`
	OldString  string `json:"old_string"`
	NewString  string `json:"new_string"`
	ReplaceAll bool   `json:"replace_all,omitempty"`
}

func (t *EditFileTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "EditFile",
		Description: "Replace old_string with new_string in a file. old_string must uniquely match unless replace_all is true.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"file_path": {"type": "string"},
				"old_string": {"type": "string", "description": "The exact text to find"},
				"new_string": {"type": "string", "description": "The replacement text"},
				"replace_all": {"type": "boolean", "description": "Replace all occurrences"}
			},
			"required": ["file_path", "old_string", "new_string"]
		}`),
	}
}

func (t *EditFileTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var inp editFileInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	data, err := os.ReadFile(inp.FilePath)
	if err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("read file: %v", err)}, nil
	}

	content := string(data)

	count := strings.Count(content, inp.OldString)
	if count == 0 {
		return ToolResult{IsError: true, Content: "old_string not found in file"}, nil
	}
	if count > 1 && !inp.ReplaceAll {
		return ToolResult{IsError: true, Content: fmt.Sprintf("old_string matches %d times; use replace_all or provide more context", count)}, nil
	}

	var newContent string
	if inp.ReplaceAll {
		newContent = strings.ReplaceAll(content, inp.OldString, inp.NewString)
	} else {
		newContent = strings.Replace(content, inp.OldString, inp.NewString, 1)
	}

	if err := os.WriteFile(inp.FilePath, []byte(newContent), 0o644); err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("write file: %v", err)}, nil
	}

	// Generate a short diff for the result message
	dmp := diffmatchpatch.New()
	diffs := dmp.DiffMain(inp.OldString, inp.NewString, false)
	diff := dmp.DiffPrettyText(diffs)

	return ToolResult{Content: fmt.Sprintf("Replaced %d occurrence(s) in %s\n%s", count, inp.FilePath, diff)}, nil
}
