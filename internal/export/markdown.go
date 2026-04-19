// Package export provides capture export functionality.
package export

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/gotha/aiditor/internal/capture"
)

// MarkdownExporter exports captures to Markdown format.
type MarkdownExporter struct {
	includeResponse bool
	includeHeaders  bool
	maxBodySize     int
}

// MarkdownExporterOption configures the Markdown exporter.
type MarkdownExporterOption func(*MarkdownExporter)

// WithMDResponses includes response bodies in export.
func WithMDResponses(include bool) MarkdownExporterOption {
	return func(e *MarkdownExporter) {
		e.includeResponse = include
	}
}

// WithHeaders includes headers in export.
func WithHeaders(include bool) MarkdownExporterOption {
	return func(e *MarkdownExporter) {
		e.includeHeaders = include
	}
}

// WithMaxBodySize limits body size in export.
func WithMaxBodySize(size int) MarkdownExporterOption {
	return func(e *MarkdownExporter) {
		e.maxBodySize = size
	}
}

// NewMarkdownExporter creates a new Markdown exporter.
func NewMarkdownExporter(opts ...MarkdownExporterOption) *MarkdownExporter {
	e := &MarkdownExporter{
		includeResponse: true,
		includeHeaders:  false,
		maxBodySize:     10000,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Export exports captures to a writer.
func (e *MarkdownExporter) Export(w io.Writer, session *capture.Session, captures []*capture.PromptCapture) error {
	var sb strings.Builder

	// Session header
	sb.WriteString(fmt.Sprintf("# Capture Session: %s\n\n", session.Name))
	sb.WriteString(fmt.Sprintf("**ID**: `%s`\n", session.ID))
	sb.WriteString(fmt.Sprintf("**Started**: %s\n", session.StartedAt.Format(time.RFC3339)))
	if session.EndedAt != nil {
		sb.WriteString(fmt.Sprintf("**Ended**: %s\n", session.EndedAt.Format(time.RFC3339)))
	}
	sb.WriteString(fmt.Sprintf("**Status**: %s\n", session.Status))
	sb.WriteString(fmt.Sprintf("**Captures**: %d\n\n", len(captures)))

	// Agents detected
	if len(session.AgentFingerprints) > 0 {
		sb.WriteString("## Detected Agents\n\n")
		for _, fp := range session.AgentFingerprints {
			sb.WriteString(fmt.Sprintf("- **%s**", fp.AgentName))
			if fp.AgentVersion != "" {
				sb.WriteString(fmt.Sprintf(" v%s", fp.AgentVersion))
			}
			sb.WriteString("\n")
		}
		sb.WriteString("\n")
	}

	// Captures
	sb.WriteString("## Captures\n\n")
	for i, c := range captures {
		sb.WriteString(fmt.Sprintf("### %d. %s %s\n\n", i+1, c.Request.Method, c.Request.URL))
		sb.WriteString(fmt.Sprintf("**Time**: %s\n", c.Timestamp.Format(time.RFC3339)))
		sb.WriteString(fmt.Sprintf("**Agent**: %s\n", c.Fingerprint.AgentName))
		sb.WriteString(fmt.Sprintf("**Checksum**: `%s`\n\n", c.Checksum))

		// Request body
		if len(c.Request.Body) > 0 {
			sb.WriteString("#### Request\n\n")
			sb.WriteString("```json\n")
			sb.WriteString(e.formatBody(c.Request.Body))
			sb.WriteString("\n```\n\n")
		}

		// Response
		if e.includeResponse && c.Response != nil {
			sb.WriteString(fmt.Sprintf("#### Response (%d)\n\n", c.Response.StatusCode))
			if len(c.Response.Body) > 0 {
				sb.WriteString("```json\n")
				sb.WriteString(e.formatBody(c.Response.Body))
				sb.WriteString("\n```\n\n")
			}
		}

		sb.WriteString("---\n\n")
	}

	_, err := w.Write([]byte(sb.String()))
	return err
}

func (e *MarkdownExporter) formatBody(body []byte) string {
	// Try to pretty-print JSON
	var obj any
	if err := json.Unmarshal(body, &obj); err == nil {
		pretty, err := json.MarshalIndent(obj, "", "  ")
		if err == nil {
			body = pretty
		}
	}

	s := string(body)
	if e.maxBodySize > 0 && len(s) > e.maxBodySize {
		s = s[:e.maxBodySize] + "\n... (truncated)"
	}
	return s
}

// ExportToFile exports captures to a file.
func (e *MarkdownExporter) ExportToFile(path string, session *capture.Session, captures []*capture.PromptCapture) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer f.Close()

	return e.Export(f, session, captures)
}
