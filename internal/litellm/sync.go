// Package litellm provides LiteLLM proxy integration.
package litellm

import (
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
)

// Syncer handles syncing buffered captures to LiteLLM.
type Syncer struct {
	forwarder *Forwarder
	interval  time.Duration
	stopCh    chan struct{}
	running   bool
}

// NewSyncer creates a new syncer.
func NewSyncer(forwarder *Forwarder, interval time.Duration) *Syncer {
	return &Syncer{
		forwarder: forwarder,
		interval:  interval,
		stopCh:    make(chan struct{}),
	}
}

// Start starts the background sync loop.
func (s *Syncer) Start() {
	if s.running {
		return
	}
	s.running = true

	go s.syncLoop()
}

// Stop stops the sync loop.
func (s *Syncer) Stop() {
	if !s.running {
		return
	}
	close(s.stopCh)
	s.running = false
}

func (s *Syncer) syncLoop() {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.syncBuffered()
		case <-s.stopCh:
			// Final sync attempt
			s.syncBuffered()
			return
		}
	}
}

func (s *Syncer) syncBuffered() {
	s.forwarder.bufferMu.Lock()
	if len(s.forwarder.buffer) == 0 {
		s.forwarder.bufferMu.Unlock()
		return
	}

	// Take a copy of buffered items
	toSync := make([]*CapturedPrompt, len(s.forwarder.buffer))
	copy(toSync, s.forwarder.buffer)
	s.forwarder.bufferMu.Unlock()

	// Check LiteLLM health first
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_, err := s.forwarder.client.Health(ctx)
	cancel()

	if err != nil {
		log.Debug().Err(err).Int("buffered", len(toSync)).Msg("LiteLLM unavailable, keeping buffer")
		return
	}

	// Try to sync each item
	synced := 0
	for _, prompt := range toSync {
		if prompt.Synced {
			continue
		}

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		req := &ChatCompletionRequest{
			Model: prompt.Model,
			Metadata: map[string]any{
				"aiditor_capture_id": prompt.ID,
				"agent_name":         prompt.Agent.AgentName,
				"buffered_sync":      true,
			},
		}

		// Extract messages from original request
		if prompt.Request != nil {
			var reqBody struct {
				Messages []Message `json:"messages"`
			}
			if err := json.Unmarshal(prompt.Request.Body, &reqBody); err == nil {
				req.Messages = reqBody.Messages
			}
		}

		if len(req.Messages) == 0 {
			cancel()
			continue
		}

		resp, err := s.forwarder.client.LogRequest(ctx, req)
		cancel()

		if err != nil {
			log.Debug().Err(err).Str("id", prompt.ID).Msg("Failed to sync buffered capture")
			continue
		}

		prompt.Synced = true
		prompt.LiteLLMID = resp.ID
		synced++
	}

	// Remove synced items from buffer
	if synced > 0 {
		s.forwarder.bufferMu.Lock()
		remaining := make([]*CapturedPrompt, 0)
		for _, p := range s.forwarder.buffer {
			if !p.Synced {
				remaining = append(remaining, p)
			}
		}
		s.forwarder.buffer = remaining
		s.forwarder.bufferMu.Unlock()

		log.Info().Int("synced", synced).Int("remaining", len(remaining)).Msg("Synced buffered captures")
	}
}
