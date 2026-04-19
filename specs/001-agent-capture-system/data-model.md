# Data Model: Agent Prompt Capture & Analysis System

**Date**: 2026-04-19
**Phase**: 1 - Design

## Entities

### CaptureSession

A time-bounded collection of captures from one or more agents.

| Field | Type | Description |
|-------|------|-------------|
| id | UUID | Unique session identifier |
| started_at | Timestamp | Session start time (millisecond precision) |
| ended_at | Timestamp | Session end time (null if active) |
| status | Enum | `active`, `completed`, `exported` |
| agent_fingerprints | []AgentFingerprint | Agents detected during session |
| capture_count | Integer | Total captures in session |
| litellm_synced | Boolean | Whether all captures synced to LiteLLM |
| metadata | JSON | Arbitrary session metadata |

### PromptCapture

A single request-response pair with full context.

| Field | Type | Description |
|-------|------|-------------|
| id | UUID | Unique capture identifier |
| session_id | UUID | Parent session reference |
| sequence_num | Integer | Order within session |
| timestamp | Timestamp | Capture time (millisecond precision) |
| request | CapturedRequest | Full request data |
| response | CapturedResponse | Full response data (null if pending) |
| agent_fingerprint | AgentFingerprint | Identified agent |
| checksum | String | SHA256 of raw request+response bytes |
| litellm_id | String | LiteLLM tracking ID (null if not synced) |
| replay_count | Integer | Number of times replayed |

### CapturedRequest

Raw HTTP request with metadata.

| Field | Type | Description |
|-------|------|-------------|
| method | String | HTTP method |
| url | String | Full URL (with redacted query params) |
| headers | Map<String,String> | Headers (credentials redacted) |
| body | Bytes | Raw body (credentials redacted) |
| body_parsed | JSON | Parsed JSON body if applicable |
| content_type | String | Content-Type header value |
| size_bytes | Integer | Original body size |

### CapturedResponse

Raw HTTP response with metadata.

| Field | Type | Description |
|-------|------|-------------|
| status_code | Integer | HTTP status code |
| headers | Map<String,String> | Response headers |
| body | Bytes | Raw body |
| body_parsed | JSON | Parsed JSON body if applicable |
| content_type | String | Content-Type header value |
| size_bytes | Integer | Body size |
| duration_ms | Integer | Time to first byte |
| is_streaming | Boolean | Whether SSE/chunked response |
| chunks | []StreamChunk | Individual chunks if streaming |

### StreamChunk

Single chunk from a streaming response.

| Field | Type | Description |
|-------|------|-------------|
| sequence | Integer | Chunk order |
| timestamp | Timestamp | Chunk receive time |
| data | Bytes | Chunk content |
| event_type | String | SSE event type if applicable |

### AgentFingerprint

Full identification of a coding agent.

| Field | Type | Description |
|-------|------|-------------|
| agent_name | String | Agent identifier (e.g., "cursor") |
| agent_version | String | Detected version (e.g., "0.45.2") |
| agent_mode | String | Operating mode (e.g., "agent", "chat") |
| model | String | LLM model being used |
| config_hash | String | Hash of detected configuration |
| endpoints | []String | Endpoints contacted |
| first_seen | Timestamp | First detection time |
| raw_indicators | JSON | Raw detection data |

### ReplayConfig

Settings for replaying a session.

| Field | Type | Description |
|-------|------|-------------|
| id | UUID | Config identifier |
| session_id | UUID | Session to replay |
| target_url | String | Override endpoint URL |
| timing_multiplier | Float | Speed factor (1.0 = original timing) |
| dry_run | Boolean | Validate without sending |
| auth_override | String | Replacement auth token |
| created_at | Timestamp | Config creation time |

### FingerprintDefinition

YAML-loaded agent detection rules.

| Field | Type | Description |
|-------|------|-------------|
| name | String | Agent identifier |
| version_pattern | Regex | Version extraction pattern |
| endpoints | []EndpointPattern | URL patterns to match |
| headers | []HeaderPattern | Header patterns to match |
| model_extraction | ModelExtraction | How to extract model name |
| priority | Integer | Match priority (higher wins) |

## Relationships

```
CaptureSession 1──* PromptCapture
PromptCapture 1──1 CapturedRequest
PromptCapture 1──1 CapturedResponse
CapturedResponse 1──* StreamChunk
CaptureSession *──* AgentFingerprint
ReplayConfig *──1 CaptureSession
```

## State Transitions

### CaptureSession

```
[created] → active → completed → exported
                  ↘ active (reopen)
```

### PromptCapture Sync Status

```
[captured] → buffered → synced_to_litellm
                     ↘ sync_failed → retry → synced_to_litellm
```
