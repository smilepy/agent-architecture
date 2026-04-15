package runtime

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/smilepy/agent-architecture/internal/api"
	"github.com/smilepy/agent-architecture/internal/telemetry"
	"github.com/smilepy/agent-architecture/internal/tools"
)

// ErrMaxIterationsReached is returned when the agent loop exceeds maxIterations.
var ErrMaxIterationsReached = fmt.Errorf("conversation loop exceeded the maximum number of iterations")

// StreamEventType enumerates events emitted during streaming execution.
type StreamEventType string

const (
	StreamEventText          StreamEventType = "text"
	StreamEventToolCallStart StreamEventType = "tool_call_start"
	StreamEventToolCallEnd   StreamEventType = "tool_call_end"
	StreamEventUsage         StreamEventType = "usage"
	StreamEventDone          StreamEventType = "done"
)

// StreamEvent is an event pushed to callers during RunTurnStream.
type StreamEvent struct {
	Type    StreamEventType         `json:"type"`
	Content string                  `json:"content,omitempty"`
	Error   error                   `json:"-"`
	Usage   *telemetry.UsageSummary `json:"usage,omitempty"`
}

// TurnSummary summarises the result of a completed RunTurn call.
type TurnSummary struct {
	SessionID        string  `json:"session_id"`
	Model            string  `json:"model"`
	InputTokens      int     `json:"input_tokens"`
	OutputTokens     int     `json:"output_tokens"`
	CacheReadTokens  int     `json:"cache_read_tokens"`
	EstimatedCostUSD float64 `json:"estimated_cost_usd"`
	ToolCallCount    int     `json:"tool_call_count"`
	Iterations       int     `json:"iterations"`
	FinalText        string  `json:"final_text"`
	AutoCompacted    bool    `json:"auto_compacted,omitempty"`
	StopReason       string  `json:"stop_reason"`
}

// Options bundles the dependencies for constructing a ConversationRuntime.
type Options struct {
	APIClient     api.ApiClient
	ToolExecutor  tools.ToolExecutor
	SessionStore  SessionStore
	Config        *RuntimeConfig
	WorkspaceRoot string
	Session       *Session // optional: resume existing session
}

// ConversationRuntime is the core agent orchestrator.
type ConversationRuntime struct {
	session       *Session
	apiClient     api.ApiClient
	toolExecutor  tools.ToolExecutor
	policy        *PermissionPolicy
	hookRunner    HookRunner
	sessionStore  SessionStore
	systemPrompts []string
	usageTracker  *telemetry.UsageTracker
	model         string
	workspaceRoot string
	maxIterations int
	autoCompactionInputTokensThreshold uint32
}

// NewConversationRuntime constructs a runtime from the provided options.
func NewConversationRuntime(opts Options) *ConversationRuntime {
	cfg := opts.Config
	if cfg == nil {
		cfg = DefaultConfig()
	}
	model := cfg.Model
	if model == "" {
		model = defaultModel
	}
	if opts.APIClient != nil {
		model = opts.APIClient.ResolveModel(model)
	}

	policy := NewPermissionPolicy(cfg.Permission)
	hookRunner := NewProcessHookRunner(cfg.Hooks)

	var session *Session
	if opts.Session != nil {
		session = opts.Session
	} else {
		session = NewSession(model, opts.WorkspaceRoot)
	}

	tracker := telemetry.NewUsageTracker(session.ID, model)

	rt := &ConversationRuntime{
		session:       session,
		apiClient:     opts.APIClient,
		toolExecutor:  opts.ToolExecutor,
		policy:        policy,
		hookRunner:    hookRunner,
		sessionStore:  opts.SessionStore,
		model:         model,
		workspaceRoot: opts.WorkspaceRoot,
		maxIterations: cfg.Feature.MaxIterations,
		autoCompactionInputTokensThreshold: cfg.AutoCompactionInputTokensThreshold,
		usageTracker:  tracker,
	}
	return rt
}

// SetSystemPrompts sets the system prompt segments (joined in order).
func (r *ConversationRuntime) SetSystemPrompts(prompts ...string) {
	r.systemPrompts = prompts
}

// Session returns the current session.
func (r *ConversationRuntime) Session() *Session {
	return r.session
}

// SessionID returns the current session ID.
func (r *ConversationRuntime) SessionID() string {
	return r.session.ID
}

// RunTurn executes a full agent turn for the given prompt.
func (r *ConversationRuntime) RunTurn(ctx context.Context, prompt string) (*TurnSummary, error) {
	r.session.AddUserMessage(prompt)

	summary := &TurnSummary{
		SessionID: r.session.ID,
		Model:     r.model,
	}

	for iteration := 0; ; iteration++ {
		if r.maxIterations > 0 && iteration >= r.maxIterations {
			return summary, ErrMaxIterationsReached
		}

		if r.shouldAutoCompact() {
			if err := r.Compact(ctx); err != nil {
				return nil, fmt.Errorf("auto-compact: %w", err)
			}
			summary.AutoCompacted = true
		}

		req := r.buildRequest()
		stream, err := r.apiClient.CreateMessage(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("API request (iteration %d): %w", iteration, err)
		}

		assistantBlocks, usage, stopReason, err := parseStream(ctx, stream)
		stream.Close()
		if err != nil {
			return nil, fmt.Errorf("parse stream (iteration %d): %w", iteration, err)
		}

		r.usageTracker.RecordUsage(usage.InputTokens, usage.OutputTokens, usage.CacheReadInputTokens)
		summary.InputTokens += usage.InputTokens
		summary.OutputTokens += usage.OutputTokens
		summary.CacheReadTokens += usage.CacheReadInputTokens

		r.session.AddAssistantMessage(assistantBlocks)
		r.session.TotalInputTokens += usage.InputTokens
		r.session.TotalOutputTokens += usage.OutputTokens

		toolCalls := filterToolCalls(assistantBlocks)

		if len(toolCalls) == 0 || stopReason == "end_turn" {
			summary.FinalText = extractText(assistantBlocks)
			summary.StopReason = stopReason
			summary.Iterations = iteration + 1
			break
		}

		toolResults, err := r.executeToolCalls(ctx, toolCalls)
		if err != nil {
			return nil, fmt.Errorf("execute tools (iteration %d): %w", iteration, err)
		}
		summary.ToolCallCount += len(toolCalls)

		r.session.AddToolResults(toolResults)

		if r.sessionStore != nil {
			_ = r.sessionStore.Save(ctx, r.session)
		}
	}

	if r.sessionStore != nil {
		if err := r.sessionStore.Save(ctx, r.session); err != nil {
			return summary, fmt.Errorf("save session: %w", err)
		}
	}

	usageSummary := r.usageTracker.Summary()
	summary.EstimatedCostUSD = usageSummary.EstimatedCostUSD

	return summary, nil
}

// RunTurnStream executes a turn and streams events over a channel.
func (r *ConversationRuntime) RunTurnStream(ctx context.Context, prompt string) (<-chan StreamEvent, error) {
	ch := make(chan StreamEvent, 32)
	go func() {
		defer close(ch)
		r.session.AddUserMessage(prompt)

		for iteration := 0; ; iteration++ {
			if r.maxIterations > 0 && iteration >= r.maxIterations {
				ch <- StreamEvent{Error: ErrMaxIterationsReached}
				return
			}
			if r.shouldAutoCompact() {
				_ = r.Compact(ctx)
			}

			req := r.buildRequest()
			stream, err := r.apiClient.CreateMessage(ctx, req)
			if err != nil {
				ch <- StreamEvent{Error: err}
				return
			}

			assistantBlocks, usage, stopReason, err := parseStream(ctx, stream)
			stream.Close()
			if err != nil {
				ch <- StreamEvent{Error: err}
				return
			}

			r.usageTracker.RecordUsage(usage.InputTokens, usage.OutputTokens, usage.CacheReadInputTokens)
			r.session.AddAssistantMessage(assistantBlocks)
			r.session.TotalInputTokens += usage.InputTokens
			r.session.TotalOutputTokens += usage.OutputTokens

			text := extractText(assistantBlocks)
			if text != "" {
				ch <- StreamEvent{Type: StreamEventText, Content: text}
			}

			toolCalls := filterToolCalls(assistantBlocks)
			if len(toolCalls) == 0 || stopReason == "end_turn" {
				ch <- StreamEvent{Type: StreamEventDone}
				break
			}

			toolResults, err := r.executeToolCalls(ctx, toolCalls)
			if err != nil {
				ch <- StreamEvent{Error: err}
				return
			}
			r.session.AddToolResults(toolResults)
			if r.sessionStore != nil {
				_ = r.sessionStore.Save(ctx, r.session)
			}
		}
		if r.sessionStore != nil {
			_ = r.sessionStore.Save(ctx, r.session)
		}
	}()
	return ch, nil
}

// buildRequest constructs the API request from current session state.
func (r *ConversationRuntime) buildRequest() *api.MessageRequest {
	apiMessages := r.buildAPIMessages()

	var apiTools []api.APITool
	if r.toolExecutor != nil {
		for _, spec := range r.toolExecutor.ListTools() {
			apiTools = append(apiTools, api.APITool{
				Name:        spec.Name,
				Description: spec.Description,
				InputSchema: spec.InputSchema,
			})
		}
	}

	maxTokens := 8192
	if r.session != nil && len(r.session.Messages) == 0 {
		maxTokens = 4096
	}

	return &api.MessageRequest{
		Model:     r.model,
		System:    strings.Join(r.systemPrompts, "\n\n"),
		Messages:  apiMessages,
		Tools:     apiTools,
		MaxTokens: maxTokens,
		Stream:    true,
	}
}

// executeToolCalls runs each tool call through hooks, permission checks, and executor.
func (r *ConversationRuntime) executeToolCalls(ctx context.Context, calls []ContentBlock) ([]ToolResultBlock, error) {
	results := make([]ToolResultBlock, 0, len(calls))
	for _, call := range calls {
		preOutcome, err := r.hookRunner.RunHook(ctx, HookEvent{
			Phase:     HookPreToolCall,
			ToolName:  call.ToolName,
			Input:     call.Input,
			SessionID: r.session.ID,
		})
		if err != nil || !preOutcome.Approved {
			reason := "hook blocked"
			if err != nil {
				reason = err.Error()
			} else {
				reason = preOutcome.Reason
			}
			results = append(results, ToolResultBlock{
				ToolUseID: call.ToolUseID,
				Content:   "Tool call blocked: " + reason,
				IsError:   true,
			})
			continue
		}

		allowed, reason := r.policy.IsToolAllowed(call.ToolName)
		if !allowed {
			results = append(results, ToolResultBlock{
				ToolUseID: call.ToolUseID,
				Content:   "Permission denied: " + reason,
				IsError:   true,
			})
			continue
		}

		var toolResult tools.ToolResult
		if r.toolExecutor != nil {
			toolResult, err = r.toolExecutor.Execute(ctx, tools.ToolCall{
				ID:    call.ToolUseID,
				Name:  call.ToolName,
				Input: call.Input,
			})
		} else {
			toolResult = tools.ToolResult{Content: "no tool executor configured", IsError: true}
		}
		if err != nil {
			toolResult = tools.ToolResult{Content: err.Error(), IsError: true}
		}

		postOutcome, _ := r.hookRunner.RunHook(ctx, HookEvent{
			Phase:     HookPostToolCall,
			ToolName:  call.ToolName,
			Input:     call.Input,
			Result:    json.RawMessage(`"` + toolResult.Content + `"`),
			SessionID: r.session.ID,
		})
		if postOutcome.Override != nil {
			toolResult.Content = *postOutcome.Override
		}

		results = append(results, ToolResultBlock{
			ToolUseID: call.ToolUseID,
			Content:   toolResult.Content,
			IsError:   toolResult.IsError,
		})
	}
	return results, nil
}

// shouldAutoCompact returns true when the session token count exceeds the threshold.
func (r *ConversationRuntime) shouldAutoCompact() bool {
	if r.autoCompactionInputTokensThreshold == 0 {
		return false
	}
	return uint32(r.session.TotalInputTokens) >= r.autoCompactionInputTokensThreshold
}

// filterToolCalls returns all tool_use blocks from a slice of content blocks.
func filterToolCalls(blocks []ContentBlock) []ContentBlock {
	var calls []ContentBlock
	for _, b := range blocks {
		if b.Type == ContentTypeToolUse {
			calls = append(calls, b)
		}
	}
	return calls
}

// extractText concatenates all text blocks.
func extractText(blocks []ContentBlock) string {
	var sb strings.Builder
	for _, b := range blocks {
		if b.Type == ContentTypeText {
			sb.WriteString(b.Text)
		}
	}
	return sb.String()
}

// toolUseState accumulates partial tool_use input JSON chunks.
type toolUseState struct {
	id    string
	name  string
	input *strings.Builder
}

// parseStream is the core SSE response parser.
func parseStream(ctx context.Context, r interface{ Read([]byte) (int, error) }) ([]ContentBlock, api.APIUsage, string, error) {
	events := api.ParseSSEStream(ctx, r.(interface {
		Read([]byte) (int, error)
	}))

	var (
		blocks     []ContentBlock
		usage      api.APIUsage
		stopReason = "end_turn"
	)

	textByIndex := make(map[int]*strings.Builder)
	toolByIndex := make(map[int]*toolUseState)

	for result := range events {
		if result.Err != nil {
			return blocks, usage, stopReason, result.Err
		}
		ev := result.Event
		if ev == nil {
			continue
		}

		switch ev.Type {
		case api.SSEMessageStart:
			var start api.MessageStartEvent
			if err := json.Unmarshal(ev.Data, &start); err == nil {
				usage.InputTokens = start.Message.Usage.InputTokens
				usage.CacheReadInputTokens = start.Message.Usage.CacheReadInputTokens
			}

		case api.SSEContentBlockStart:
			var start api.ContentBlockStartEvent
			if err := json.Unmarshal(ev.Data, &start); err == nil {
				if start.ContentBlock.Type == "text" {
					textByIndex[start.Index] = &strings.Builder{}
				} else if start.ContentBlock.Type == "tool_use" {
					toolByIndex[start.Index] = &toolUseState{
						id:    start.ContentBlock.ID,
						name:  start.ContentBlock.Name,
						input: &strings.Builder{},
					}
				}
			}

		case api.SSEContentBlockDelta:
			var delta api.ContentBlockDeltaEvent
			if err := json.Unmarshal(ev.Data, &delta); err == nil {
				if delta.Delta.Type == "text_delta" {
					if sb, ok := textByIndex[delta.Index]; ok {
						sb.WriteString(delta.Delta.Text)
					}
				} else if delta.Delta.Type == "input_json_delta" {
					if tu, ok := toolByIndex[delta.Index]; ok {
						tu.input.WriteString(delta.Delta.PartialJSON)
					}
				}
			}

		case api.SSEContentBlockStop:
			// Find which index stopped
			var stopData struct {
				Index int `json:"index"`
			}
			if err := json.Unmarshal(ev.Data, &stopData); err == nil {
				idx := stopData.Index
				if sb, ok := textByIndex[idx]; ok {
					if sb.Len() > 0 {
						blocks = append(blocks, ContentBlock{
							Type: ContentTypeText,
							Text: sb.String(),
						})
					}
					delete(textByIndex, idx)
				}
				if tu, ok := toolByIndex[idx]; ok {
					blocks = append(blocks, ContentBlock{
						Type:      ContentTypeToolUse,
						ToolUseID: tu.id,
						ToolName:  tu.name,
						Input:     json.RawMessage(tu.input.String()),
					})
					delete(toolByIndex, idx)
				}
			}

		case api.SSEMessageDelta:
			var delta api.MessageDeltaEvent
			if err := json.Unmarshal(ev.Data, &delta); err == nil {
				if delta.Delta.StopReason != "" {
					stopReason = delta.Delta.StopReason
				}
				usage.OutputTokens = delta.Usage.OutputTokens
			}

		case api.SSEMessageStop:
			return blocks, usage, stopReason, nil
		}
	}
	return blocks, usage, stopReason, nil
}
