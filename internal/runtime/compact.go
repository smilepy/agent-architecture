package runtime

import (
	"context"
	"fmt"

	"github.com/smilepy/agent-architecture/internal/api"
)

const compactSystemPrompt = `You are a conversation summarizer. Given the conversation history,
produce a concise summary that preserves all important technical context, decisions made,
and the current state of any ongoing tasks. The summary will be used to continue the conversation.
Output only the summary, no preamble.`

// Compact replaces the session message history with an LLM-generated summary.
// This reduces token usage when conversations become very long.
func (r *ConversationRuntime) Compact(ctx context.Context) error {
	if len(r.session.Messages) == 0 {
		return nil
	}

	// Build a summary request with the full message history
	apiMessages := r.buildAPIMessages()
	req := &api.MessageRequest{
		Model:     r.model,
		System:    compactSystemPrompt,
		Messages:  apiMessages,
		MaxTokens: 4096,
	}

	resp, err := r.apiClient.CreateMessageSync(ctx, req)
	if err != nil {
		return fmt.Errorf("compact: %w", err)
	}

	// Extract summary text
	var summary string
	for _, block := range resp.Content {
		if block.Type == "text" {
			summary += block.Text
		}
	}

	// Replace message history with a single user message containing the summary
	r.session.Messages = nil
	r.session.AddUserMessage("[Previous conversation summary]\n" + summary)

	return nil
}

// buildAPIMessages converts session messages to API format (used by compact).
func (r *ConversationRuntime) buildAPIMessages() []api.APIMessage {
	apiMessages := make([]api.APIMessage, 0, len(r.session.Messages))
	for _, m := range r.session.Messages {
		apiMsg := api.APIMessage{Role: string(m.Role)}
		for _, b := range m.Content {
			switch b.Type {
			case ContentTypeText:
				apiMsg.Content = append(apiMsg.Content, api.APIContentBlock{
					Type: "text",
					Text: b.Text,
				})
			case ContentTypeToolUse:
				apiMsg.Content = append(apiMsg.Content, api.APIContentBlock{
					Type:  "tool_use",
					ID:    b.ToolUseID,
					Name:  b.ToolName,
					Input: b.Input,
				})
			case ContentTypeToolResult:
				resultText := ""
				for _, rc := range b.ResultContent {
					if rc.Type == ContentTypeText {
						resultText += rc.Text
					}
				}
				apiMsg.Content = append(apiMsg.Content, api.APIContentBlock{
					Type:      "tool_result",
					ToolUseID: b.ToolResultID,
					Content:   resultText,
					IsError:   b.IsError,
				})
			}
		}
		apiMessages = append(apiMessages, apiMsg)
	}
	return apiMessages
}
