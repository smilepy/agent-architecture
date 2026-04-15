package commands

import (
	"fmt"
	"sync"
)

// Registry holds all registered slash commands.
type Registry struct {
	mu       sync.RWMutex
	commands map[string]SlashCommand
}

// NewRegistry creates an empty command registry.
func NewRegistry() *Registry {
	return &Registry{commands: make(map[string]SlashCommand)}
}

// Register adds a command. Panics on duplicate name.
func (r *Registry) Register(cmd SlashCommand) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.commands[cmd.Name()]; exists {
		panic(fmt.Sprintf("command already registered: %s", cmd.Name()))
	}
	r.commands[cmd.Name()] = cmd
}

// Get returns a command by name, or false if not found.
func (r *Registry) Get(name string) (SlashCommand, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cmd, ok := r.commands[name]
	return cmd, ok
}

// List returns all registered commands sorted by name.
func (r *Registry) List() []SlashCommand {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]SlashCommand, 0, len(r.commands))
	for _, cmd := range r.commands {
		out = append(out, cmd)
	}
	return out
}
