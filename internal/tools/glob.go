package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// GlobSearchTool finds files by glob pattern.
type GlobSearchTool struct{}

func NewGlobSearchTool() *GlobSearchTool { return &GlobSearchTool{} }

type globInput struct {
	Pattern string `json:"pattern"`
	Path    string `json:"path,omitempty"`
}

func (t *GlobSearchTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "GlobSearch",
		Description: "Find files matching a glob pattern. Supports ** and {a,b} brace expansion.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"pattern": {"type": "string", "description": "Glob pattern, e.g. **/*.go"},
				"path": {"type": "string", "description": "Base directory (default: current)"}
			},
			"required": ["pattern"]
		}`),
	}
}

func (t *GlobSearchTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var inp globInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	base := inp.Path
	if base == "" {
		var err error
		base, err = os.Getwd()
		if err != nil {
			base = "."
		}
	}

	// Expand brace patterns
	patterns := expandBraces(inp.Pattern)
	var allMatches []string
	seen := make(map[string]bool)

	for _, pat := range patterns {
		full := pat
		if !filepath.IsAbs(pat) {
			full = filepath.Join(base, pat)
		}
		matches, err := doublestar.FilepathGlob(full)
		if err != nil {
			continue
		}
		for _, m := range matches {
			if !seen[m] {
				seen[m] = true
				allMatches = append(allMatches, m)
			}
		}
	}

	sort.Strings(allMatches)

	if len(allMatches) == 0 {
		return ToolResult{Content: "No files found"}, nil
	}

	return ToolResult{Content: strings.Join(allMatches, "\n")}, nil
}

// expandBraces expands shell-style brace patterns: {a,b} -> [a, b]
func expandBraces(pattern string) []string {
	start := strings.Index(pattern, "{")
	if start < 0 {
		return []string{pattern}
	}
	end := strings.Index(pattern[start:], "}")
	if end < 0 {
		return []string{pattern}
	}
	end += start

	prefix := pattern[:start]
	suffix := pattern[end+1:]
	alts := strings.Split(pattern[start+1:end], ",")

	var result []string
	for _, alt := range alts {
		expanded := expandBraces(prefix + alt + suffix)
		result = append(result, expanded...)
	}
	return result
}
