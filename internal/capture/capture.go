// Package capture provides capture session and storage management.
package capture

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/gotha/aiditor/internal/fingerprint"
)

// SessionStatus represents the status of a capture session.
type SessionStatus string

const (
	SessionActive    SessionStatus = "active"
	SessionCompleted SessionStatus = "completed"
	SessionExported  SessionStatus = "exported"
)

// Session represents a capture session.
type Session struct {
	ID              string                          `json:"id"`
	Name            string                          `json:"name"`
	StartedAt       time.Time                       `json:"started_at"`
	EndedAt         *time.Time                      `json:"ended_at,omitempty"`
	Status          SessionStatus                   `json:"status"`
	CaptureCount    int                             `json:"capture_count"`
	LiteLLMSynced   bool                            `json:"litellm_synced"`
	Metadata        map[string]any                  `json:"metadata,omitempty"`
	AgentFingerprints []*fingerprint.AgentFingerprint `json:"agent_fingerprints,omitempty"`
}

// NewSession creates a new capture session.
func NewSession(name string) *Session {
	if name == "" {
		name = time.Now().Format("2006-01-02-150405")
	}
	return &Session{
		ID:        uuid.New().String(),
		Name:      name,
		StartedAt: time.Now(),
		Status:    SessionActive,
		Metadata:  make(map[string]any),
	}
}

// End marks the session as completed.
func (s *Session) End() {
	now := time.Now()
	s.EndedAt = &now
	s.Status = SessionCompleted
}

// PromptCapture represents a captured prompt/response pair.
type PromptCapture struct {
	ID            string                       `json:"id"`
	SessionID     string                       `json:"session_id"`
	SequenceNum   int                          `json:"sequence_num"`
	Timestamp     time.Time                    `json:"timestamp"`
	Checksum      string                       `json:"checksum"`
	LiteLLMID     string                       `json:"litellm_id,omitempty"`
	LiteLLMSynced bool                         `json:"litellm_synced"`
	ReplayCount   int                          `json:"replay_count"`
	Fingerprint   *fingerprint.AgentFingerprint `json:"fingerprint,omitempty"`
	Request       *CapturedRequest             `json:"request"`
	Response      *CapturedResponse            `json:"response,omitempty"`
}

// CapturedRequest holds captured request data.
type CapturedRequest struct {
	ID          string            `json:"id"`
	CaptureID   string            `json:"capture_id"`
	Method      string            `json:"method"`
	URL         string            `json:"url"`
	Headers     map[string]string `json:"headers"`
	Body        []byte            `json:"body,omitempty"`
	BodyParsed  json.RawMessage   `json:"body_parsed,omitempty"`
	ContentType string            `json:"content_type"`
	SizeBytes   int               `json:"size_bytes"`
}

// CapturedResponse holds captured response data.
type CapturedResponse struct {
	ID          string            `json:"id"`
	CaptureID   string            `json:"capture_id"`
	StatusCode  int               `json:"status_code"`
	Headers     map[string]string `json:"headers"`
	Body        []byte            `json:"body,omitempty"`
	BodyParsed  json.RawMessage   `json:"body_parsed,omitempty"`
	ContentType string            `json:"content_type"`
	SizeBytes   int               `json:"size_bytes"`
	DurationMs  int64             `json:"duration_ms"`
	IsStreaming bool              `json:"is_streaming"`
}

// StreamChunk represents a chunk from a streaming response.
type StreamChunk struct {
	ID         string    `json:"id"`
	ResponseID string    `json:"response_id"`
	Sequence   int       `json:"sequence"`
	Timestamp  time.Time `json:"timestamp"`
	Data       []byte    `json:"data"`
	EventType  string    `json:"event_type,omitempty"`
}

// NewPromptCapture creates a new prompt capture.
func NewPromptCapture(sessionID string, seqNum int, fp *fingerprint.AgentFingerprint) *PromptCapture {
	return &PromptCapture{
		ID:          uuid.New().String(),
		SessionID:   sessionID,
		SequenceNum: seqNum,
		Timestamp:   time.Now(),
		Fingerprint: fp,
	}
}

// ComputeChecksum computes the SHA256 checksum of the capture.
func (p *PromptCapture) ComputeChecksum() string {
	h := sha256.New()
	if p.Request != nil {
		h.Write([]byte(p.Request.Method))
		h.Write([]byte(p.Request.URL))
		h.Write(p.Request.Body)
	}
	if p.Response != nil {
		h.Write(p.Response.Body)
	}
	p.Checksum = hex.EncodeToString(h.Sum(nil))
	return p.Checksum
}

// VerifyChecksum verifies the capture checksum.
func (p *PromptCapture) VerifyChecksum() bool {
	expected := p.Checksum
	p.ComputeChecksum()
	return p.Checksum == expected
}
