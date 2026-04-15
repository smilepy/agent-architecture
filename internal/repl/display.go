package repl

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// Spinner renders a simple terminal spinner.
type Spinner struct {
	out   io.Writer
	frames []string
	idx   int
	msg   string
}

// NewSpinner creates a spinner writing to out.
func NewSpinner(out io.Writer, msg string) *Spinner {
	return &Spinner{
		out:    out,
		frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		msg:    msg,
	}
}

// Tick advances the spinner one frame.
func (s *Spinner) Tick() {
	frame := s.frames[s.idx%len(s.frames)]
	s.idx++
	fmt.Fprintf(s.out, "\r%s %s", frame, s.msg)
}

// Stop clears the spinner line.
func (s *Spinner) Stop() {
	fmt.Fprintf(s.out, "\r%s\r", strings.Repeat(" ", len(s.msg)+3))
}

// RunSpinner runs a spinner until done is closed.
func RunSpinner(out io.Writer, msg string, done <-chan struct{}) {
	sp := NewSpinner(out, msg)
	for {
		select {
		case <-done:
			sp.Stop()
			return
		case <-time.After(80 * time.Millisecond):
			sp.Tick()
		}
	}
}

// PrintToolCall prints a tool call notification.
func PrintToolCall(out io.Writer, toolName string, truncated string) {
	fmt.Fprintf(out, "\n\033[33m⚙ %s\033[0m %s\n", toolName, truncated)
}

// PrintToolResult prints a tool result notification.
func PrintToolResult(out io.Writer, toolName string, isError bool, preview string) {
	icon := "✓"
	color := "\033[32m"
	if isError {
		icon = "✗"
		color = "\033[31m"
	}
	fmt.Fprintf(out, "%s%s %s\033[0m %s\n", color, icon, toolName, preview)
}
