# Tasks: Agent Prompt Capture & Analysis System

**Input**: Design documents from `specs/001-agent-capture-system/`
**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅

**Organization**: Tasks grouped by user story for independent implementation and testing.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: User story this task belongs to (US1-US5)
- Exact file paths included in descriptions

---

## Phase 1: Setup (Project Infrastructure)

**Purpose**: Go project initialization and tooling setup

- [x] T001 Initialize Go module with `go mod init github.com/gotha/aiditor`
- [x] T002 Create project directory structure per plan.md in cmd/, internal/, fingerprints/, tests/
- [x] T003 [P] Create .golangci.yml with strict preset (errcheck, govet, staticcheck, gosec)
- [x] T004 [P] Create Makefile with build, test, lint targets
- [x] T005 [P] Create .gitignore for Go project
- [x] T006 Add core dependencies: goproxy, cobra, zerolog, go-sqlite3, testify

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure required by ALL user stories

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T007 Implement config management in internal/config/config.go (YAML config loading)
- [x] T008 [P] Implement base CLI structure with cobra in cmd/aiditor/main.go
- [x] T009 [P] Create SQLite database schema in internal/capture/schema.sql
- [x] T010 Implement database initialization in internal/capture/store.go
- [x] T011 [P] Implement zerolog logging setup in internal/config/logging.go
- [x] T012 Implement TLS certificate generation in internal/proxy/tls.go
- [x] T013 Create CA install command in cmd/aiditor/cmd/ca.go

**Checkpoint**: Foundation ready - user story implementation can begin

---

## Phase 3: User Story 1 - Discover Agent Endpoints (Priority: P1) 🎯 MVP

**Goal**: Identify which endpoints a coding agent communicates with

**Independent Test**: Run `aiditor start`, use a coding agent, run `aiditor status` to see discovered endpoints

### Implementation for User Story 1

- [x] T014 [P] [US1] Create EndpointPattern model in internal/fingerprint/patterns.go
- [x] T015 [P] [US1] Create FingerprintDefinition model in internal/fingerprint/registry.go
- [x] T016 [US1] Implement YAML fingerprint loader in internal/fingerprint/registry.go
- [x] T017 [P] [US1] Create cursor.yaml fingerprint in fingerprints/cursor.yaml
- [x] T018 [P] [US1] Create augment.yaml fingerprint in fingerprints/augment.yaml
- [x] T019 [P] [US1] Create copilot.yaml fingerprint in fingerprints/copilot.yaml
- [x] T020 [US1] Implement agent detector in internal/fingerprint/detector.go
- [x] T021 [US1] Implement basic MITM proxy in internal/proxy/proxy.go
- [x] T022 [US1] Implement request interceptor in internal/proxy/interceptor.go
- [x] T023 [US1] Add `aiditor start` command in cmd/aiditor/cmd/start.go
- [x] T024 [US1] Add `aiditor status` command in cmd/aiditor/cmd/status.go
- [x] T025 [US1] Add `aiditor fingerprint list` command in cmd/aiditor/cmd/fingerprint.go

**Checkpoint**: Can start proxy, detect agents, view discovered endpoints

---

## Phase 4: User Story 2 - Capture Agent Prompts (Priority: P1)

**Goal**: Capture all prompts/responses with byte-level accuracy

**Independent Test**: Start capture, use agent, export captures, verify byte-accuracy via checksums

### Implementation for User Story 2

- [x] T026 [P] [US2] Create CaptureSession model in internal/capture/capture.go
- [x] T027 [P] [US2] Create PromptCapture model in internal/capture/capture.go
- [x] T028 [P] [US2] Create CapturedRequest/CapturedResponse models in internal/capture/capture.go
- [x] T029 [US2] Implement SHA256 checksum verification in internal/capture/checksum.go
- [x] T030 [US2] Implement credential redactor in internal/redact/redactor.go
- [x] T031 [US2] Implement capture storage (SQLite) in internal/capture/store.go
- [x] T032 [US2] Integrate capture with proxy interceptor in internal/proxy/interceptor.go
- [x] T033 [US2] Implement streaming response handler in internal/proxy/interceptor.go
- [x] T034 [US2] Add `aiditor capture list` command in cmd/aiditor/cmd/capture.go
- [x] T035 [P] [US2] Implement JSON exporter in internal/export/json.go
- [x] T036 [P] [US2] Implement Markdown exporter in internal/export/markdown.go
- [x] T037 [US2] Add `aiditor capture export` command in cmd/aiditor/cmd/capture.go
- [x] T038 [US2] Add `aiditor stop` command in cmd/aiditor/cmd/stop.go

**Checkpoint**: Can capture prompts, verify checksums, export to JSON/Markdown

---

## Phase 5: User Story 3 - Route Captures to LiteLLM (Priority: P1)

**Goal**: Forward all captures to LiteLLM for tracking and guardrails

**Independent Test**: Capture prompts, verify they appear in LiteLLM dashboard with usage stats

### Implementation for User Story 3

- [x] T039 [P] [US3] Create LiteLLM client in internal/litellm/client.go
- [x] T040 [US3] Implement capture forwarder in internal/litellm/forwarder.go
- [x] T041 [US3] Implement local buffer sync in internal/litellm/sync.go
- [x] T042 [US3] Add LiteLLM health check to `aiditor status` in cmd/aiditor/cmd/status.go
- [x] T043 [US3] Integrate LiteLLM forwarding with capture flow in internal/capture/store.go
- [x] T044 [US3] Add `aiditor capture sync` command in cmd/aiditor/cmd/capture.go

**Checkpoint**: Captures flow to LiteLLM, buffered when unavailable, sync on reconnect

---

## Phase 6: User Story 4 - Replay Captured Sessions (Priority: P2)

**Goal**: Replay sessions for comparison and regression testing

**Independent Test**: Capture session, replay with dry-run, verify request sequence matches

### Implementation for User Story 4

- [x] T045 [P] [US4] Create ReplayConfig model in internal/replay/replay.go
- [x] T046 [US4] Implement replay engine in internal/replay/replay.go
- [x] T047 [US4] Implement timing control in internal/replay/timing.go
- [x] T048 [US4] Implement dry-run mode in internal/replay/replay.go
- [x] T049 [US4] Add `aiditor replay` command in cmd/aiditor/cmd/replay.go
- [x] T050 [US4] Store replay responses for comparison in internal/replay/replay.go

**Checkpoint**: Can replay sessions with timing control, dry-run, and response comparison

---

## Phase 7: User Story 5 - Fingerprint New Agents (Priority: P2)

**Goal**: Add new agent support without code changes

**Independent Test**: Create fingerprint YAML, add it, verify new agent detected

### Implementation for User Story 5

- [x] T051 [P] [US5] Create _template.yaml fingerprint template in fingerprints/_template.yaml
- [x] T052 [US5] Implement fingerprint validation in internal/fingerprint/registry.go
- [x] T053 [US5] Add `aiditor fingerprint add` command in cmd/aiditor/cmd/fingerprint.go
- [x] T054 [US5] Handle "unknown agent" captures in internal/fingerprint/detector.go
- [x] T055 [US5] Add fingerprint export from unknown captures in cmd/aiditor/cmd/fingerprint.go

**Checkpoint**: Can add new agents via YAML, unknown agents captured with full metadata

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Quality improvements across all user stories

- [x] T056 [P] Add unit tests for fingerprint detection in tests/unit/fingerprint_test.go
- [x] T057 [P] Add unit tests for capture storage in tests/unit/capture_test.go
- [x] T058 [P] Add unit tests for redaction in tests/unit/redact_test.go
- [x] T059 [P] Add unit tests for export in tests/unit/export_test.go
- [x] T060 Add integration test for proxy capture flow in tests/integration/proxy_test.go
- [x] T061 Add integration test for LiteLLM sync in tests/integration/litellm_test.go
- [x] T062 Add integration test for replay in tests/integration/replay_test.go
- [x] T063 [P] Run golangci-lint and fix all issues
- [x] T064 [P] Add README.md with setup and usage instructions
- [x] T065 Validate quickstart.md scenarios work end-to-end

---

## Dependencies & Execution Order

### Phase Dependencies

```
Phase 1 (Setup) ─────────────────────────────────────────────┐
                                                              │
Phase 2 (Foundational) ◄─────────────────────────────────────┘
    │
    ├──► Phase 3 (US1: Discover) ──────────────────┐
    │                                               │
    ├──► Phase 4 (US2: Capture) ◄──────────────────┤ (US2 extends US1 proxy)
    │                                               │
    ├──► Phase 5 (US3: LiteLLM) ◄──────────────────┤ (US3 extends US2 capture)
    │                                               │
    ├──► Phase 6 (US4: Replay) ◄───────────────────┤ (US4 uses US2 captures)
    │                                               │
    └──► Phase 7 (US5: Fingerprint) ◄──────────────┘ (US5 extends US1 detection)
                                                    │
Phase 8 (Polish) ◄──────────────────────────────────┘
```

### User Story Dependencies

| Story | Depends On | Can Start After |
|-------|------------|-----------------|
| US1 (Discover) | Foundational | Phase 2 complete |
| US2 (Capture) | US1 | T022 (interceptor) complete |
| US3 (LiteLLM) | US2 | T031 (storage) complete |
| US4 (Replay) | US2 | T031 (storage) complete |
| US5 (Fingerprint) | US1 | T020 (detector) complete |

### Parallel Opportunities

**Within Phase 1 (Setup)**:
- T003, T004, T005 can run in parallel

**Within Phase 2 (Foundational)**:
- T008, T009, T011 can run in parallel

**Within US1**:
- T014, T015 (models) in parallel
- T017, T018, T019 (fingerprints) in parallel

**Within US2**:
- T026, T027, T028 (models) in parallel
- T035, T036 (exporters) in parallel

**Within Phase 8 (Polish)**:
- T056, T057, T058, T059 (unit tests) in parallel

---

## Implementation Strategy

### MVP First (US1 + US2 + US3)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: US1 (Discover) → Can see agent endpoints
4. Complete Phase 4: US2 (Capture) → Can capture and export prompts
5. Complete Phase 5: US3 (LiteLLM) → Captures flow to LiteLLM
6. **STOP and VALIDATE**: Full capture → LiteLLM flow works

### Incremental After MVP

7. Add Phase 6: US4 (Replay) → Session replay capability
8. Add Phase 7: US5 (Fingerprint) → Easy new agent support
9. Add Phase 8: Polish → Tests, docs, cleanup

---

## Notes

- Total tasks: 65
- MVP tasks (US1-US3): 44
- All P1 stories should be completed before P2 stories
- Each user story has an independent test checkpoint
- Commit after each logical task group
