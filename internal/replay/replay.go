// Package replay provides session replay functionality.
package replay

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/gotha/aiditor/internal/capture"
)

// Config holds replay configuration.
type Config struct {
	ID               string  `json:"id"`
	SessionID        string  `json:"session_id"`
	TargetURL        string  `json:"target_url"`
	TimingMultiplier float64 `json:"timing_multiplier"`
	DryRun           bool    `json:"dry_run"`
	AuthOverride     string  `json:"auth_override"`
}

// Result holds the result of a replay.
type Result struct {
	CaptureID        string               `json:"capture_id"`
	OriginalResponse *capture.CapturedResponse `json:"original_response"`
	ReplayResponse   *ReplayResponse      `json:"replay_response,omitempty"`
	Matched          bool                 `json:"matched"`
	Error            string               `json:"error,omitempty"`
}

// ReplayResponse holds a replay response.
type ReplayResponse struct {
	StatusCode  int               `json:"status_code"`
	Headers     map[string]string `json:"headers"`
	Body        []byte            `json:"body"`
	DurationMs  int64             `json:"duration_ms"`
}

// Engine replays captured sessions.
type Engine struct {
	client *http.Client
	config *Config
}

// NewEngine creates a new replay engine.
func NewEngine(config *Config) *Engine {
	return &Engine{
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
		config: config,
	}
}

// Replay replays a single capture.
func (e *Engine) Replay(ctx context.Context, cap *capture.PromptCapture) (*Result, error) {
	result := &Result{
		CaptureID:        cap.ID,
		OriginalResponse: cap.Response,
	}

	if e.config.DryRun {
		log.Info().
			Str("id", cap.ID).
			Str("method", cap.Request.Method).
			Str("url", cap.Request.URL).
			Msg("Dry run: would replay request")
		return result, nil
	}

	// Build request
	url := cap.Request.URL
	if e.config.TargetURL != "" {
		url = e.config.TargetURL
	}

	req, err := http.NewRequestWithContext(ctx, cap.Request.Method, url, bytes.NewReader(cap.Request.Body))
	if err != nil {
		result.Error = err.Error()
		return result, err
	}

	// Copy headers
	for k, v := range cap.Request.Headers {
		if k == "Host" {
			continue
		}
		req.Header.Set(k, v)
	}

	// Override auth if specified
	if e.config.AuthOverride != "" {
		req.Header.Set("Authorization", "Bearer "+e.config.AuthOverride)
	}

	// Execute request
	start := time.Now()
	resp, err := e.client.Do(req)
	if err != nil {
		result.Error = err.Error()
		return result, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	duration := time.Since(start).Milliseconds()

	result.ReplayResponse = &ReplayResponse{
		StatusCode: resp.StatusCode,
		Headers:    make(map[string]string),
		Body:       body,
		DurationMs: duration,
	}

	for k, v := range resp.Header {
		if len(v) > 0 {
			result.ReplayResponse.Headers[k] = v[0]
		}
	}

	// Compare with original
	if cap.Response != nil {
		result.Matched = result.ReplayResponse.StatusCode == cap.Response.StatusCode
	}

	log.Info().
		Str("id", cap.ID).
		Int("original_status", cap.Response.StatusCode).
		Int("replay_status", result.ReplayResponse.StatusCode).
		Bool("matched", result.Matched).
		Msg("Replayed request")

	return result, nil
}

// ReplaySession replays all captures in a session.
func (e *Engine) ReplaySession(ctx context.Context, captures []*capture.PromptCapture) ([]*Result, error) {
	results := make([]*Result, 0, len(captures))
	timing := NewTiming(e.config.TimingMultiplier)

	var prevTime time.Time
	for i, cap := range captures {
		// Apply timing delay
		if i > 0 && e.config.TimingMultiplier > 0 {
			delay := timing.CalculateDelay(prevTime, cap.Timestamp)
			if delay > 0 {
				select {
				case <-ctx.Done():
					return results, ctx.Err()
				case <-time.After(delay):
				}
			}
		}
		prevTime = cap.Timestamp

		result, err := e.Replay(ctx, cap)
		results = append(results, result)
		if err != nil {
			log.Warn().Err(err).Str("id", cap.ID).Msg("Replay failed")
		}
	}

	return results, nil
}

// ValidateSequence validates that replayed requests match originals.
func ValidateSequence(results []*Result) error {
	for _, r := range results {
		if r.Error != "" {
			return fmt.Errorf("capture %s failed: %s", r.CaptureID, r.Error)
		}
		if !r.Matched {
			return fmt.Errorf("capture %s: status mismatch", r.CaptureID)
		}
	}
	return nil
}
