package unit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gotha/aiditor/internal/capture"
)

func TestNewSession(t *testing.T) {
	t.Run("with name", func(t *testing.T) {
		session := capture.NewSession("test-session")
		assert.Equal(t, "test-session", session.Name)
		assert.NotEmpty(t, session.ID)
		assert.Equal(t, capture.SessionActive, session.Status)
		assert.Nil(t, session.EndedAt)
	})

	t.Run("without name", func(t *testing.T) {
		session := capture.NewSession("")
		assert.NotEmpty(t, session.Name) // Auto-generated timestamp
		assert.NotEmpty(t, session.ID)
	})
}

func TestSession_End(t *testing.T) {
	session := capture.NewSession("test")
	assert.Nil(t, session.EndedAt)
	assert.Equal(t, capture.SessionActive, session.Status)

	session.End()
	assert.NotNil(t, session.EndedAt)
	assert.Equal(t, capture.SessionCompleted, session.Status)
}

func TestPromptCapture_Checksum(t *testing.T) {
	cap := capture.NewPromptCapture("session-1", 1, nil)
	cap.Request = &capture.CapturedRequest{
		Method: "POST",
		URL:    "https://api.example.com/v1/chat",
		Body:   []byte(`{"model":"gpt-4","messages":[{"role":"user","content":"hello"}]}`),
	}
	cap.Response = &capture.CapturedResponse{
		StatusCode: 200,
		Body:       []byte(`{"id":"123","choices":[{"message":{"content":"Hi!"}}]}`),
	}

	checksum := cap.ComputeChecksum()
	assert.NotEmpty(t, checksum)
	assert.Len(t, checksum, 64) // SHA256 hex

	// Verify checksum
	assert.True(t, cap.VerifyChecksum())

	// Modify and verify fails
	cap.Request.Body = []byte(`modified`)
	assert.False(t, cap.VerifyChecksum())
}

func TestStore(t *testing.T) {
	// Create temp directory for test
	tmpDir, err := os.MkdirTemp("", "aiditor-test-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	dbPath := filepath.Join(tmpDir, "test.db")
	store, err := capture.NewStore(dbPath)
	require.NoError(t, err)
	defer store.Close()

	assert.Equal(t, dbPath, store.Path())
	assert.NotNil(t, store.DB())
}

func TestComputeSHA256(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{
			name: "empty",
			data: []byte{},
			want: "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		},
		{
			name: "hello",
			data: []byte("hello"),
			want: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := capture.ComputeSHA256(tt.data)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestVerifySHA256(t *testing.T) {
	data := []byte("test data")
	checksum := capture.ComputeSHA256(data)

	assert.True(t, capture.VerifySHA256(data, checksum))
	assert.False(t, capture.VerifySHA256([]byte("other"), checksum))
}
