package plugins

// Loader loads tool definitions from plugins.
// Currently a stub; future versions will support dynamic .so or WASM plugins.
type Loader struct {
	manager *Manager
}

// NewLoader creates a Loader backed by the given Manager.
func NewLoader(m *Manager) *Loader {
	return &Loader{manager: m}
}

// ToolNames returns the names of all tools provided by enabled plugins.
func (l *Loader) ToolNames() []string {
	var names []string
	for _, p := range l.manager.ListEnabled() {
		names = append(names, p.Tools...)
	}
	return names
}
