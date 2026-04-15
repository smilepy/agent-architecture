package repl

import (
	"fmt"
	"io"
	"strings"
)

// Renderer converts assistant output to terminal-displayable text.
// It performs minimal ANSI formatting without external dependencies.
type Renderer struct {
	out io.Writer
}

// NewRenderer creates a Renderer that writes to out.
func NewRenderer(out io.Writer) *Renderer {
	return &Renderer{out: out}
}

// RenderText writes plain text with a trailing newline.
func (r *Renderer) RenderText(text string) {
	fmt.Fprintln(r.out, text)
}

// RenderStreaming writes a streaming text chunk without a newline.
func (r *Renderer) RenderStreaming(chunk string) {
	fmt.Fprint(r.out, chunk)
}

// RenderDone writes a final newline after streaming is complete.
func (r *Renderer) RenderDone() {
	fmt.Fprintln(r.out)
}

// RenderError prints an error in red.
func (r *Renderer) RenderError(err error) {
	fmt.Fprintf(r.out, "\033[31mError: %v\033[0m\n", err)
}

// RenderUsage renders a token usage summary line.
func (r *Renderer) RenderUsage(input, output int64, costUSD float64) {
	fmt.Fprintf(r.out, "\033[90m[tokens: %d in / %d out | cost: $%.4f]\033[0m\n",
		input, output, costUSD)
}

// truncate shortens s to maxLen chars, appending "..." if truncated.
func truncate(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
