// Package export provides capture export functionality.
package export

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/gotha/aiditor/internal/capture"
)

// JSONExporter exports captures to JSON format.
type JSONExporter struct {
	pretty          bool
	includeResponse bool
	redact          bool
}

// JSONExporterOption configures the JSON exporter.
type JSONExporterOption func(*JSONExporter)

// WithPrettyPrint enables pretty-printed JSON output.
func WithPrettyPrint(pretty bool) JSONExporterOption {
	return func(e *JSONExporter) {
		e.pretty = pretty
	}
}

// WithResponses includes response bodies in export.
func WithResponses(include bool) JSONExporterOption {
	return func(e *JSONExporter) {
		e.includeResponse = include
	}
}

// WithRedaction enables credential redaction.
func WithRedaction(redact bool) JSONExporterOption {
	return func(e *JSONExporter) {
		e.redact = redact
	}
}

// NewJSONExporter creates a new JSON exporter.
func NewJSONExporter(opts ...JSONExporterOption) *JSONExporter {
	e := &JSONExporter{
		pretty:          true,
		includeResponse: true,
		redact:          true,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// ExportSession exports a session to JSON.
type ExportedSession struct {
	Session  *capture.Session         `json:"session"`
	Captures []*capture.PromptCapture `json:"captures"`
}

// Export exports captures to a writer.
func (e *JSONExporter) Export(w io.Writer, session *capture.Session, captures []*capture.PromptCapture) error {
	exported := &ExportedSession{
		Session:  session,
		Captures: captures,
	}

	// Filter out response bodies if not included
	if !e.includeResponse {
		for _, c := range exported.Captures {
			if c.Response != nil {
				c.Response.Body = nil
				c.Response.BodyParsed = nil
			}
		}
	}

	var data []byte
	var err error
	if e.pretty {
		data, err = json.MarshalIndent(exported, "", "  ")
	} else {
		data, err = json.Marshal(exported)
	}
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}

	_, err = w.Write(data)
	return err
}

// ExportToFile exports captures to a file.
func (e *JSONExporter) ExportToFile(path string, session *capture.Session, captures []*capture.PromptCapture) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer f.Close()

	return e.Export(f, session, captures)
}

// ExportCapture exports a single capture to JSON.
func (e *JSONExporter) ExportCapture(w io.Writer, c *capture.PromptCapture) error {
	var data []byte
	var err error
	if e.pretty {
		data, err = json.MarshalIndent(c, "", "  ")
	} else {
		data, err = json.Marshal(c)
	}
	if err != nil {
		return fmt.Errorf("marshaling JSON: %w", err)
	}

	_, err = w.Write(data)
	return err
}
