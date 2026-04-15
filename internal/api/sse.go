package api

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"strings"
)

// SSEEventType enumerates SSE event types emitted by the Anthropic API.
type SSEEventType string

const (
	SSEMessageStart      SSEEventType = "message_start"
	SSEContentBlockStart SSEEventType = "content_block_start"
	SSEContentBlockDelta SSEEventType = "content_block_delta"
	SSEContentBlockStop  SSEEventType = "content_block_stop"
	SSEMessageDelta      SSEEventType = "message_delta"
	SSEMessageStop       SSEEventType = "message_stop"
	SSEPing              SSEEventType = "ping"
	SSEError             SSEEventType = "error"
)

// SSEEvent is a parsed server-sent event.
type SSEEvent struct {
	Type SSEEventType
	Data []byte
}

// SSEEventResult wraps an SSEEvent or an error from the parser.
type SSEEventResult struct {
	Event *SSEEvent
	Err   error
}

// ParseSSEStream reads an SSE stream and returns a channel of events.
// The channel is closed when the stream ends or ctx is cancelled.
func ParseSSEStream(ctx context.Context, r io.Reader) <-chan SSEEventResult {
	ch := make(chan SSEEventResult, 64)
	go func() {
		defer close(ch)
		scanner := bufio.NewScanner(r)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB buffer for large tool inputs
		var eventType string
		var dataBuf bytes.Buffer

		for scanner.Scan() {
			select {
			case <-ctx.Done():
				ch <- SSEEventResult{Err: ctx.Err()}
				return
			default:
			}

			line := scanner.Text()
			switch {
			case strings.HasPrefix(line, "event:"):
				eventType = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
				if data == "[DONE]" {
					return
				}
				dataBuf.WriteString(data)
			case line == "":
				if dataBuf.Len() > 0 {
					data := make([]byte, dataBuf.Len())
					copy(data, dataBuf.Bytes())
					ch <- SSEEventResult{Event: &SSEEvent{
						Type: SSEEventType(eventType),
						Data: data,
					}}
					dataBuf.Reset()
					eventType = ""
				}
			}
		}

		if err := scanner.Err(); err != nil {
			ch <- SSEEventResult{Err: err}
		}
	}()
	return ch
}

// ContentBlockDeltaEvent is the JSON payload for content_block_delta SSE events.
type ContentBlockDeltaEvent struct {
	Type  string `json:"type"`
	Index int    `json:"index"`
	Delta struct {
		Type        string `json:"type"`
		Text        string `json:"text,omitempty"`
		PartialJSON string `json:"partial_json,omitempty"`
	} `json:"delta"`
}

// ContentBlockStartEvent is the JSON payload for content_block_start SSE events.
type ContentBlockStartEvent struct {
	Type         string `json:"type"`
	Index        int    `json:"index"`
	ContentBlock struct {
		Type string `json:"type"`
		ID   string `json:"id,omitempty"`
		Name string `json:"name,omitempty"`
	} `json:"content_block"`
}

// MessageStartEvent is the JSON payload for message_start SSE events.
type MessageStartEvent struct {
	Type    string `json:"type"`
	Message struct {
		ID    string   `json:"id"`
		Model string   `json:"model"`
		Usage APIUsage `json:"usage"`
	} `json:"message"`
}

// MessageDeltaEvent is the JSON payload for message_delta SSE events.
type MessageDeltaEvent struct {
	Type  string `json:"type"`
	Delta struct {
		StopReason   string  `json:"stop_reason"`
		StopSequence *string `json:"stop_sequence"`
	} `json:"delta"`
	Usage struct {
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}
