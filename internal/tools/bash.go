package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"time"
)

// MaxBashOutputBytes is the maximum bytes returned from a bash command (16 KiB).
const MaxBashOutputBytes = 16 * 1024

// BashTool executes shell commands.
type BashTool struct {
	timeoutSeconds int
}

// NewBashTool creates a BashTool with the given timeout in seconds.
func NewBashTool(timeoutSeconds int) *BashTool {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 120
	}
	if timeoutSeconds > 600 {
		timeoutSeconds = 600
	}
	return &BashTool{timeoutSeconds: timeoutSeconds}
}

type bashInput struct {
	Command     string `json:"command"`
	Description string `json:"description,omitempty"`
}

func (t *BashTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "Bash",
		Description: "Execute a shell command and return stdout + stderr. Output is truncated at 16KiB.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"command": {"type": "string", "description": "The shell command to execute"},
				"description": {"type": "string", "description": "A brief description of what this command does"}
			},
			"required": ["command"]
		}`),
	}
}

func (t *BashTool) Execute(ctx context.Context, input json.RawMessage) (ToolResult, error) {
	var inp bashInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}
	if inp.Command == "" {
		return ToolResult{IsError: true, Content: "command is required"}, nil
	}

	timeout := time.Duration(t.timeoutSeconds) * time.Second
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", "-c", inp.Command)
	var outBuf, errBuf bytes.Buffer
	limitedOut := io.LimitedReader{R: &outBuf, N: int64(MaxBashOutputBytes)}
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	runErr := cmd.Run()

	_ = limitedOut // suppress lint
	output := outBuf.String()
	if errBuf.Len() > 0 {
		output += errBuf.String()
	}

	truncated := false
	if len(output) > MaxBashOutputBytes {
		output = output[:MaxBashOutputBytes] + fmt.Sprintf("\n[Output truncated: showing first %d bytes]", MaxBashOutputBytes)
		truncated = true
	}

	if runErr != nil && output == "" {
		output = runErr.Error()
	}

	return ToolResult{
		Content:   output,
		IsError:   runErr != nil,
		Truncated: truncated,
	}, nil
}
