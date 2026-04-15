package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// OpenAICompatClient implements ApiClient for OpenAI-compatible APIs.
// Translates Anthropic-format requests to OpenAI format and vice versa.
type OpenAICompatClient struct {
	apiKey  string
	baseURL string
	model   string
	http    *http.Client
}

// NewOpenAICompatClient creates a client for OpenAI-compatible providers.
func NewOpenAICompatClient(apiKey, baseURL, model string) *OpenAICompatClient {
	if apiKey == "" {
		apiKey = os.Getenv("OPENAI_API_KEY")
	}
	if baseURL == "" {
		baseURL = os.Getenv("OPENAI_BASE_URL")
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	return &OpenAICompatClient{
		apiKey:  apiKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		http:    &http.Client{Timeout: 600 * time.Second},
	}
}

// CreateMessage sends a streaming chat completions request.
func (c *OpenAICompatClient) CreateMessage(ctx context.Context, req *MessageRequest) (io.ReadCloser, error) {
	oaiReq := c.toOpenAIRequest(req, true)
	body, err := json.Marshal(oaiReq)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, &ApiError{StatusCode: resp.StatusCode, Message: string(body)}
	}
	return resp.Body, nil
}

// CreateMessageSync sends a non-streaming chat completions request.
func (c *OpenAICompatClient) CreateMessageSync(ctx context.Context, req *MessageRequest) (*MessageResponse, error) {
	oaiReq := c.toOpenAIRequest(req, false)
	body, err := json.Marshal(oaiReq)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &ApiError{StatusCode: resp.StatusCode, Message: string(respBody)}
	}

	var oaiResp openAIResponse
	if err := json.Unmarshal(respBody, &oaiResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return c.toAnthropicResponse(&oaiResp), nil
}

func (c *OpenAICompatClient) Provider() string { return "openai" }
func (c *OpenAICompatClient) ModelAliases() map[string]string {
	return map[string]string{
		"gpt4":  "gpt-4o",
		"gpt4o": "gpt-4o",
	}
}
func (c *OpenAICompatClient) ResolveModel(alias string) string {
	if m, ok := c.ModelAliases()[alias]; ok {
		return m
	}
	return alias
}

// openAIRequest is the OpenAI chat completions request format.
type openAIRequest struct {
	Model     string          `json:"model"`
	Messages  []openAIMessage `json:"messages"`
	Stream    bool            `json:"stream"`
	MaxTokens int             `json:"max_tokens,omitempty"`
}

type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

func (c *OpenAICompatClient) toOpenAIRequest(req *MessageRequest, stream bool) *openAIRequest {
	msgs := make([]openAIMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, openAIMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		text := ""
		for _, b := range m.Content {
			if b.Type == "text" {
				text += b.Text
			}
		}
		msgs = append(msgs, openAIMessage{Role: m.Role, Content: text})
	}
	model := req.Model
	if model == "" {
		model = c.model
	}
	return &openAIRequest{
		Model:     model,
		Messages:  msgs,
		Stream:    stream,
		MaxTokens: req.MaxTokens,
	}
}

func (c *OpenAICompatClient) toAnthropicResponse(r *openAIResponse) *MessageResponse {
	content := ""
	stopReason := "end_turn"
	if len(r.Choices) > 0 {
		content = r.Choices[0].Message.Content
		if r.Choices[0].FinishReason == "stop" {
			stopReason = "end_turn"
		}
	}
	return &MessageResponse{
		ID:         r.ID,
		Model:      r.Model,
		Role:       "assistant",
		StopReason: stopReason,
		Content: []APIContentBlock{
			{Type: "text", Text: content},
		},
		Usage: APIUsage{
			InputTokens:  r.Usage.PromptTokens,
			OutputTokens: r.Usage.CompletionTokens,
		},
	}
}
