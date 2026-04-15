package plugins

// PluginMetadata describes a claw plugin.
type PluginMetadata struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Author      string   `json:"author,omitempty"`
	Tools       []string `json:"tools,omitempty"`    // tool names provided
	Commands    []string `json:"commands,omitempty"` // slash commands provided
	Enabled     bool     `json:"enabled"`
}
