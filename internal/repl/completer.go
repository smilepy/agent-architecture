package repl

import "strings"

// Completer provides tab-completion for the REPL.
type Completer struct {
	commands []string
	aliases  []string
}

// NewCompleter creates a completer with the given slash commands and model aliases.
func NewCompleter(commands, aliases []string) *Completer {
	return &Completer{commands: commands, aliases: aliases}
}

// Complete returns completions for the given line prefix.
func (c *Completer) Complete(line string) []string {
	if strings.HasPrefix(line, "/") {
		return c.completeCommand(line[1:])
	}
	return nil
}

func (c *Completer) completeCommand(prefix string) []string {
	var out []string
	for _, cmd := range c.commands {
		if strings.HasPrefix(cmd, prefix) {
			out = append(out, "/"+cmd)
		}
	}
	return out
}
