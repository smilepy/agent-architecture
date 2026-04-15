package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// GrepSearchTool searches file contents by regex.
type GrepSearchTool struct{}

func NewGrepSearchTool() *GrepSearchTool { return &GrepSearchTool{} }

type grepInput struct {
	Pattern     string `json:"pattern"`
	Path        string `json:"path,omitempty"`
	Glob        string `json:"glob,omitempty"`
	OutputMode  string `json:"output_mode,omitempty"` // "content" | "files_with_matches" | "count"
	ContextLines int   `json:"context_lines,omitempty"`
}

func (t *GrepSearchTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "GrepSearch",
		Description: "Search file contents using a regex pattern.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"pattern": {"type": "string", "description": "Regex pattern"},
				"path": {"type": "string", "description": "Directory to search"},
				"glob": {"type": "string", "description": "File filter glob (e.g. *.go)"},
				"output_mode": {"type": "string", "enum": ["content", "files_with_matches", "count"]}
			},
			"required": ["pattern"]
		}`),
	}
}

func (t *GrepSearchTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var inp grepInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	re, err := regexp.Compile(inp.Pattern)
	if err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("invalid pattern: %v", err)}, nil
	}

	searchPath := inp.Path
	if searchPath == "" {
		searchPath = "."
	}

	if inp.OutputMode == "" {
		inp.OutputMode = "content"
	}

	var results []string
	totalCount := 0

	err = filepath.WalkDir(searchPath, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if inp.Glob != "" {
			matched, _ := filepath.Match(inp.Glob, filepath.Base(path))
			if !matched {
				return nil
			}
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		lines := strings.Split(string(data), "\n")
		fileMatched := false
		for i, line := range lines {
			if re.MatchString(line) {
				fileMatched = true
				totalCount++
				if inp.OutputMode == "content" {
					results = append(results, fmt.Sprintf("%s:%d: %s", path, i+1, line))
				}
			}
		}
		if fileMatched && inp.OutputMode == "files_with_matches" {
			results = append(results, path)
		}
		return nil
	})
	if err != nil {
		return ToolResult{IsError: true, Content: err.Error()}, nil
	}

	if inp.OutputMode == "count" {
		return ToolResult{Content: fmt.Sprintf("%d matches", totalCount)}, nil
	}

	if len(results) == 0 {
		return ToolResult{Content: "No matches found"}, nil
	}

	out := strings.Join(results, "\n")
	if len(out) > MaxBashOutputBytes {
		out = out[:MaxBashOutputBytes] + "\n[truncated]"
	}
	return ToolResult{Content: out}, nil
}
