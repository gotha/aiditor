# Research: Agent Prompt Capture & Analysis System

**Date**: 2026-04-19
**Phase**: 0 - Research

## Technology Decisions

### 1. MITM Proxy Library

**Decision**: Use `github.com/elazarl/goproxy`

**Rationale**:
- Pure Go implementation, no CGO dependencies
- Mature library with active maintenance
- Built-in HTTPS interception support
- Extensible handler chain for request/response modification
- Used in production by many security tools

**Alternatives Considered**:
- `mitmproxy` (Python) - Rejected: Go-only architecture decision
- `github.com/google/martian` - Rejected: More complex API, less documentation
- Custom net/http proxy - Rejected: Significant effort to implement TLS interception

### 2. LiteLLM Integration

**Decision**: Direct HTTP client to LiteLLM proxy API

**Rationale**:
- LiteLLM exposes standard OpenAI-compatible API
- No official Go SDK, but API is simple REST
- Use standard `net/http` with retry logic
- Forward captured prompts as if they're new requests to track in LiteLLM

**Integration Pattern**:
1. Capture original request/response
2. Store locally with metadata
3. Forward to LiteLLM `/chat/completions` endpoint with captured data
4. LiteLLM handles logging, usage tracking, guardrails

### 3. Local Buffer Storage

**Decision**: SQLite with `github.com/mattn/go-sqlite3`

**Rationale**:
- Single file database, no server needed
- ACID transactions for capture integrity
- Good query performance for replay lookups
- CGO dependency acceptable (widely used, stable)

**Alternative Considered**:
- BoltDB/bbolt - Rejected: Less flexible querying for replay scenarios
- JSON files - Rejected: Poor performance for large capture volumes

### 4. Agent Fingerprinting

**Decision**: YAML-based fingerprint definitions with pattern matching

**Rationale**:
- Human-readable and editable
- No code changes needed for new agents
- Supports multiple match criteria (endpoints, headers, user-agent patterns)
- Easy to version control and share

**Fingerprint Schema**:
```yaml
name: cursor
version_pattern: "Cursor/([0-9.]+)"
endpoints:
  - pattern: "api.cursor.sh"
  - pattern: "api2.cursor.sh"
headers:
  - name: "User-Agent"
    pattern: "Cursor.*"
  - name: "X-Cursor-*"
    pattern: ".*"
model_extraction:
  location: body
  json_path: "$.model"
```

### 5. Credential Redaction

**Decision**: Regex-based pattern matching with configurable rules

**Rationale**:
- Flexible pattern definitions
- Can redact headers, body content, URLs
- Preserves structure with `[REDACTED]` placeholders
- Rules can be extended without code changes

**Default Redaction Patterns**:
- `Authorization: Bearer [REDACTED]`
- `X-API-Key: [REDACTED]`
- `api_key` JSON fields
- URL query parameters: `?key=`, `?token=`

### 6. CLI Framework

**Decision**: `github.com/spf13/cobra`

**Rationale**:
- De-facto standard for Go CLI applications
- Built-in help generation
- Subcommand support for complex workflows
- Good integration with `viper` for configuration

**CLI Structure**:
```
aiditor start [--port 8080] [--litellm-url http://...]  # Start proxy
aiditor stop                                             # Stop proxy
aiditor status                                           # Show status
aiditor capture list [--session ID]                      # List captures
aiditor capture export [--format json|md] [--session ID] # Export
aiditor replay [--session ID] [--target URL] [--dry-run] # Replay
aiditor fingerprint list                                  # List agents
aiditor fingerprint add <file>                           # Add new
```

### 7. Logging

**Decision**: `github.com/rs/zerolog`

**Rationale**:
- Zero-allocation JSON logging
- Structured logging for machine parsing
- Human-readable console output option
- Minimal performance overhead

## Best Practices Applied

### Go Project Standards
- Follow standard Go project layout (`cmd/`, `internal/`)
- Use `go mod` for dependency management
- Enforce `golangci-lint` with strict preset
- Table-driven tests with `testify`

### Proxy Security
- Generate unique CA certificate per installation
- Clear instructions for CA installation
- Warn user about security implications
- No default proxy for system traffic (explicit opt-in)

### Data Integrity
- SHA256 checksum for every capture
- Atomic file writes with temp + rename
- Transaction-based SQLite operations
- Verification on replay

## Open Questions (Resolved)

| Question | Resolution |
|----------|------------|
| Go vs Python boundary | Go-only for core system |
| Capture volume limits | No artificial limits |
| Agent identification granularity | Full fingerprint |
| Credential handling | Redact with placeholders |
| LiteLLM unavailability | Buffer locally, auto-sync |
