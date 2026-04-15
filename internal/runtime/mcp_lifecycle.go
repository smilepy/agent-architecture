package runtime

import (
	"context"
	"fmt"
	"sync"
)

// MCPServerManager manages the lifecycle of multiple MCP servers.
type MCPServerManager interface {
	StartAll(ctx context.Context) error
	GetClient(serverName string) (*StdioMCPClient, bool)
	DiscoverAllTools(ctx context.Context) ([]MCPTool, error)
	StopAll(ctx context.Context) error
}

// DefaultMCPServerManager implements MCPServerManager.
type DefaultMCPServerManager struct {
	configs []MCPServerConfig
	clients map[string]*StdioMCPClient
	mu      sync.RWMutex
}

// NewMCPServerManager creates a manager for the given server configs.
func NewMCPServerManager(configs []MCPServerConfig) *DefaultMCPServerManager {
	return &DefaultMCPServerManager{
		configs: configs,
		clients: make(map[string]*StdioMCPClient),
	}
}

// StartAll connects to all configured MCP servers.
func (m *DefaultMCPServerManager) StartAll(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, cfg := range m.configs {
		client := NewStdioMCPClient(cfg)
		if err := client.Connect(ctx); err != nil {
			return fmt.Errorf("start MCP server %q: %w", cfg.Name, err)
		}
		m.clients[cfg.Name] = client
	}
	return nil
}

// GetClient returns the client for a named server.
func (m *DefaultMCPServerManager) GetClient(serverName string) (*StdioMCPClient, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.clients[serverName]
	return c, ok
}

// DiscoverAllTools discovers tools from all connected servers.
func (m *DefaultMCPServerManager) DiscoverAllTools(ctx context.Context) ([]MCPTool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var all []MCPTool
	for _, client := range m.clients {
		tools, err := client.DiscoverTools(ctx)
		if err != nil {
			continue // skip servers that fail discovery
		}
		all = append(all, tools...)
	}
	return all, nil
}

// StopAll shuts down all MCP server processes.
func (m *DefaultMCPServerManager) StopAll(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, client := range m.clients {
		_ = client.Shutdown(ctx)
	}
	m.clients = make(map[string]*StdioMCPClient)
	return nil
}
