// Package proxy provides MITM proxy functionality.
package proxy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/rs/zerolog/log"

	"github.com/gotha/aiditor/internal/fingerprint"
)

// Interceptor captures request/response data for analysis.
type Interceptor struct {
	captures chan *Capture
	mu       sync.RWMutex
	pending  map[string]*Capture // requestID -> capture
}

// Capture represents a captured request/response pair.
type Capture struct {
	ID          string
	Fingerprint *fingerprint.AgentFingerprint
	Request     *CapturedRequest
	Response    *CapturedResponse
}

// CapturedRequest holds captured request data.
type CapturedRequest struct {
	Method      string
	URL         string
	Headers     http.Header
	Body        []byte
	ContentType string
}

// CapturedResponse holds captured response data.
type CapturedResponse struct {
	StatusCode  int
	Headers     http.Header
	Body        []byte
	ContentType string
	DurationMs  int64
}

// NewInterceptor creates a new interceptor.
func NewInterceptor(bufferSize int) *Interceptor {
	return &Interceptor{
		captures: make(chan *Capture, bufferSize),
		pending:  make(map[string]*Capture),
	}
}

// Captures returns the channel of completed captures.
func (i *Interceptor) Captures() <-chan *Capture {
	return i.captures
}

// HandleRequest implements RequestHandler.
func (i *Interceptor) HandleRequest(req *http.Request, fp *fingerprint.AgentFingerprint) error {
	// Read and restore body
	var body []byte
	if req.Body != nil {
		var err error
		body, err = io.ReadAll(req.Body)
		if err != nil {
			log.Error().Err(err).Msg("Failed to read request body")
		}
		req.Body = io.NopCloser(bytes.NewReader(body))
	}

	capture := &Capture{
		ID:          generateCaptureID(),
		Fingerprint: fp,
		Request: &CapturedRequest{
			Method:      req.Method,
			URL:         req.URL.String(),
			Headers:     req.Header.Clone(),
			Body:        body,
			ContentType: req.Header.Get("Content-Type"),
		},
	}

	// Store pending capture
	i.mu.Lock()
	i.pending[capture.ID] = capture
	i.mu.Unlock()

	// Store capture ID in request for response matching
	req.Header.Set("X-Aiditor-Capture-ID", capture.ID)

	return nil
}

// HandleResponse implements RequestHandler.
func (i *Interceptor) HandleResponse(resp *http.Response, req *http.Request, fp *fingerprint.AgentFingerprint) error {
	captureID := req.Header.Get("X-Aiditor-Capture-ID")
	if captureID == "" {
		return nil
	}

	// Remove our header
	req.Header.Del("X-Aiditor-Capture-ID")

	// Get pending capture
	i.mu.Lock()
	capture, ok := i.pending[captureID]
	if !ok {
		i.mu.Unlock()
		return nil
	}
	delete(i.pending, captureID)
	i.mu.Unlock()

	// Read and restore body
	var body []byte
	if resp.Body != nil {
		var err error
		body, err = io.ReadAll(resp.Body)
		if err != nil {
			log.Error().Err(err).Msg("Failed to read response body")
		}
		resp.Body = io.NopCloser(bytes.NewReader(body))
	}

	capture.Response = &CapturedResponse{
		StatusCode:  resp.StatusCode,
		Headers:     resp.Header.Clone(),
		Body:        body,
		ContentType: resp.Header.Get("Content-Type"),
	}

	// Send to captures channel (non-blocking)
	select {
	case i.captures <- capture:
	default:
		log.Warn().Msg("Capture buffer full, dropping capture")
	}

	return nil
}

// PendingCount returns the number of pending captures.
func (i *Interceptor) PendingCount() int {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return len(i.pending)
}

var captureCounter int64
var counterMu sync.Mutex

func generateCaptureID() string {
	counterMu.Lock()
	captureCounter++
	id := captureCounter
	counterMu.Unlock()

	return fmt.Sprintf("cap-%d", id)
}
