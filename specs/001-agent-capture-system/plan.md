# Implementation Plan: Agent Prompt Capture & Analysis System

**Branch**: `001-agent-capture-system` | **Date**: 2026-04-19 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `specs/001-agent-capture-system/spec.md`

## Summary

Build a Go-based MITM proxy that intercepts HTTPS traffic between coding agents (Cursor, Augment Code, Copilot, etc.) and LLM API endpoints. The system captures prompts/responses with byte-level accuracy, applies full agent fingerprinting, redacts credentials, and forwards all data to LiteLLM for storage and analysis. Includes local buffering for LiteLLM unavailability and session replay capabilities.

## Technical Context

**Language/Version**: Go 1.22+
**Primary Dependencies**: goproxy (MITM proxy), LiteLLM Go client, cobra (CLI), zerolog (logging)
**Storage**: LiteLLM (primary), SQLite (local buffer/metadata), JSON files (captures, fingerprints)
**Testing**: go test, testify, httptest for proxy testing
**Target Platform**: macOS, Linux (desktop/server)
**Project Type**: CLI tool + background proxy service
**Performance Goals**: <50ms capture latency overhead, unlimited throughput (no artificial limits)
**Constraints**: Local-only operation, no external data transmission, byte-accurate captures
**Scale/Scope**: Single user, unlimited capture sessions, multiple concurrent agents

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Implementation Approach |
|-----------|--------|------------------------|
| I. Capture Accuracy | ✅ Pass | Byte-for-byte copy via proxy, SHA256 checksums, millisecond timestamps |
| II. Human-Readable Output | ✅ Pass | JSON captures, Markdown exports, hex dumps for binary |
| III. Replayability | ✅ Pass | Full context preservation, timing metadata, dry-run mode |
| IV. LiteLLM-First Storage | ✅ Pass | All prompts flow through LiteLLM, local buffer only for failover |
| V. Privacy by Design | ✅ Pass | Credential redaction with placeholders, local-only, no phone home |
| VI. Agent Agnostic | ✅ Pass | YAML fingerprint definitions, pattern matching, no core changes for new agents |
| Code Quality: golangci-lint | ✅ Will enforce | Strict preset in CI |
| Code Quality: Complexity | ✅ Will enforce | Cyclomatic ≤15, Cognitive ≤20 |
| Code Quality: Testing | ✅ Will enforce | Unit + integration tests required |

## Project Structure

### Documentation (this feature)

```text
specs/001-agent-capture-system/
├── plan.md              # This file
├── research.md          # Phase 0: Technology research
├── data-model.md        # Phase 1: Entity definitions
├── quickstart.md        # Phase 1: Getting started guide
├── contracts/           # Phase 1: CLI and API contracts
└── tasks.md             # Phase 2: Implementation tasks
```

### Source Code (repository root)

```text
cmd/
└── aiditor/
    └── main.go              # CLI entrypoint

internal/
├── proxy/
│   ├── proxy.go             # MITM proxy core
│   ├── interceptor.go       # Request/response interception
│   └── tls.go               # TLS/certificate management
├── capture/
│   ├── capture.go           # Capture session management
│   ├── store.go             # Local buffer storage
│   └── checksum.go          # SHA256 verification
├── fingerprint/
│   ├── detector.go          # Agent detection logic
│   ├── registry.go          # Fingerprint definitions loader
│   └── patterns.go          # Pattern matching
├── redact/
│   └── redactor.go          # Credential redaction
├── litellm/
│   ├── client.go            # LiteLLM API client
│   ├── forwarder.go         # Capture forwarding
│   └── sync.go              # Buffer sync when available
├── replay/
│   ├── replay.go            # Session replay engine
│   └── timing.go            # Timing control
├── export/
│   ├── json.go              # JSON export
│   └── markdown.go          # Markdown export
└── config/
    └── config.go            # Configuration management

fingerprints/
├── cursor.yaml              # Cursor agent fingerprint
├── augment.yaml             # Augment Code fingerprint
├── copilot.yaml             # GitHub Copilot fingerprint
└── _template.yaml           # Template for new agents

tests/
├── integration/
│   ├── proxy_test.go        # End-to-end proxy tests
│   ├── litellm_test.go      # LiteLLM integration tests
│   └── replay_test.go       # Replay functionality tests
└── unit/
    ├── capture_test.go
    ├── fingerprint_test.go
    ├── redact_test.go
    └── export_test.go
```

**Structure Decision**: Standard Go project layout with `cmd/` for entrypoints and `internal/` for private packages. Fingerprints are external YAML files for easy addition of new agents without code changes (Agent Agnostic principle).

## Complexity Tracking

> No constitution violations requiring justification.
