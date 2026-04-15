package runtime

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
)

// StdioMCPClient implements the MCP protocol over a subprocess's stdin/stdout.
type StdioMCPClient struct {
	cfg     MCPServerConfig
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  *bufio.Scanner
	mu      sync.Mutex
	nextID  atomic.Int64
	timeout time.Duration
}

// NewStdioMCPClient creates an MCP client for the given server config.
func NewStdioMCPClient(cfg MCPServerConfig) *StdioMCPClient {
	return &StdioMCPClient{
		cfg:     cfg,
		timeout: 60 * time.Second,
	}
}

type jsonRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type jsonRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonRPCError   `json:"error,omitempty"`
}

type jsonRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Connect starts the subprocess and performs the MCP handshake.
func (c *StdioMCPClient) Connect(ctx context.Context) error {
	args := append([]string{c.cfg.Command}, c.cfg.Args...)
	c.cmd = exec.CommandContext(ctx, args[0], args[1:]...)

	for k, v := range c.cfg.Env {
		c.cmd.Env = append(c.cmd.Env, k+"="+v)
	}

	stdin, err := c.cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := c.cmd.StdoutPipe()
	if err != nil {
		return err
	}

	c.stdin = stdin
	c.stdout = bufio.NewScanner(stdout)
	c.stdout.Buffer(make([]byte, 1024*1024), 1024*1024)

	if err := c.cmd.Start(); err != nil {
		return fmt.Errorf("start MCP server %q: %w", c.cfg.Name, err)
	}

	// MCP initialize handshake
	_, err = c.callRPC(ctx, "initialize", map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]interface{}{},
		"clientInfo": map[string]interface{}{
			"name":    "claw-agent",
			"version": "1.0.0",
		},
	})
	if err != nil {
		return fmt.Errorf("MCP initialize: %w", err)
	}

	// Send initialized notification (no response expected)
	notif := jsonRPCRequest{
		JSONRPC: "2.0",
		Method:  "notifications/initialized",
	}
	data, _ := json.Marshal(notif)
	_, _ = fmt.Fprintf(c.stdin, "%s\n", data)

	return nil
}

// DiscoverTools calls tools/list to get available tools.
func (c *StdioMCPClient) DiscoverTools(ctx context.Context) ([]MCPTool, error) {
	result, err := c.callRPC(ctx, "tools/list", nil)
	if err != nil {
		return nil, err
	}

	var resp struct {
		Tools []struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			InputSchema json.RawMessage `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, err
	}

	tools := make([]MCPTool, 0, len(resp.Tools))
	for _, t := range resp.Tools {
		tools = append(tools, MCPTool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
			ServerName:  c.cfg.Name,
		})
	}
	return tools, nil
}

// CallTool invokes a tool on the MCP server.
func (c *StdioMCPClient) CallTool(ctx context.Context, name string, input []byte) ([]byte, error) {
	var params interface{}
	if err := json.Unmarshal(input, &params); err != nil {
		params = map[string]interface{}{}
	}
	return c.callRPC(ctx, "tools/call", map[string]interface{}{
		"name":      name,
		"arguments": params,
	})
}

// Shutdown gracefully stops the MCP server process.
func (c *StdioMCPClient) Shutdown(_ context.Context) error {
	if c.stdin != nil {
		c.stdin.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		return c.cmd.Process.Kill()
	}
	return nil
}

func (c *StdioMCPClient) callRPC(ctx context.Context, method string, params interface{}) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := c.nextID.Add(1)
	req := jsonRPCRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	tctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	_ = tctx

	if _, err := fmt.Fprintf(c.stdin, "%s\n", data); err != nil {
		return nil, fmt.Errorf("write RPC: %w", err)
	}

	if !c.stdout.Scan() {
		return nil, fmt.Errorf("MCP server closed connection")
	}

	var resp jsonRPCResponse
	if err := json.Unmarshal(c.stdout.Bytes(), &resp); err != nil {
		return nil, fmt.Errorf("parse RPC response: %w", err)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("RPC error %d: %s", resp.Error.Code, resp.Error.Message)
	}

	return resp.Result, nil
}
