package runtime

import (
	"regexp"
	"strings"
)

// BashValidationResult is the result of validating a bash command.
type BashValidationResult struct {
	Allowed bool
	Reason  string
}

var (
	// Patterns for commands that are commonly dangerous
	forkBombPattern = regexp.MustCompile(`:\(\)\s*\{`)
	rmRfRootPattern = regexp.MustCompile(`rm\s+(-[a-zA-Z]*f[a-zA-Z]*\s+/?|[^-]*\s+-[a-zA-Z]*f[a-zA-Z]*\s+/?)`)
)

// ValidateBashCommand performs basic safety validation of a bash command.
func ValidateBashCommand(command string) BashValidationResult {
	// Check for fork bomb
	if forkBombPattern.MatchString(command) {
		return BashValidationResult{Allowed: false, Reason: "potential fork bomb detected"}
	}

	// Check for rm -rf /
	if rmRfRootPattern.MatchString(command) && strings.Contains(command, " /") {
		return BashValidationResult{Allowed: false, Reason: "destructive rm command on root"}
	}

	return BashValidationResult{Allowed: true}
}
