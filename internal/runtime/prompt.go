package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// BuildSystemPrompts constructs the system prompt segments for the runtime.
// It includes: base agent prompt, project CLAUDE.md if present, git context.
func BuildSystemPrompts(workspaceRoot string) []string {
	var prompts []string

	// Base agent description
	prompts = append(prompts, baseAgentPrompt())

	// Project CLAUDE.md (project-specific instructions)
	if mem := loadClaudemd(workspaceRoot); mem != "" {
		prompts = append(prompts, mem)
	}

	return prompts
}

func baseAgentPrompt() string {
	return fmt.Sprintf(`You are an AI agent powered by Claude. Today's date is %s.

You have access to tools to help you complete tasks. Use them carefully and precisely.
When using file editing tools, prefer editing existing files over rewriting them entirely.
Always read files before editing them.`, time.Now().Format("2006-01-02"))
}

// loadClaudemd reads the CLAUDE.md file from the workspace root (or parent dirs).
func loadClaudemd(workspaceRoot string) string {
	candidates := []string{
		filepath.Join(workspaceRoot, "CLAUDE.md"),
		filepath.Join(workspaceRoot, ".claude", "CLAUDE.md"),
	}
	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err == nil {
			return strings.TrimSpace(string(data))
		}
	}
	return ""
}
