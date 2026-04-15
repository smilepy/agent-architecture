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

const (
	defaultAnthropicBaseURL = "https://api.anthropic.com"
	defaultAnthropicVersion = "2023-06-01"
	defaultMaxTokens        = 8096
)

// modelAliasMap maps short aliases to full model IDs.
var modelAliasMap = map[string]string{
	"opus":   "claude-opus-4-5-20251101",
	"sonnet": "claude-sonnet-4-5-20250929",
	"haiku":  "claude-haiku-4-5-20251213",
}

// AnthropicClient implements ApiClient for the Anthropic Messages API.
type AnthropicClient struct {
	apiKey    string
	authToken string
	baseURL   string
	version   string
	http      *http.Client
}

// NewAnthropicClient creates a new client. Parameters override environment variables.
// Auth precedence: explicit authToken > ANTHROPIC_AUTH_TOKEN > explicit apiKey > ANTHROPIC_API_KEY.
func NewAnthropicClient(apiKey, authToken, baseURL string) *AnthropicClient {
	if apiKey == "" {
		apiKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if authToken == "" {
		authToken = os.Getenv("ANTHROPIC_AUTH_TOKEN")
	}
	if baseURL == "" {
		baseURL = os.Getenv("ANTHROPIC_BASE_URL")
	}
	if baseURL == "" {
		baseURL = defaultAnthropicBaseURL
	}
	return &AnthropicClient{
		apiKey:    apiKey,
		authToken: authToken,
		baseURL:   strings.TrimRight(baseURL, "/"),
		version:   defaultAnthropicVersion,
		http: &http.Client{
			Timeout: 600 * time.Second,
		},
	}
}

// CreateMessage sends a streaming message request and returns the SSE response body.
func (c *AnthropicClient) CreateMessage(ctx context.Context, req *MessageRequest) (io.ReadCloser, error) {
	req.Stream = true
	if req.MaxTokens == 0 {
		req.MaxTokens = defaultMaxTokens
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	c.setHeaders(httpReq)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, &ApiError{
			StatusCode: resp.StatusCode,
			Message:    string(body),
		}
	}
	return resp.Body, nil
}

// CreateMessageSync sends a non-streaming message request.
func (c *AnthropicClient) CreateMessageSync(ctx context.Context, req *MessageRequest) (*MessageResponse, error) {
	req.Stream = false
	if req.MaxTokens == 0 {
		req.MaxTokens = defaultMaxTokens
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	c.setHeaders(httpReq)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("API request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &ApiError{StatusCode: resp.StatusCode, Message: string(respBody)}
	}

	var msgResp MessageResponse
	if err := json.Unmarshal(respBody, &msgResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &msgResp, nil
}

func (c *AnthropicClient) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Anthropic-Version", c.version)
	req.Header.Set("Anthropic-Beta", "prompt-caching-2024-07-31")
	req.Header.Set("User-Agent", "claw-go/0.1.0")
	if c.authToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.authToken)
	} else {
		req.Header.Set("X-API-Key", c.apiKey)
	}
}

func (c *AnthropicClient) Provider() string { return "anthropic" }

func (c *AnthropicClient) ModelAliases() map[string]string {
	return modelAliasMap
}

func (c *AnthropicClient) ResolveModel(alias string) string {
	if full, ok := modelAliasMap[alias]; ok {
		return full
	}
	return alias
}
