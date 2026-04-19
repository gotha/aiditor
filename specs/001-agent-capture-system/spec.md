# Feature Specification: Agent Prompt Capture & Analysis System

**Feature Branch**: `001-agent-capture-system`
**Created**: 2026-04-19
**Status**: Draft
**Input**: Capture and analyze prompts sent from coding agents (Cursor, Augment Code, etc.) to LLM backends, store in LiteLLM for usage tracking and guardrails.

## Clarifications

### Session 2026-04-19

- Q: What's the expected capture volume per session? → A: Unlimited capture, no artificial limits - storage optimization deferred
- Q: When LiteLLM proxy is unavailable, how should the system behave? → A: Buffer locally, auto-sync when LiteLLM available
- Q: How granularly should the system identify coding agents? → A: Full fingerprint (agent, version, mode, model, config hash)
- Q: How should the system handle API keys and auth tokens? → A: Redact and preserve placeholder (e.g., `Authorization: Bearer [REDACTED]`)
- Q: Where should the boundary between Go and Python services be? → A: Go only - proxy + capture + LiteLLM forwarding all in Go

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Discover Agent Endpoints (Priority: P1)

A security researcher wants to identify which endpoints a coding agent communicates with, so they can understand the agent's architecture and set up targeted capture.

**Why this priority**: Foundation for all capture - cannot capture without knowing where to capture from.

**Independent Test**: Run endpoint discovery against a single agent (e.g., Cursor), verify it outputs the LLM API endpoints being contacted.

**Acceptance Scenarios**:

1. **Given** a coding agent is running, **When** the user runs endpoint discovery, **Then** the system lists all LLM-related endpoints with protocol details (HTTPS, port, hostname)
2. **Given** the agent uses multiple endpoints, **When** discovery completes, **Then** all unique endpoints are listed with traffic frequency indicators
3. **Given** the agent encrypts traffic, **When** discovery runs, **Then** the system indicates TLS is in use and suggests interception setup

---

### User Story 2 - Capture Agent Prompts (Priority: P1)

A researcher wants to capture all prompts sent by a coding agent during a coding session, preserving exact content and metadata for later analysis.

**Why this priority**: Core functionality - the primary value proposition of the tool.

**Independent Test**: Start capture, perform coding actions in the agent, stop capture, verify captured prompts are byte-accurate and timestamped.

**Acceptance Scenarios**:

1. **Given** capture is configured for an agent, **When** the agent sends a prompt to the LLM, **Then** the full prompt (system, user, assistant messages) is captured with timestamp
2. **Given** capture is running, **When** the agent receives a response, **Then** the full response is captured and linked to the original prompt
3. **Given** a capture session, **When** the user exports captures, **Then** JSON and Markdown formats are available with all metadata preserved

---

### User Story 3 - Route Captures to LiteLLM (Priority: P1)

A researcher wants captured prompts to flow through LiteLLM proxy so they can leverage LiteLLM's usage tracking, cost analysis, and guardrails features.

**Why this priority**: Core architecture decision - LiteLLM-first storage per constitution.

**Independent Test**: Capture a prompt, verify it appears in LiteLLM's logs with correct model attribution and token counts.

**Acceptance Scenarios**:

1. **Given** LiteLLM proxy is configured, **When** a prompt is captured, **Then** it is automatically forwarded to LiteLLM with proper formatting
2. **Given** LiteLLM receives a prompt, **When** the researcher views LiteLLM dashboard, **Then** usage stats, token counts, and costs are visible
3. **Given** LiteLLM guardrails are configured, **When** a captured prompt violates rules, **Then** the violation is logged for analysis

---

### User Story 4 - Replay Captured Sessions (Priority: P2)

A researcher wants to replay a captured session against a different LLM or the same LLM at a later time to compare responses or verify behavior.

**Why this priority**: Enables comparative analysis and regression testing of agent behavior.

**Independent Test**: Load a captured session, replay it against a test endpoint, verify requests match original captures.

**Acceptance Scenarios**:

1. **Given** a captured session, **When** the user initiates replay, **Then** prompts are sent in original order with original timing (or accelerated)
2. **Given** replay mode, **When** responses are received, **Then** they are stored alongside original responses for comparison
3. **Given** replay with dry-run flag, **When** replay runs, **Then** no actual requests are sent but the sequence is validated

---

### User Story 5 - Fingerprint New Agents (Priority: P2)

A researcher wants to add support for a new coding agent without modifying core capture logic, by creating a fingerprint definition.

**Why this priority**: Supports Agent Agnostic principle - extensibility for new agents.

**Independent Test**: Create fingerprint file for a new agent, run discovery, verify agent is correctly identified.

**Acceptance Scenarios**:

1. **Given** a fingerprint definition file, **When** discovery runs, **Then** the new agent is recognized by its endpoint patterns and headers
2. **Given** an unknown agent, **When** capture runs, **Then** traffic is captured as "unknown agent" with full metadata for later fingerprinting
3. **Given** multiple agents running, **When** capture runs, **Then** traffic is correctly attributed to each agent based on fingerprints

---

### Edge Cases

- What happens when the agent uses certificate pinning? System must detect and guide user through bypass options.
- How does system handle WebSocket connections vs HTTP? Both protocols must be supported.
- What if LiteLLM is unavailable? Captures must be buffered locally and synced when available.
- How does system handle streaming responses (SSE)? Full stream must be captured and reassembled.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST intercept HTTPS traffic between coding agents and LLM API endpoints
- **FR-002**: System MUST preserve byte-accurate copies of all request and response payloads
- **FR-003**: System MUST timestamp all captures with millisecond precision
- **FR-004**: System MUST support TLS interception via MITM proxy with user-installed CA certificate
- **FR-005**: System MUST forward all captured prompts to LiteLLM proxy in compatible format
- **FR-006**: System MUST detect and identify coding agents via full fingerprint (agent name, version, mode, model, config hash)
- **FR-007**: System MUST support adding new agent fingerprints without code changes (config-only)
- **FR-008**: System MUST capture full conversation context (system prompt, user messages, assistant responses)
- **FR-009**: System MUST handle streaming responses (SSE/chunked) and reassemble complete responses
- **FR-010**: System MUST support WebSocket connections for agents that use them
- **FR-011**: System MUST export captures in JSON and Markdown formats
- **FR-012**: System MUST support session replay with configurable timing
- **FR-013**: System MUST buffer captures locally if LiteLLM is unavailable
- **FR-014**: System MUST redact API keys, auth tokens, and credentials with placeholders (e.g., `Authorization: Bearer [REDACTED]`)
- **FR-015**: System MUST run entirely locally with no external data transmission

### Key Entities

- **Capture Session**: A time-bounded collection of captures from one or more agents, with start/end times and metadata
- **Prompt Capture**: A single request-response pair including full payload, headers, timestamps, and agent attribution
- **Agent Fingerprint**: Full identification including agent name, version, mode, model being used, and config hash for exact session reproduction
- **Replay Configuration**: Settings for replaying a session (target endpoint, timing multiplier, dry-run flag)

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Captured prompts are byte-identical to original traffic (verified via checksum comparison)
- **SC-002**: Capture latency adds less than 50ms overhead to agent requests
- **SC-003**: 100% of captured prompts appear in LiteLLM logs when LiteLLM is available
- **SC-004**: New agent support can be added in under 30 minutes via fingerprint configuration
- **SC-005**: Replayed sessions produce request sequences identical to original captures
- **SC-006**: System successfully captures prompts from at least 3 different coding agents (Cursor, Augment Code, Copilot)
- **SC-007**: Streaming responses are fully reassembled with no data loss

## Assumptions

- Users have ability to install a custom CA certificate on their system for TLS interception
- Coding agents do not implement certificate pinning that cannot be bypassed
- LiteLLM is installed and configured separately by the user
- Users are capturing their own traffic (not intercepting third-party communications)
- Target agents communicate via standard HTTPS/WSS protocols (not custom binary protocols)
- Users have network-level access to intercept traffic (no corporate proxy interference)
- No artificial limits on capture volume - system captures everything, storage optimization is user's responsibility
- Implementation is Go-only for proxy, capture, and LiteLLM forwarding (Python reserved for future ML/analysis features if needed)
