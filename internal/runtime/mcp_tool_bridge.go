package runtime

import (
	"context"
	"encoding/json"

	"github.com/smilepy/agent-architecture/internal/tools"
)

// mcpBridgeTool wraps an MCPTool as a tools.Tool so it can be registered
// in the DefaultExecutor alongside built-in tools.
type mcpBridgeTool struct {
	mcpTool MCPTool
	client  *StdioMCPClient
}

func (b *mcpBridgeTool) Spec() tools.ToolSpec {
	return tools.ToolSpec{
		Name:        b.mcpTool.ServerName + "__" + b.mcpTool.Name,
		Description: "[MCP:" + b.mcpTool.ServerName + "] " + b.mcpTool.Description,
		InputSchema: json.RawMessage(b.mcpTool.InputSchema),
	}
}

func (b *mcpBridgeTool) Execute(ctx context.Context, input json.RawMessage) (tools.ToolResult, error) {
	result, err := b.client.CallTool(ctx, b.mcpTool.Name, input)
	if err != nil {
		return tools.ToolResult{IsError: true, Content: err.Error()}, nil
	}
	return tools.ToolResult{Content: string(result)}, nil
}

// RegisterMCPTools discovers tools from all MCP servers and registers them
// with the given ToolExecutor.
func RegisterMCPTools(ctx context.Context, manager MCPServerManager, executor tools.ToolExecutor) error {
	mcpTools, err := manager.DiscoverAllTools(ctx)
	if err != nil {
		return err
	}

	for _, t := range mcpTools {
		client, ok := manager.(*DefaultMCPServerManager).GetClient(t.ServerName)
		if !ok {
			continue
		}
		executor.RegisterTool(&mcpBridgeTool{
			mcpTool: t,
			client:  client,
		})
	}
	return nil
}
