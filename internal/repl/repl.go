// Package repl implements the interactive read-eval-print loop.
package repl

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
)

// Handler is called by the REPL for each user input line.
// Returns (exit, error) where exit=true stops the REPL.
type Handler func(ctx context.Context, line string) (exit bool, err error)

// REPL is a simple line-based interactive shell.
type REPL struct {
	in      io.Reader
	out     io.Writer
	prompt  string
	handler Handler
}

// New creates a new REPL.
func New(in io.Reader, out io.Writer, prompt string, handler Handler) *REPL {
	return &REPL{in: in, out: out, prompt: prompt, handler: handler}
}

// Run starts the REPL loop. It reads lines from in and calls handler.
// The loop stops when handler returns exit=true, EOF is reached, or ctx is cancelled.
func (r *REPL) Run(ctx context.Context) error {
	scanner := bufio.NewScanner(r.in)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		fmt.Fprint(r.out, r.prompt)

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return err
			}
			return nil // EOF
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		exit, err := r.handler(ctx, line)
		if err != nil {
			fmt.Fprintf(r.out, "\033[31mError: %v\033[0m\n", err)
		}
		if exit {
			return nil
		}
	}
}

// DefaultPrompt is the standard claw REPL prompt.
const DefaultPrompt = "\033[36mclaw>\033[0m "

// InteractiveREPL creates a REPL reading from stdin.
func InteractiveREPL(prompt string, handler Handler) *REPL {
	return New(os.Stdin, os.Stdout, prompt, handler)
}
