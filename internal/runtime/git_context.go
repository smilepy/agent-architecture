package runtime

import (
	"os/exec"
	"strings"
)

// GitContext holds git repository information for the workspace.
type GitContext struct {
	Branch     string
	CommitHash string
	IsGitRepo  bool
}

// GetGitContext retrieves the git context for the given directory.
func GetGitContext(dir string) GitContext {
	ctx := GitContext{}

	// Check if it's a git repo
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree")
	if err := cmd.Run(); err != nil {
		return ctx
	}
	ctx.IsGitRepo = true

	// Get branch
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err == nil {
		ctx.Branch = strings.TrimSpace(string(out))
	}

	// Get commit hash
	out, err = exec.Command("git", "-C", dir, "rev-parse", "--short", "HEAD").Output()
	if err == nil {
		ctx.CommitHash = strings.TrimSpace(string(out))
	}

	return ctx
}
