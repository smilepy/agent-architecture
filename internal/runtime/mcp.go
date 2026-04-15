package runtime

// MCPServerConfig describes an MCP server to be connected.
type MCPServerConfig struct {
	Name    string            `json:"name"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

// MCPTool is a tool discovered from an MCP server.
type MCPTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema []byte          `json:"input_schema"`
	ServerName  string          `json:"server_name"`
}

// MCPClient is the interface for communicating with an MCP server.
type MCPClient interface {
	Connect(ctx interface{ Done() <-chan struct{} }) error
	DiscoverTools(ctx interface{ Done() <-chan struct{} }) ([]MCPTool, error)
	CallTool(ctx interface{ Done() <-chan struct{} }, name string, input []byte) ([]byte, error)
	Shutdown(ctx interface{ Done() <-chan struct{} }) error
}
