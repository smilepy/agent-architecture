// Package runtime implements the core agent loop, session management,
// configuration, permissions, hooks, MCP, and multi-agent lane orchestration.
package runtime

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

// MessageRole is the role of a message in the conversation.
type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
)

// ContentType identifies what kind of content block this is.
type ContentType string

const (
	ContentTypeText       ContentType = "text"
	ContentTypeToolUse    ContentType = "tool_use"
	ContentTypeToolResult ContentType = "tool_result"
)

// ContentBlock is a polymorphic message content block.
type ContentBlock struct {
	Type ContentType `json:"type"`

	// Text block
	Text string `json:"text,omitempty"`

	// Tool use block
	ToolUseID string          `json:"tool_use_id,omitempty"`
	ToolName  string          `json:"tool_name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`

	// Tool result block
	ToolResultID  string         `json:"tool_result_id,omitempty"`
	ResultContent []ContentBlock `json:"result_content,omitempty"`
	IsError       bool           `json:"is_error,omitempty"`
}

// ToolResultBlock is passed back to the session after tool execution.
type ToolResultBlock struct {
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
	IsError   bool   `json:"is_error,omitempty"`
}

// Message is a single turn in the conversation.
type Message struct {
	Role    MessageRole    `json:"role"`
	Content []ContentBlock `json:"content"`
}

// Session holds the full conversation state.
type Session struct {
	ID                string    `json:"id"`
	Model             string    `json:"model"`
	WorkspaceRoot     string    `json:"workspace_root"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	Messages          []Message `json:"messages"`
	TotalInputTokens  int       `json:"total_input_tokens"`
	TotalOutputTokens int       `json:"total_output_tokens"`
}

// NewSession creates a new session with a ULID-based ID.
func NewSession(model, workspaceRoot string) *Session {
	now := time.Now()
	return &Session{
		ID:            ulid.Make().String(),
		Model:         model,
		WorkspaceRoot: workspaceRoot,
		CreatedAt:     now,
		UpdatedAt:     now,
		Messages:      make([]Message, 0),
	}
}

// AddUserMessage appends a plain-text user turn.
func (s *Session) AddUserMessage(text string) {
	s.Messages = append(s.Messages, Message{
		Role: RoleUser,
		Content: []ContentBlock{
			{Type: ContentTypeText, Text: text},
		},
	})
	s.UpdatedAt = time.Now()
}

// AddAssistantMessage appends an assistant turn with arbitrary content blocks.
func (s *Session) AddAssistantMessage(blocks []ContentBlock) {
	s.Messages = append(s.Messages, Message{
		Role:    RoleAssistant,
		Content: blocks,
	})
	s.UpdatedAt = time.Now()
}

// AddToolResults appends a user turn containing tool_result blocks.
func (s *Session) AddToolResults(results []ToolResultBlock) {
	blocks := make([]ContentBlock, 0, len(results))
	for _, r := range results {
		blocks = append(blocks, ContentBlock{
			Type:         ContentTypeToolResult,
			ToolResultID: r.ToolUseID,
			ResultContent: []ContentBlock{
				{Type: ContentTypeText, Text: r.Content},
			},
			IsError: r.IsError,
		})
	}
	s.Messages = append(s.Messages, Message{
		Role:    RoleUser,
		Content: blocks,
	})
	s.UpdatedAt = time.Now()
}

// ExtractToolCalls returns all tool_use blocks from the last assistant message.
func (s *Session) ExtractToolCalls() []ContentBlock {
	for i := len(s.Messages) - 1; i >= 0; i-- {
		if s.Messages[i].Role == RoleAssistant {
			var calls []ContentBlock
			for _, b := range s.Messages[i].Content {
				if b.Type == ContentTypeToolUse {
					calls = append(calls, b)
				}
			}
			return calls
		}
	}
	return nil
}

// ExtractLastText returns the text content of the last assistant message.
func (s *Session) ExtractLastText() string {
	for i := len(s.Messages) - 1; i >= 0; i-- {
		if s.Messages[i].Role == RoleAssistant {
			var sb string
			for _, b := range s.Messages[i].Content {
				if b.Type == ContentTypeText {
					sb += b.Text
				}
			}
			return sb
		}
	}
	return ""
}

// TokenCount returns total input + output tokens for this session.
func (s *Session) TokenCount() int {
	return s.TotalInputTokens + s.TotalOutputTokens
}

// SessionSummary is a lightweight listing item for session lists.
type SessionSummary struct {
	ID        string    `json:"id"`
	Model     string    `json:"model"`
	UpdatedAt time.Time `json:"updated_at"`
	Messages  int       `json:"messages"`
}

// monotonicMillis returns a monotonically-increasing millisecond timestamp.
var (
	monoMu   sync.Mutex
	monoLast int64
)

func monotonicMillis() int64 {
	monoMu.Lock()
	defer monoMu.Unlock()
	now := time.Now().UnixMilli()
	if now <= monoLast {
		monoLast++
		return monoLast
	}
	monoLast = now
	return now
}
