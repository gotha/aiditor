package integration

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gotha/aiditor/internal/fingerprint"
	"github.com/gotha/aiditor/internal/proxy"
)

func TestProxyCapture_HTTPRequest(t *testing.T) {
	// Create a mock backend server
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"test-123","choices":[{"message":{"content":"Hello!"}}]}`))
	}))
	defer backend.Close()

	// Create interceptor
	interceptor := proxy.NewInterceptor(100)

	// Collect captures
	var captures []*proxy.Capture
	go func() {
		for cap := range interceptor.Captures() {
			captures = append(captures, cap)
		}
	}()

	// Simulate a request through the interceptor
	req, _ := http.NewRequest("POST", backend.URL+"/v1/chat/completions", 
		bytes.NewReader([]byte(`{"model":"gpt-4","messages":[{"role":"user","content":"hi"}]}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "TestAgent/1.0")

	// Create fingerprint
	fp := &fingerprint.AgentFingerprint{
		AgentName: "test-agent",
	}

	// Handle request
	err := interceptor.HandleRequest(req, fp)
	require.NoError(t, err)

	// Make actual request to get response
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	// Handle response
	err = interceptor.HandleResponse(resp, req, fp)
	require.NoError(t, err)

	// Wait for capture to be processed
	time.Sleep(100 * time.Millisecond)

	// Verify capture
	assert.Len(t, captures, 1)
	if len(captures) > 0 {
		cap := captures[0]
		assert.Equal(t, "test-agent", cap.Fingerprint.AgentName)
		assert.Equal(t, "POST", cap.Request.Method)
		assert.Contains(t, cap.Request.URL, "/v1/chat/completions")
		assert.Equal(t, 200, cap.Response.StatusCode)
	}
}

func TestProxyCapture_RequestBodyPreserved(t *testing.T) {
	interceptor := proxy.NewInterceptor(100)

	originalBody := `{"model":"gpt-4","messages":[{"role":"user","content":"test"}]}`
	req, _ := http.NewRequest("POST", "https://api.example.com/v1/chat", 
		bytes.NewReader([]byte(originalBody)))
	req.Header.Set("Content-Type", "application/json")

	fp := &fingerprint.AgentFingerprint{AgentName: "test"}

	err := interceptor.HandleRequest(req, fp)
	require.NoError(t, err)

	// Verify body can still be read (was restored)
	body, err := io.ReadAll(req.Body)
	require.NoError(t, err)
	assert.Equal(t, originalBody, string(body))
}

func TestProxyCapture_ResponseBodyPreserved(t *testing.T) {
	interceptor := proxy.NewInterceptor(100)

	// Create mock response
	originalBody := `{"id":"123","choices":[]}`
	resp := &http.Response{
		StatusCode: 200,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader([]byte(originalBody))),
	}

	req, _ := http.NewRequest("POST", "https://api.example.com/v1/chat", nil)
	req.Header.Set("X-Aiditor-Capture-ID", "test-cap-1")

	fp := &fingerprint.AgentFingerprint{AgentName: "test"}

	err := interceptor.HandleResponse(resp, req, fp)
	require.NoError(t, err)

	// Verify body can still be read (was restored)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Equal(t, originalBody, string(body))
}

func TestDetector_IntegrationWithRegistry(t *testing.T) {
	registry := fingerprint.NewRegistry()
	err := registry.LoadFromDirectory("../../fingerprints")
	require.NoError(t, err)

	detector := fingerprint.NewDetector(registry)

	// Simulate multiple requests
	endpoints := []string{
		"api.cursor.sh",
		"api.augmentcode.com", 
		"api.openai.com",
		"unknown.example.com",
	}

	for _, ep := range endpoints {
		req, _ := http.NewRequest("POST", "https://"+ep+"/v1/chat", nil)
		req.Host = ep
		detector.Detect(req)
	}

	// Verify endpoints were tracked
	discovered := detector.GetEndpoints()
	assert.GreaterOrEqual(t, len(discovered), 4)

	// Verify agents were detected
	agents := detector.GetAgents()
	assert.GreaterOrEqual(t, len(agents), 1)
}
