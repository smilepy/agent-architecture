package telemetry

import (
	"encoding/json"
	"os"
)

// Reporter writes telemetry events to a sink.
type Reporter interface {
	Report(event SessionTraceEvent) error
	Close() error
}

// NopReporter discards all events.
type NopReporter struct{}

func (NopReporter) Report(_ SessionTraceEvent) error { return nil }
func (NopReporter) Close() error                     { return nil }

// JSONLReporter appends events as JSONL to a file.
type JSONLReporter struct {
	f *os.File
}

// NewJSONLReporter opens or creates a JSONL file for writing.
func NewJSONLReporter(path string) (*JSONLReporter, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return &JSONLReporter{f: f}, nil
}

func (r *JSONLReporter) Report(event SessionTraceEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_, err = r.f.Write(data)
	return err
}

func (r *JSONLReporter) Close() error {
	return r.f.Close()
}
