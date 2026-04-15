package runtime

import "strings"

// PermissionMode enumerates the available permission enforcement modes.
type PermissionMode string

const (
	PermModeDefault         PermissionMode = "default"
	PermModeBypass          PermissionMode = "bypass_permissions"
	PermModeAcceptEdits     PermissionMode = "accept_edits"
	PermModeDangerFullAccess PermissionMode = "danger_full_access"
)

// PermissionPolicy enforces tool execution permissions.
type PermissionPolicy struct {
	mode         PermissionMode
	allowedTools map[string]bool
	deniedTools  map[string]bool
	trustedPaths []string
}

// NewPermissionPolicy constructs a policy from configuration.
func NewPermissionPolicy(cfg PermissionConfig) *PermissionPolicy {
	p := &PermissionPolicy{
		mode:         PermissionMode(cfg.Mode),
		allowedTools: make(map[string]bool),
		deniedTools:  make(map[string]bool),
		trustedPaths: cfg.TrustedPaths,
	}
	for _, t := range cfg.AllowedTools {
		p.allowedTools[t] = true
	}
	for _, t := range cfg.DeniedTools {
		p.deniedTools[t] = true
	}
	return p
}

// IsToolAllowed returns (true, "") if the tool is allowed, or (false, reason) if denied.
func (p *PermissionPolicy) IsToolAllowed(toolName string) (bool, string) {
	switch p.mode {
	case PermModeDangerFullAccess, PermModeBypass:
		return true, ""
	}

	// Check deny list first
	if p.deniedTools[toolName] {
		return false, "tool is on the deny list"
	}

	// Check allow list (if non-empty, only listed tools are permitted)
	if len(p.allowedTools) > 0 && !p.allowedTools[toolName] {
		return false, "tool is not on the allow list"
	}

	return true, ""
}

// IsPathTrusted returns true if the given path is within a trusted directory.
func (p *PermissionPolicy) IsPathTrusted(path string) bool {
	if p.mode == PermModeDangerFullAccess || p.mode == PermModeBypass {
		return true
	}
	for _, trusted := range p.trustedPaths {
		if strings.HasPrefix(path, trusted) {
			return true
		}
	}
	return false
}

// Mode returns the current permission mode.
func (p *PermissionPolicy) Mode() PermissionMode {
	return p.mode
}
