package runtime

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RuntimeConfig holds all agent configuration.
type RuntimeConfig struct {
	Model                              string               `json:"model"`
	SessionStorage                     SessionStorageConfig `json:"session_storage"`
	Permission                         PermissionConfig     `json:"permission"`
	Feature                            RuntimeFeatureConfig `json:"feature"`
	MCPServers                         []MCPServerConfig    `json:"mcpServers"`
	Hooks                              map[string][]HookConfig `json:"hooks"`
	AutoCompactionInputTokensThreshold uint32               `json:"autoCompactionInputTokensThreshold"`
}

// SessionStorageConfig configures the session storage backend.
type SessionStorageConfig struct {
	Backend   string `json:"backend"`    // "file" | "redis"
	Directory string `json:"directory"`  // for file backend
	RedisAddr string `json:"redis_addr"` // for redis backend
	KeyPrefix string `json:"key_prefix"` // for redis backend
	TTL       string `json:"ttl"`        // session TTL (e.g. "24h")
}

// PermissionConfig configures the permission enforcement mode.
type PermissionConfig struct {
	Mode           string   `json:"mode"`
	AllowedTools   []string `json:"allowed_tools"`
	DeniedTools    []string `json:"denied_tools"`
	TrustedPaths   []string `json:"trusted_paths"`
}

// RuntimeFeatureConfig holds feature flag settings.
type RuntimeFeatureConfig struct {
	MaxIterations  int    `json:"maxIterations"`
	MaxOutputBytes int    `json:"maxOutputBytes"`
	BashTimeout    string `json:"bashTimeout"`
}

// HookConfig describes a single lifecycle hook command.
type HookConfig struct {
	Command    string   `json:"command"`
	Args       []string `json:"args"`
	ToolFilter []string `json:"tool_filter"`
}

// DefaultConfig returns a configuration with sensible defaults.
func DefaultConfig() *RuntimeConfig {
	return &RuntimeConfig{
		Model: defaultModel,
		SessionStorage: SessionStorageConfig{
			Backend:   "file",
			Directory: "~/.claw/sessions",
		},
		Permission: PermissionConfig{
			Mode: "default",
		},
		Feature: RuntimeFeatureConfig{
			MaxIterations:  50,
			MaxOutputBytes: 16384,
			BashTimeout:    "120s",
		},
		Hooks: make(map[string][]HookConfig),
	}
}

// ConfigLoader loads RuntimeConfig from disk and environment variables.
type ConfigLoader struct {
	WorkspaceRoot string
}

// Load searches for .claw/settings.json from workspaceRoot up to home dir.
func (l *ConfigLoader) Load() (*RuntimeConfig, error) {
	cfg := DefaultConfig()

	// Walk up from workspaceRoot to home dir looking for .claw/settings.json
	home, _ := os.UserHomeDir()
	dir := l.WorkspaceRoot
	for {
		candidate := filepath.Join(dir, ".claw", "settings.json")
		if data, err := os.ReadFile(candidate); err == nil {
			if err := json.Unmarshal(data, cfg); err != nil {
				return nil, err
			}
			break
		}
		if dir == home || dir == filepath.Dir(dir) {
			break
		}
		dir = filepath.Dir(dir)
	}

	// Environment variable overrides
	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		// stored separately, not in config
	}
	if model := os.Getenv("CLAW_MODEL"); model != "" {
		cfg.Model = model
	}
	if redisAddr := os.Getenv("REDIS_ADDR"); redisAddr != "" {
		cfg.SessionStorage.Backend = "redis"
		cfg.SessionStorage.RedisAddr = redisAddr
	}
	if maxIter := os.Getenv("CLAW_MAX_ITERATIONS"); maxIter != "" {
		// parse and set
	}

	return cfg, nil
}

// BashTimeoutDuration parses the BashTimeout string to time.Duration.
func (cfg *RuntimeConfig) BashTimeoutDuration() time.Duration {
	d, err := time.ParseDuration(cfg.Feature.BashTimeout)
	if err != nil {
		return 120 * time.Second
	}
	return d
}

// expandTilde replaces a leading ~ with the user's home directory.
func expandTilde(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}

// NewConfigLoader creates a ConfigLoader rooted at workspaceRoot.
func NewConfigLoader(workspaceRoot string) *ConfigLoader {
	return &ConfigLoader{WorkspaceRoot: workspaceRoot}
}

// NewSessionStoreFromConfig constructs a SessionStore based on the config backend setting.
func NewSessionStoreFromConfig(cfg *RuntimeConfig) (SessionStore, error) {
	switch cfg.SessionStorage.Backend {
	case "redis":
		addr := cfg.SessionStorage.RedisAddr
		if addr == "" {
			addr = "localhost:6379"
		}
		prefix := cfg.SessionStorage.KeyPrefix
		if prefix == "" {
			prefix = "claw"
		}
		var ttl time.Duration
		if cfg.SessionStorage.TTL != "" {
			var err error
			ttl, err = time.ParseDuration(cfg.SessionStorage.TTL)
			if err != nil {
				ttl = 24 * time.Hour
			}
		} else {
			ttl = 24 * time.Hour
		}
		return NewRedisSessionStore(addr, prefix, ttl), nil
	default: // "file" or empty
		dir := cfg.SessionStorage.Directory
		if dir == "" {
			dir = "~/.claw/sessions"
		}
		dir = expandTilde(dir)
		return NewFileSessionStore(dir)
	}
}

// mustLoad is a convenience that panics on config load failure.
// Use only in tests or main() where a fatal failure is acceptable.
func mustLoad(workspaceRoot string) *RuntimeConfig {
	cfg, err := NewConfigLoader(workspaceRoot).Load()
	if err != nil {
		panic(fmt.Sprintf("config load: %v", err))
	}
	return cfg
}
