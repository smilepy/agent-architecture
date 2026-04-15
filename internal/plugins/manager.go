package plugins

import (
	"fmt"
	"sync"
)

// Manager manages the lifecycle of claw plugins.
type Manager struct {
	mu      sync.RWMutex
	plugins map[string]*PluginMetadata
}

// NewManager creates an empty plugin manager.
func NewManager() *Manager {
	return &Manager{plugins: make(map[string]*PluginMetadata)}
}

// Register adds a plugin to the manager.
func (m *Manager) Register(meta *PluginMetadata) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.plugins[meta.Name]; exists {
		return fmt.Errorf("plugin already registered: %s", meta.Name)
	}
	m.plugins[meta.Name] = meta
	return nil
}

// Enable enables a registered plugin.
func (m *Manager) Enable(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.plugins[name]
	if !ok {
		return fmt.Errorf("plugin not found: %s", name)
	}
	p.Enabled = true
	return nil
}

// Disable disables a registered plugin.
func (m *Manager) Disable(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.plugins[name]
	if !ok {
		return fmt.Errorf("plugin not found: %s", name)
	}
	p.Enabled = false
	return nil
}

// Get returns a plugin by name.
func (m *Manager) Get(name string) (*PluginMetadata, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.plugins[name]
	return p, ok
}

// List returns all registered plugins.
func (m *Manager) List() []*PluginMetadata {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*PluginMetadata, 0, len(m.plugins))
	for _, p := range m.plugins {
		out = append(out, p)
	}
	return out
}

// ListEnabled returns only enabled plugins.
func (m *Manager) ListEnabled() []*PluginMetadata {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*PluginMetadata
	for _, p := range m.plugins {
		if p.Enabled {
			out = append(out, p)
		}
	}
	return out
}
