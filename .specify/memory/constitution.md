<!--
SYNC IMPACT REPORT
==================
Version change: 0.0.0 → 1.0.0
Added sections:
  - Core Principles (6 principles)
  - Technology Stack
  - Code Quality Standards
  - Governance
Templates requiring updates: ✅ None (initial constitution)
Follow-up TODOs: None
-->

# Aiditor Constitution

## Core Principles

### I. Capture Accuracy (NON-NEGOTIABLE)
All captured prompts and responses MUST be exact byte-for-byte copies of the original data.
- No modification, truncation, or lossy compression allowed
- Captures MUST include full request/response headers and metadata
- Timestamp precision MUST be millisecond or better
- **Rationale**: Reverse engineering requires forensic-level accuracy; any alteration invalidates analysis.

### II. Human-Readable Output
All captured data MUST be exportable in human-readable formats.
- Primary formats: Markdown for reports, JSON for structured data
- Binary payloads MUST have human-readable representations (hex dumps, decoded content)
- Logs and captures MUST be greppable and diffable
- **Rationale**: Analysis and debugging require quick visual inspection without specialized tools.

### III. Replayability
Every capture MUST be replayable against the original or compatible endpoint.
- Captures MUST preserve sufficient context for replay (headers, auth tokens placeholder, timing)
- Replay tooling MUST support dry-run mode for verification
- Replay MUST produce deterministic results given same inputs
- **Rationale**: Verification of behavior and regression testing require exact reproduction.

### IV. LiteLLM-First Storage
LiteLLM is the primary storage and analysis layer; minimize custom storage.
- All captured prompts/responses MUST flow through LiteLLM proxy
- Use LiteLLM's built-in logging, usage tracking, and guardrails
- Custom storage limited to: capture metadata, agent fingerprints, replay configs
- **Rationale**: Leverage existing battle-tested infrastructure; avoid reinventing observability.

### V. Privacy by Design
Captures are for the user's own sessions only; no external transmission.
- MUST NOT capture or store credentials, API keys, or auth tokens in plaintext
- MUST NOT phone home or transmit captured data externally
- All storage MUST be local-first with explicit user consent for any sync
- **Rationale**: Users analyzing their own tools must trust the analyzer itself.

### VI. Agent Agnostic
Support multiple coding agents without tight coupling.
- Target agents: Cursor, Augment Code, GitHub Copilot, Windsurf, and others
- Agent detection MUST be fingerprint-based (endpoints, headers, patterns)
- Adding new agent support MUST NOT require changes to core capture logic
- **Rationale**: The coding agent landscape evolves rapidly; architecture must adapt.

## Technology Stack

**Language Selection:**
- **Go**: Network capture, proxy services, high-performance data pipeline
- **Python**: Analysis tooling, ML/AI components, scripting, LiteLLM integration

**Capture Methods:**
- Network proxy (mitmproxy-style) for HTTPS interception
- Wireshark/tshark integration for packet-level analysis
- Agent-specific hooks where available (plugin APIs, etc.)

**Output & Storage:**
- JSON for structured capture data
- Markdown for human-readable reports and analysis
- LiteLLM for prompt/response storage and analytics
- SQLite for local metadata and replay configs (if needed beyond LiteLLM)

## Code Quality Standards

**Linting & Static Analysis (MANDATORY):**
- Go: `golangci-lint` with strict preset (errcheck, govet, staticcheck, gosec)
- Python: `ruff` for linting, `mypy` for type checking

**Complexity Limits:**
- Cyclomatic complexity: MUST NOT exceed 15 per function
- Cognitive complexity: MUST NOT exceed 20 per function
- Functions exceeding limits MUST be refactored or require explicit justification

**Dead Code:**
- No dead code allowed in main branches
- Unused exports, unreachable code, and orphaned functions MUST be removed

**Testing:**
- Unit tests required for all business logic
- Integration tests required for capture → LiteLLM flow
- Test coverage reporting enabled (no hard threshold, but visible)

**Documentation:**
- README.md with setup and run instructions only
- Code comments for non-obvious logic
- No separate documentation files unless explicitly requested

## Governance

This constitution supersedes all other development practices for this project.

**Amendment Process:**
1. Propose change with rationale
2. Review impact on existing code and captures
3. Update constitution with version bump
4. Migrate any non-compliant code

**Compliance:**
- All code reviews MUST verify constitutional compliance
- Complexity exceptions MUST be documented in code comments
- New agent support MUST follow Agent Agnostic principle

**Version**: 1.0.0 | **Ratified**: 2026-04-19 | **Last Amended**: 2026-04-19
