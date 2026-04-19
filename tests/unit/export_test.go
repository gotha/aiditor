package unit

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gotha/aiditor/internal/capture"
	"github.com/gotha/aiditor/internal/export"
	"github.com/gotha/aiditor/internal/fingerprint"
)

func TestJSONExporter_Export(t *testing.T) {
	session := capture.NewSession("test-session")
	captures := []*capture.PromptCapture{
		{
			ID:          "cap-1",
			SessionID:   session.ID,
			SequenceNum: 1,
			Timestamp:   time.Now(),
			Checksum:    "abc123",
			Fingerprint: &fingerprint.AgentFingerprint{AgentName: "cursor"},
			Request: &capture.CapturedRequest{
				Method:      "POST",
				URL:         "https://api.example.com/v1/chat",
				ContentType: "application/json",
				Body:        []byte(`{"model":"gpt-4"}`),
			},
			Response: &capture.CapturedResponse{
				StatusCode:  200,
				ContentType: "application/json",
				Body:        []byte(`{"id":"123"}`),
			},
		},
	}

	exporter := export.NewJSONExporter()
	var buf bytes.Buffer
	err := exporter.Export(&buf, session, captures)
	require.NoError(t, err)

	// Verify it's valid JSON
	var result export.ExportedSession
	err = json.Unmarshal(buf.Bytes(), &result)
	require.NoError(t, err)

	assert.Equal(t, session.ID, result.Session.ID)
	assert.Len(t, result.Captures, 1)
	assert.Equal(t, "cap-1", result.Captures[0].ID)
}

func TestJSONExporter_WithoutResponses(t *testing.T) {
	session := capture.NewSession("test")
	captures := []*capture.PromptCapture{
		{
			ID: "cap-1",
			Response: &capture.CapturedResponse{
				StatusCode: 200,
				Body:       []byte(`response body`),
			},
		},
	}

	exporter := export.NewJSONExporter(export.WithResponses(false))
	var buf bytes.Buffer
	err := exporter.Export(&buf, session, captures)
	require.NoError(t, err)

	var result export.ExportedSession
	err = json.Unmarshal(buf.Bytes(), &result)
	require.NoError(t, err)

	// Response body should be nil
	assert.Nil(t, result.Captures[0].Response.Body)
}

func TestMarkdownExporter_Export(t *testing.T) {
	session := capture.NewSession("test-session")
	session.AgentFingerprints = []*fingerprint.AgentFingerprint{
		{AgentName: "cursor", AgentVersion: "0.45.2"},
	}

	captures := []*capture.PromptCapture{
		{
			ID:          "cap-1",
			SessionID:   session.ID,
			SequenceNum: 1,
			Timestamp:   time.Now(),
			Checksum:    "abc123",
			Fingerprint: &fingerprint.AgentFingerprint{AgentName: "cursor"},
			Request: &capture.CapturedRequest{
				Method:      "POST",
				URL:         "https://api.example.com/v1/chat",
				ContentType: "application/json",
				Body:        []byte(`{"model":"gpt-4"}`),
			},
			Response: &capture.CapturedResponse{
				StatusCode:  200,
				ContentType: "application/json",
				Body:        []byte(`{"id":"123"}`),
			},
		},
	}

	exporter := export.NewMarkdownExporter()
	var buf bytes.Buffer
	err := exporter.Export(&buf, session, captures)
	require.NoError(t, err)

	output := buf.String()

	// Check markdown structure
	assert.Contains(t, output, "# Capture Session: test-session")
	assert.Contains(t, output, "**ID**:")
	assert.Contains(t, output, "## Detected Agents")
	assert.Contains(t, output, "cursor")
	assert.Contains(t, output, "## Captures")
	assert.Contains(t, output, "POST https://api.example.com/v1/chat")
	assert.Contains(t, output, "```json")
}

func TestMarkdownExporter_Truncation(t *testing.T) {
	session := capture.NewSession("test")
	longBody := strings.Repeat("x", 20000)
	captures := []*capture.PromptCapture{
		{
			ID:          "cap-1",
			Fingerprint: &fingerprint.AgentFingerprint{AgentName: "test"},
			Request: &capture.CapturedRequest{
				Method: "POST",
				URL:    "https://example.com",
				Body:   []byte(longBody),
			},
		},
	}

	exporter := export.NewMarkdownExporter(export.WithMaxBodySize(100))
	var buf bytes.Buffer
	err := exporter.Export(&buf, session, captures)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "... (truncated)")
}
