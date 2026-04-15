package runtime

import (
	"os/exec"
)

// SandboxCapability describes the sandboxing capability available.
type SandboxCapability string

const (
	SandboxNone   SandboxCapability = "none"
	SandboxUnshare SandboxCapability = "unshare"
)

// DetectSandbox probes the environment for available sandboxing capabilities.
func DetectSandbox() SandboxCapability {
	// Check if unshare(1) is available and functional
	if _, err := exec.LookPath("unshare"); err == nil {
		cmd := exec.Command("unshare", "--user", "true")
		if cmd.Run() == nil {
			return SandboxUnshare
		}
	}
	return SandboxNone
}

// BashSandboxCommand returns the command prefix to sandbox bash execution.
// Returns nil if no sandbox is available.
func BashSandboxCommand(capability SandboxCapability) []string {
	switch capability {
	case SandboxUnshare:
		return []string{"unshare", "--user", "--net", "--"}
	default:
		return nil
	}
}
