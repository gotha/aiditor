package unit

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/gotha/aiditor/internal/redact"
)

func TestRedactor_RedactHeaders(t *testing.T) {
	r := redact.DefaultRedactor()

	tests := []struct {
		name    string
		headers map[string]string
		want    map[string]string
	}{
		{
			name:    "authorization bearer",
			headers: map[string]string{"Authorization": "Bearer sk-abc123"},
			want:    map[string]string{"Authorization": "Bearer [REDACTED]"},
		},
		{
			name:    "authorization basic",
			headers: map[string]string{"Authorization": "Basic dXNlcjpwYXNz"},
			want:    map[string]string{"Authorization": "Basic [REDACTED]"},
		},
		{
			name:    "api key header",
			headers: map[string]string{"X-API-Key": "secret-key-123"},
			want:    map[string]string{"X-API-Key": "[REDACTED]"},
		},
		{
			name:    "cookie",
			headers: map[string]string{"Cookie": "session=abc123"},
			want:    map[string]string{"Cookie": "[REDACTED]"},
		},
		{
			name:    "safe header",
			headers: map[string]string{"Content-Type": "application/json"},
			want:    map[string]string{"Content-Type": "application/json"},
		},
		{
			name: "mixed headers",
			headers: map[string]string{
				"Authorization": "Bearer sk-test",
				"Content-Type":  "application/json",
				"X-Request-ID":  "req-123",
			},
			want: map[string]string{
				"Authorization": "Bearer [REDACTED]",
				"Content-Type":  "application/json",
				"X-Request-ID":  "req-123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.RedactHeaders(tt.headers)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestRedactor_RedactBody(t *testing.T) {
	r := redact.DefaultRedactor()

	tests := []struct {
		name string
		body string
		want string
	}{
		{
			name: "api key in json",
			body: `{"api_key": "sk-secret123", "model": "gpt-4"}`,
			want: `{"api_key": "[REDACTED]", "model": "gpt-4"}`,
		},
		{
			name: "openai key pattern",
			body: `{"key": "sk-abcdefghijklmnopqrstuvwxyz"}`,
			want: `{"key": "[REDACTED]"}`,
		},
		{
			name: "anthropic key pattern",
			body: `{"key": "sk-ant-api03-abcdefghijklmnopqrstuvwxyz"}`,
			want: `{"key": "[REDACTED]"}`,
		},
		{
			name: "no sensitive data",
			body: `{"model": "gpt-4", "messages": []}`,
			want: `{"model": "gpt-4", "messages": []}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.RedactBody([]byte(tt.body))
			assert.Equal(t, tt.want, string(got))
		})
	}
}

func TestRedactor_RedactURL(t *testing.T) {
	r := redact.DefaultRedactor()

	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "api key in query",
			url:  "https://api.example.com?key=secret123&model=gpt-4",
			want: "https://api.example.com?key=[REDACTED]&model=gpt-4",
		},
		{
			name: "token in query",
			url:  "https://api.example.com?token=abc123",
			want: "https://api.example.com?token=[REDACTED]",
		},
		{
			name: "no sensitive params",
			url:  "https://api.example.com?model=gpt-4&stream=true",
			want: "https://api.example.com?model=gpt-4&stream=true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.RedactURL(tt.url)
			assert.Equal(t, tt.want, got)
		})
	}
}
