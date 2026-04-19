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

	"github.com/gotha/aiditor/internal/fingerprint"
	"github.com/gotha/aiditor/internal/litellm"
	"github.com/gotha/aiditor/internal/proxy"
)

func TestLiteLLMClient_Health(t *testing.T) {
	// Create mock LiteLLM server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/liveliness" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("I'm alive!"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := litellm.NewClient(server.URL, 5*time.Second)

	ctx := context.Background()
	health, err := client.Health(ctx)
	require.NoError(t, err)
	assert.Equal(t, "ok", health.Status)
}

func TestLiteLLMClient_HealthUnavailable(t *testing.T) {
	// Use invalid URL
	client := litellm.NewClient("http://localhost:99999", 1*time.Second)

	ctx := context.Background()
	_, err := client.Health(ctx)
	assert.Error(t, err)
}

func TestLiteLLMForwarder_ForwardChatCompletion(t *testing.T) {
	// Track received requests
	var receivedReq *litellm.ChatCompletionRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/liveliness" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.URL.Path == "/v1/chat/completions" {
			var req litellm.ChatCompletionRequest
			json.NewDecoder(r.Body).Decode(&req)
			receivedReq = &req

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(litellm.ChatCompletionResponse{
				ID:    "chatcmpl-123",
				Model: req.Model,
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := litellm.NewClient(server.URL, 5*time.Second)
	forwarder := litellm.NewForwarder(client, true)

	// Create a capture that looks like a chat completion
	capture := &proxy.Capture{
		ID: "cap-1",
		Fingerprint: &fingerprint.AgentFingerprint{
			AgentName:    "test-agent",
			AgentVersion: "1.0",
		},
		Request: &proxy.CapturedRequest{
			Method:      "POST",
			URL:         "https://api.openai.com/v1/chat/completions",
			ContentType: "application/json",
			Body:        []byte(`{"model":"gpt-4","messages":[{"role":"user","content":"hello"}]}`),
		},
		Response: &proxy.CapturedResponse{
			StatusCode: 200,
		},
	}

	ctx := context.Background()
	err := forwarder.Forward(ctx, capture)
	require.NoError(t, err)

	// Verify request was forwarded
	require.NotNil(t, receivedReq)
	assert.Equal(t, "gpt-4", receivedReq.Model)
	assert.Len(t, receivedReq.Messages, 1)
	assert.Equal(t, "user", receivedReq.Messages[0].Role)
	assert.Equal(t, "hello", receivedReq.Messages[0].Content)

	// Verify metadata was included
	assert.Equal(t, "cap-1", receivedReq.Metadata["aiditor_capture_id"])
	assert.Equal(t, "test-agent", receivedReq.Metadata["agent_name"])
}

func TestLiteLLMForwarder_BuffersWhenUnavailable(t *testing.T) {
	// Use invalid URL to simulate unavailable LiteLLM
	client := litellm.NewClient("http://localhost:99999", 1*time.Second)
	forwarder := litellm.NewForwarder(client, true)

	capture := &proxy.Capture{
		ID: "cap-1",
		Fingerprint: &fingerprint.AgentFingerprint{AgentName: "test"},
		Request: &proxy.CapturedRequest{
			Method:      "POST",
			URL:         "https://api.openai.com/v1/chat/completions",
			ContentType: "application/json",
			Body:        []byte(`{"model":"gpt-4","messages":[{"role":"user","content":"hi"}]}`),
		},
	}

	ctx := context.Background()
	err := forwarder.Forward(ctx, capture)
	
	// Should error but buffer the capture
	assert.Error(t, err)
	assert.Equal(t, 1, forwarder.BufferedCount())
}

func TestLiteLLMForwarder_SkipsNonChatRequests(t *testing.T) {
	client := litellm.NewClient("http://localhost:4000", 5*time.Second)
	forwarder := litellm.NewForwarder(client, true)

	// Non-JSON request
	capture := &proxy.Capture{
		ID:          "cap-1",
		Fingerprint: &fingerprint.AgentFingerprint{AgentName: "test"},
		Request: &proxy.CapturedRequest{
			Method:      "GET",
			URL:         "https://example.com/health",
			ContentType: "text/html",
			Body:        []byte(`<html></html>`),
		},
	}

	ctx := context.Background()
	err := forwarder.Forward(ctx, capture)
	
	// Should succeed (skip) without error
	assert.NoError(t, err)
	assert.Equal(t, 0, forwarder.BufferedCount())
}
