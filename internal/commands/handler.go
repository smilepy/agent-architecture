package commands

import (
	"context"
	"io"
)

// CommandEnv provides context to slash command handlers.
type CommandEnv struct {
	Args      []string
	SessionID string
	Out       io.Writer
	// Metadata passed from REPL or server context
	Extra map[string]interface{}
}

// SlashCommand is implemented by every slash command.
type SlashCommand interface {
	Name() string
	Description() string
	Handle(ctx context.Context, env CommandEnv) error
}
