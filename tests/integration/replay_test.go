package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gotha/aiditor/internal/capture"
	"github.com/gotha/aiditor/internal/fingerprint"
	"github.com/gotha/aiditor/internal/replay"
)

func TestReplayEngine_SingleRequest(t *testing.T) {
	// Create mock backend that echoes the request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"method": r.Method,
			"path":   r.URL.Path,
		})
	}))
	defer server.Close()

	config := &replay.Config{
		SessionID:        "test-session",
		TargetURL:        server.URL + "/v1/chat/completions",
		TimingMultiplier: 100, // Fast replay
		DryRun:           false,
	}

	engine := replay.NewEngine(config)

	cap := &capture.PromptCapture{
		ID:        "cap-1",
		Timestamp: time.Now(),
		Fingerprint: &fingerprint.AgentFingerprint{
			AgentName: "test",
		},
		Request: &capture.CapturedRequest{
			Method:  "POST",
			URL:     "https://api.openai.com/v1/chat/completions",
			Headers: map[string]string{"Content-Type": "application/json"},
			Body:    []byte(`{"model":"gpt-4"}`),
		},
		Response: &capture.CapturedResponse{
			StatusCode: 200,
		},
	}

	ctx := context.Background()
	result, err := engine.Replay(ctx, cap)
	require.NoError(t, err)

	assert.Equal(t, "cap-1", result.CaptureID)
	assert.NotNil(t, result.ReplayResponse)
	assert.Equal(t, 200, result.ReplayResponse.StatusCode)
	assert.True(t, result.Matched)
}

func TestReplayEngine_DryRun(t *testing.T) {
	config := &replay.Config{
		SessionID: "test-session",
		DryRun:    true,
	}

	engine := replay.NewEngine(config)

	cap := &capture.PromptCapture{
		ID:        "cap-1",
		Timestamp: time.Now(),
		Fingerprint: &fingerprint.AgentFingerprint{
			AgentName: "test",
		},
		Request: &capture.CapturedRequest{
			Method: "POST",
			URL:    "https://api.openai.com/v1/chat",
			Body:   []byte(`{}`),
		},
		Response: &capture.CapturedResponse{
			StatusCode: 200,
		},
	}

	ctx := context.Background()
	result, err := engine.Replay(ctx, cap)
	require.NoError(t, err)

	// Dry run should not have a replay response
	assert.Nil(t, result.ReplayResponse)
	assert.Empty(t, result.Error)
}

func TestReplayEngine_SessionWithTiming(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := &replay.Config{
		SessionID:        "test-session",
		TargetURL:        server.URL,
		TimingMultiplier: 100, // 100x speed (near instant)
	}

	engine := replay.NewEngine(config)

	now := time.Now()
	captures := []*capture.PromptCapture{
		{
			ID:          "cap-1",
			Timestamp:   now,
			Fingerprint: &fingerprint.AgentFingerprint{AgentName: "test"},
			Request:     &capture.CapturedRequest{Method: "POST", URL: server.URL},
			Response:    &capture.CapturedResponse{StatusCode: 200},
		},
		{
			ID:          "cap-2",
			Timestamp:   now.Add(100 * time.Millisecond),
			Fingerprint: &fingerprint.AgentFingerprint{AgentName: "test"},
			Request:     &capture.CapturedRequest{Method: "POST", URL: server.URL},
			Response:    &capture.CapturedResponse{StatusCode: 200},
		},
		{
			ID:          "cap-3",
			Timestamp:   now.Add(200 * time.Millisecond),
			Fingerprint: &fingerprint.AgentFingerprint{AgentName: "test"},
			Request:     &capture.CapturedRequest{Method: "POST", URL: server.URL},
			Response:    &capture.CapturedResponse{StatusCode: 200},
		},
	}

	ctx := context.Background()
	results, err := engine.ReplaySession(ctx, captures)
	require.NoError(t, err)

	assert.Len(t, results, 3)
	assert.Equal(t, 3, requestCount)

	// All should be matched
	for _, r := range results {
		assert.True(t, r.Matched)
	}
}

func TestTiming_CalculateDelay(t *testing.T) {
	timing := replay.NewTiming(2.0) // 2x speed

	prev := time.Now()
	current := prev.Add(1 * time.Second)

	delay := timing.CalculateDelay(prev, current)

	// At 2x speed, 1 second delay should become 500ms
	assert.Equal(t, 500*time.Millisecond, delay)
}

func TestTiming_Presets(t *testing.T) {
	assert.Equal(t, 1.0, replay.GetPreset("realtime"))
	assert.Equal(t, 2.0, replay.GetPreset("fast"))
	assert.Equal(t, 5.0, replay.GetPreset("faster"))
	assert.Equal(t, 100.0, replay.GetPreset("instant"))
	assert.Equal(t, 1.0, replay.GetPreset("unknown")) // default
}

func TestValidateSequence(t *testing.T) {
	t.Run("all matched", func(t *testing.T) {
		results := []*replay.Result{
			{CaptureID: "1", Matched: true},
			{CaptureID: "2", Matched: true},
		}
		assert.NoError(t, replay.ValidateSequence(results))
	})

	t.Run("with error", func(t *testing.T) {
		results := []*replay.Result{
			{CaptureID: "1", Matched: true},
			{CaptureID: "2", Error: "connection refused"},
		}
		err := replay.ValidateSequence(results)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "connection refused")
	})

	t.Run("status mismatch", func(t *testing.T) {
		results := []*replay.Result{
			{CaptureID: "1", Matched: false},
		}
		err := replay.ValidateSequence(results)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "status mismatch")
	})
}
