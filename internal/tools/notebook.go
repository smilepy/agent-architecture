package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

// NotebookEditTool edits Jupyter notebook cells.
type NotebookEditTool struct{}

func NewNotebookEditTool() *NotebookEditTool { return &NotebookEditTool{} }

type notebookEditInput struct {
	NotebookPath string `json:"notebook_path"`
	CellNumber   int    `json:"cell_number"`
	NewSource    string `json:"new_source"`
	CellType     string `json:"cell_type,omitempty"`
	EditMode     string `json:"edit_mode,omitempty"`
}

func (t *NotebookEditTool) Spec() ToolSpec {
	return ToolSpec{
		Name:        "NotebookEdit",
		Description: "Edit a cell in a Jupyter notebook (.ipynb file).",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"notebook_path": {"type": "string"},
				"cell_number": {"type": "integer", "description": "0-indexed cell number"},
				"new_source": {"type": "string"},
				"cell_type": {"type": "string", "enum": ["code", "markdown"]},
				"edit_mode": {"type": "string", "enum": ["replace", "insert", "delete"]}
			},
			"required": ["notebook_path", "cell_number", "new_source"]
		}`),
	}
}

func (t *NotebookEditTool) Execute(_ context.Context, input json.RawMessage) (ToolResult, error) {
	var inp notebookEditInput
	if err := json.Unmarshal(input, &inp); err != nil {
		return ToolResult{IsError: true, Content: "invalid input: " + err.Error()}, nil
	}

	data, err := os.ReadFile(inp.NotebookPath)
	if err != nil {
		return ToolResult{IsError: true, Content: fmt.Sprintf("read notebook: %v", err)}, nil
	}

	var nb map[string]interface{}
	if err := json.Unmarshal(data, &nb); err != nil {
		return ToolResult{IsError: true, Content: "parse notebook: " + err.Error()}, nil
	}

	cells, ok := nb["cells"].([]interface{})
	if !ok {
		return ToolResult{IsError: true, Content: "invalid notebook: no cells"}, nil
	}

	editMode := inp.EditMode
	if editMode == "" {
		editMode = "replace"
	}
	cellType := inp.CellType
	if cellType == "" {
		cellType = "code"
	}

	newCell := map[string]interface{}{
		"cell_type": cellType,
		"source":    []interface{}{inp.NewSource},
		"metadata":  map[string]interface{}{},
		"outputs":   []interface{}{},
	}

	switch editMode {
	case "replace":
		if inp.CellNumber >= len(cells) {
			return ToolResult{IsError: true, Content: "cell index out of range"}, nil
		}
		cells[inp.CellNumber] = newCell
	case "insert":
		idx := inp.CellNumber
		if idx > len(cells) {
			idx = len(cells)
		}
		cells = append(cells[:idx], append([]interface{}{newCell}, cells[idx:]...)...)
	case "delete":
		if inp.CellNumber >= len(cells) {
			return ToolResult{IsError: true, Content: "cell index out of range"}, nil
		}
		cells = append(cells[:inp.CellNumber], cells[inp.CellNumber+1:]...)
	}

	nb["cells"] = cells
	out, err := json.MarshalIndent(nb, "", " ")
	if err != nil {
		return ToolResult{IsError: true, Content: "marshal notebook: " + err.Error()}, nil
	}
	if err := os.WriteFile(inp.NotebookPath, out, 0o644); err != nil {
		return ToolResult{IsError: true, Content: "write notebook: " + err.Error()}, nil
	}

	return ToolResult{Content: fmt.Sprintf("Updated cell %d in %s", inp.CellNumber, inp.NotebookPath)}, nil
}
