package commands

import (
	"encoding/json"
	"fmt"
	"io"
)

// RenderText writes plain-text output to w.
func RenderText(w io.Writer, msg string) {
	fmt.Fprintln(w, msg)
}

// RenderJSON writes a JSON-encoded value to w.
func RenderJSON(w io.Writer, v interface{}) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
