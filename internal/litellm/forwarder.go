// Package litellm provides LiteLLM proxy integration.
package litellm

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/gotha/aiditor/internal/fingerprint"
	"github.com/gotha/aiditor/internal/proxy"
)

// Forwarder forwards captured requests to LiteLLM for logging.
type Forwarder struct {
	client    *Client
	enabled   bool
	buffer    []*CapturedPrompt
	bufferMu  sync.Mutex
	maxBuffer int
}

// CapturedPrompt represents a captured prompt for forwarding.
type CapturedPrompt struct {
	ID          string                      `json:"id"`
	Timestamp   time.Time                   `json:"timestamp"`
	Agent       *fingerprint.AgentFingerprint `json:"agent"`
	Request     *proxy.CapturedRequest      `json:"request"`
	Response    *proxy.CapturedResponse     `json:"response"`
	Model       string                      `json:"model"`
	Synced      bool                        `json:"synced"`
	LiteLLMID   string                      `json:"litellm_id,omitempty"`
}

// NewForwarder creates a new forwarder.
func NewForwarder(client *Client, enabled bool) *Forwarder {
	return &Forwarder{
		client:    client,
		enabled:   enabled,
		buffer:    make([]*CapturedPrompt, 0),
		maxBuffer: 10000,
	}
}

// Forward attempts to forward a capture to LiteLLM.
func (f *Forwarder) Forward(ctx context.Context, capture *proxy.Capture) error {
	if !f.enabled {
		return nil
	}

	// Extract model and messages from the captured request
	model, messages := f.extractPrompt(capture)
	if model == "" || len(messages) == 0 {
		// Not a chat completion request, skip
		return nil
	}

	prompt := &CapturedPrompt{
		ID:        capture.ID,
		Timestamp: time.Now(),
		Agent:     capture.Fingerprint,
		Request:   capture.Request,
		Response:  capture.Response,
		Model:     model,
	}

	// Try to forward to LiteLLM
	req := &ChatCompletionRequest{
		Model:    model,
		Messages: messages,
		Metadata: map[string]any{
			"aiditor_capture_id": capture.ID,
			"agent_name":         capture.Fingerprint.AgentName,
			"agent_version":      capture.Fingerprint.AgentVersion,
			"original_url":       capture.Request.URL,
		},
	}

	resp, err := f.client.LogRequest(ctx, req)
	if err != nil {
		// Buffer for later sync
		f.bufferCapture(prompt)
		log.Debug().Err(err).Str("id", capture.ID).Msg("Buffered capture for later sync")
		return err
	}

	prompt.Synced = true
	prompt.LiteLLMID = resp.ID

	log.Info().
		Str("id", capture.ID).
		Str("litellm_id", resp.ID).
		Str("model", model).
		Msg("Forwarded to LiteLLM")

	return nil
}

func (f *Forwarder) extractPrompt(capture *proxy.Capture) (string, []Message) {
	if capture.Request == nil || len(capture.Request.Body) == 0 {
		return "", nil
	}

	// Check if this looks like a chat completion request
	contentType := capture.Request.ContentType
	if !strings.Contains(contentType, "application/json") {
		return "", nil
	}

	// Try to parse the request body
	var reqBody struct {
		Model    string    `json:"model"`
		Messages []Message `json:"messages"`
	}

	if err := json.Unmarshal(capture.Request.Body, &reqBody); err != nil {
		return "", nil
	}

	return reqBody.Model, reqBody.Messages
}

func (f *Forwarder) bufferCapture(prompt *CapturedPrompt) {
	f.bufferMu.Lock()
	defer f.bufferMu.Unlock()

	if len(f.buffer) >= f.maxBuffer {
		// Drop oldest
		f.buffer = f.buffer[1:]
	}
	f.buffer = append(f.buffer, prompt)
}

// BufferedCount returns the number of buffered captures.
func (f *Forwarder) BufferedCount() int {
	f.bufferMu.Lock()
	defer f.bufferMu.Unlock()
	return len(f.buffer)
}

// IsEnabled returns whether forwarding is enabled.
func (f *Forwarder) IsEnabled() bool {
	return f.enabled
}

// Client returns the LiteLLM client.
func (f *Forwarder) Client() *Client {
	return f.client
}
