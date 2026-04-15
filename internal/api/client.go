// Package api provides clients for LLM providers (Anthropic, OpenAI-compatible).
// It handles SSE streaming, authentication, and request/response serialization.
package api

import (
	"context"
	"io"
)

// ApiClient is the core interface for communicating with an LLM provider.
// Implementations must be safe for concurrent use.
type ApiClient interface {
	// CreateMessage sends a message request and returns an SSE stream.
	// The caller is responsible for closing the returned io.ReadCloser.
	CreateMessage(ctx context.Context, req *MessageRequest) (io.ReadCloser, error)

	// CreateMessageSync sends a message request and waits for the full response.
	// Used for compact/summary scenarios where streaming is not needed.
	CreateMessageSync(ctx context.Context, req *MessageRequest) (*MessageResponse, error)

	// Provider returns the provider name ("anthropic" | "openai").
	Provider() string

	// ModelAliases returns a map of short aliases to full model IDs.
	// e.g. "opus" -> "claude-opus-4-5-20251101"
	ModelAliases() map[string]string

	// ResolveModel resolves a model alias to its full ID, or returns the input unchanged.
	ResolveModel(alias string) string
}
