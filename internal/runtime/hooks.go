package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// HookPhase enumerates the lifecycle points where hooks are triggered.
type HookPhase string

const (
	HookPreToolCall  HookPhase = "pre_tool_call"
	HookPostToolCall HookPhase = "post_tool_call"
	HookPrePrompt    HookPhase = "pre_prompt"
	HookPostResponse HookPhase = "post_response"
)

// HookEvent is the payload delivered to hook scripts via stdin.
type HookEvent struct {
	Phase     HookPhase       `json:"phase"`
	ToolName  string          `json:"tool_name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
	SessionID string          `json:"session_id"`
}

// HookOutcome is the structured response from a hook script.
type HookOutcome struct {
	Approved bool    `json:"approved"`
	Reason   string  `json:"reason,omitempty"`
	Override *string `json:"override,omitempty"`
}

// HookRunner runs lifecycle hooks for tool calls.
type HookRunner interface {
	RunHook(ctx context.Context, event HookEvent) (HookOutcome, error)
}

// HookInvalidJSONError is raised when a hook emits JSON-like but unparseable stdout.
type HookInvalidJSONError struct {
	Phase         HookPhase
	Tool          string
	Command       string
	StdoutPreview string
	StderrPreview string
}

func (e *HookInvalidJSONError) Error() string {
	return fmt.Sprintf("hook_invalid_json: phase=%s tool=%s command=%q stdout=%q stderr=%q",
		e.Phase, e.Tool, e.Command, e.StdoutPreview, e.StderrPreview)
}

// ProcessHookRunner executes hook scripts as subprocesses.
type ProcessHookRunner struct {
	hooks map[string][]HookConfig
}

// NewProcessHookRunner constructs a runner from the config hook map.
func NewProcessHookRunner(hooks map[string][]HookConfig) *ProcessHookRunner {
	return &ProcessHookRunner{hooks: hooks}
}

// RunHook executes all hooks registered for the event phase.
func (r *ProcessHookRunner) RunHook(ctx context.Context, event HookEvent) (HookOutcome, error) {
	configs := r.hooks[string(event.Phase)]
	if len(configs) == 0 {
		return HookOutcome{Approved: true}, nil
	}

	eventJSON, err := json.Marshal(event)
	if err != nil {
		return HookOutcome{Approved: true}, nil
	}

	combined := HookOutcome{Approved: true}
	for _, cfg := range configs {
		if len(cfg.ToolFilter) > 0 && !containsString(cfg.ToolFilter, event.ToolName) {
			continue
		}
		outcome, err := r.runSingleHook(ctx, cfg, eventJSON, event)
		if err != nil {
			if event.Phase == HookPreToolCall {
				return HookOutcome{Approved: false, Reason: err.Error()}, nil
			}
			continue
		}
		if !outcome.Approved {
			return outcome, nil
		}
		if outcome.Override != nil {
			combined.Override = outcome.Override
		}
	}
	return combined, nil
}

func (r *ProcessHookRunner) runSingleHook(ctx context.Context, cfg HookConfig, eventJSON []byte, event HookEvent) (HookOutcome, error) {
	hctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	args := append([]string{cfg.Command}, cfg.Args...)
	cmd := exec.CommandContext(hctx, args[0], args[1:]...)
	cmd.Stdin = bytes.NewReader(eventJSON)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return HookOutcome{}, fmt.Errorf("hook %q failed: %w", cfg.Command, err)
	}

	out := strings.TrimSpace(stdout.String())
	if out == "" {
		return HookOutcome{Approved: true}, nil
	}

	if strings.HasPrefix(out, "{") || strings.HasPrefix(out, "[") {
		var outcome HookOutcome
		if err := json.Unmarshal([]byte(out), &outcome); err != nil {
			return HookOutcome{}, &HookInvalidJSONError{
				Phase:         event.Phase,
				Tool:          event.ToolName,
				Command:       cfg.Command,
				StdoutPreview: truncateStr(out, 256),
				StderrPreview: truncateStr(stderr.String(), 256),
			}
		}
		return outcome, nil
	}

	return HookOutcome{Approved: true, Reason: out}, nil
}

// NopHookRunner is a no-op implementation used when no hooks are configured.
type NopHookRunner struct{}

func (NopHookRunner) RunHook(_ context.Context, _ HookEvent) (HookOutcome, error) {
	return HookOutcome{Approved: true}, nil
}

func containsString(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

func truncateStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
