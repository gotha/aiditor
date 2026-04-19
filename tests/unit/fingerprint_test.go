package unit

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gotha/aiditor/internal/fingerprint"
)

func TestEndpointPattern_Match(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		host    string
		want    bool
	}{
		{"exact match", "api.cursor.sh", "api.cursor.sh", true},
		{"exact no match", "api.cursor.sh", "api.other.com", false},
		{"wildcard prefix", "*.cursor.sh", "api.cursor.sh", true},
		{"wildcard prefix no match", "*.cursor.sh", "cursor.sh", false},
		{"wildcard suffix", "api.*", "api.cursor.sh", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fingerprint.EndpointPattern{Pattern: tt.pattern}
			require.NoError(t, p.Compile())
			assert.Equal(t, tt.want, p.Match(tt.host))
		})
	}
}

func TestHeaderPattern_Match(t *testing.T) {
	// The pattern uses glob-style wildcards: * matches anything
	// "Cursor*" should match "Cursor", "Cursor/1.0", etc.
	p := &fingerprint.HeaderPattern{Name: "User-Agent", Pattern: "Cursor*"}
	require.NoError(t, p.Compile())

	// After compile, * becomes .* in regex
	assert.True(t, p.MatchValue("Cursor/1.0"))
	assert.True(t, p.MatchValue("Cursor"))
	assert.True(t, p.MatchValue("CursorABC"))
	assert.False(t, p.MatchValue("Other/1.0"))
}

func TestRegistry_LoadFromDirectory(t *testing.T) {
	registry := fingerprint.NewRegistry()
	err := registry.LoadFromDirectory("../../fingerprints")
	require.NoError(t, err)

	// Should load at least the default fingerprints
	assert.GreaterOrEqual(t, registry.Count(), 3)

	// Check specific agents
	names := registry.List()
	assert.Contains(t, names, "cursor")
	assert.Contains(t, names, "augment")
	assert.Contains(t, names, "copilot")
}

func TestDetector_Detect(t *testing.T) {
	registry := fingerprint.NewRegistry()
	require.NoError(t, registry.LoadFromDirectory("../../fingerprints"))

	detector := fingerprint.NewDetector(registry)

	tests := []struct {
		name      string
		host      string
		userAgent string
		wantAgent string
	}{
		{"cursor by endpoint", "api.cursor.sh", "Mozilla/5.0", "cursor"},
		{"unknown agent", "api.unknown.com", "UnknownAgent/1.0", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("POST", "https://"+tt.host+"/v1/chat/completions", nil)
			req.Host = tt.host
			req.Header.Set("User-Agent", tt.userAgent)

			fp := detector.Detect(req)
			assert.Equal(t, tt.wantAgent, fp.AgentName)
		})
	}
}

func TestDefinition_ExtractVersion(t *testing.T) {
	def := &fingerprint.Definition{
		Name:           "cursor",
		VersionPattern: "Cursor/([0-9.]+)",
	}
	require.NoError(t, def.Compile())

	tests := []struct {
		input string
		want  string
	}{
		{"Cursor/0.45.2", "0.45.2"},
		{"Cursor/1.0", "1.0"},
		{"Mozilla/5.0 Cursor/0.45.2 Chrome", "0.45.2"},
		{"Other/1.0", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.want, def.ExtractVersion(tt.input))
		})
	}
}
