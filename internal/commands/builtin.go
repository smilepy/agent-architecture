package commands

import (
	"context"
	"fmt"
	"sort"
)

// HelpCommand implements /help.
type HelpCommand struct {
	registry *Registry
}

func NewHelpCommand(r *Registry) *HelpCommand { return &HelpCommand{registry: r} }
func (c *HelpCommand) Name() string           { return "help" }
func (c *HelpCommand) Description() string    { return "List all available slash commands" }
func (c *HelpCommand) Handle(ctx context.Context, env CommandEnv) error {
	cmds := c.registry.List()
	sort.Slice(cmds, func(i, j int) bool { return cmds[i].Name() < cmds[j].Name() })
	fmt.Fprintln(env.Out, "Available commands:")
	for _, cmd := range cmds {
		fmt.Fprintf(env.Out, "  /%s\t%s\n", cmd.Name(), cmd.Description())
	}
	return nil
}

// StatusCommand implements /status.
type StatusCommand struct{}

func NewStatusCommand() *StatusCommand       { return &StatusCommand{} }
func (c *StatusCommand) Name() string        { return "status" }
func (c *StatusCommand) Description() string { return "Show current session and model info" }
func (c *StatusCommand) Handle(ctx context.Context, env CommandEnv) error {
	sessionID := env.SessionID
	if sessionID == "" {
		sessionID = "(none)"
	}
	fmt.Fprintf(env.Out, "Session: %s\n", sessionID)
	return nil
}

// ClearCommand implements /clear — signals the REPL to clear the screen.
type ClearCommand struct{}

func NewClearCommand() *ClearCommand        { return &ClearCommand{} }
func (c *ClearCommand) Name() string        { return "clear" }
func (c *ClearCommand) Description() string { return "Clear the terminal screen" }
func (c *ClearCommand) Handle(ctx context.Context, env CommandEnv) error {
	fmt.Fprint(env.Out, "\033[2J\033[H")
	return nil
}

// ExitCommand implements /exit.
type ExitCommand struct{}

func NewExitCommand() *ExitCommand         { return &ExitCommand{} }
func (c *ExitCommand) Name() string        { return "exit" }
func (c *ExitCommand) Description() string { return "Exit the REPL" }
func (c *ExitCommand) Handle(ctx context.Context, env CommandEnv) error {
	fmt.Fprintln(env.Out, "Goodbye.")
	return nil
}

// CompactCommand implements /compact.
type CompactCommand struct{}

func NewCompactCommand() *CompactCommand    { return &CompactCommand{} }
func (c *CompactCommand) Name() string      { return "compact" }
func (c *CompactCommand) Description() string {
	return "Compact the conversation history to save context"
}
func (c *CompactCommand) Handle(ctx context.Context, env CommandEnv) error {
	fmt.Fprintln(env.Out, "Use /compact from within the runtime to trigger compaction.")
	return nil
}

// CostCommand implements /cost.
type CostCommand struct{}

func NewCostCommand() *CostCommand         { return &CostCommand{} }
func (c *CostCommand) Name() string        { return "cost" }
func (c *CostCommand) Description() string { return "Show estimated token usage and cost" }
func (c *CostCommand) Handle(ctx context.Context, env CommandEnv) error {
	fmt.Fprintln(env.Out, "Cost information is available via UsageTracker.Summary().")
	return nil
}

// NewDefaultRegistry returns a Registry pre-populated with all builtin commands.
func NewDefaultRegistry() *Registry {
	r := NewRegistry()
	r.Register(NewStatusCommand())
	r.Register(NewClearCommand())
	r.Register(NewExitCommand())
	r.Register(NewCompactCommand())
	r.Register(NewCostCommand())
	r.Register(NewHelpCommand(r))
	return r
}
