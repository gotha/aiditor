-- Schema for aiditor local buffer storage

-- Capture sessions
CREATE TABLE IF NOT EXISTS capture_sessions (
    id TEXT PRIMARY KEY,
    name TEXT,
    started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ended_at DATETIME,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'completed', 'exported')),
    capture_count INTEGER NOT NULL DEFAULT 0,
    litellm_synced INTEGER NOT NULL DEFAULT 0,
    metadata TEXT -- JSON
);

-- Agent fingerprints detected in sessions
CREATE TABLE IF NOT EXISTS agent_fingerprints (
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL,
    agent_name TEXT NOT NULL,
    agent_version TEXT,
    agent_mode TEXT,
    model TEXT,
    config_hash TEXT,
    endpoints TEXT, -- JSON array
    first_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    raw_indicators TEXT, -- JSON
    FOREIGN KEY (session_id) REFERENCES capture_sessions(id) ON DELETE CASCADE
);

-- Individual prompt captures
CREATE TABLE IF NOT EXISTS prompt_captures (
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL,
    fingerprint_id TEXT,
    sequence_num INTEGER NOT NULL,
    timestamp DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    checksum TEXT NOT NULL,
    litellm_id TEXT,
    litellm_synced INTEGER NOT NULL DEFAULT 0,
    replay_count INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (session_id) REFERENCES capture_sessions(id) ON DELETE CASCADE,
    FOREIGN KEY (fingerprint_id) REFERENCES agent_fingerprints(id) ON DELETE SET NULL
);

-- Captured requests
CREATE TABLE IF NOT EXISTS captured_requests (
    id TEXT PRIMARY KEY,
    capture_id TEXT NOT NULL UNIQUE,
    method TEXT NOT NULL,
    url TEXT NOT NULL,
    headers TEXT NOT NULL, -- JSON
    body BLOB,
    body_parsed TEXT, -- JSON (if applicable)
    content_type TEXT,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (capture_id) REFERENCES prompt_captures(id) ON DELETE CASCADE
);

-- Captured responses
CREATE TABLE IF NOT EXISTS captured_responses (
    id TEXT PRIMARY KEY,
    capture_id TEXT NOT NULL UNIQUE,
    status_code INTEGER NOT NULL,
    headers TEXT NOT NULL, -- JSON
    body BLOB,
    body_parsed TEXT, -- JSON (if applicable)
    content_type TEXT,
    size_bytes INTEGER NOT NULL DEFAULT 0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    is_streaming INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (capture_id) REFERENCES prompt_captures(id) ON DELETE CASCADE
);

-- Streaming response chunks (for SSE/chunked responses)
CREATE TABLE IF NOT EXISTS stream_chunks (
    id TEXT PRIMARY KEY,
    response_id TEXT NOT NULL,
    sequence INTEGER NOT NULL,
    timestamp DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    data BLOB NOT NULL,
    event_type TEXT,
    FOREIGN KEY (response_id) REFERENCES captured_responses(id) ON DELETE CASCADE
);

-- Replay configurations
CREATE TABLE IF NOT EXISTS replay_configs (
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL,
    target_url TEXT,
    timing_multiplier REAL NOT NULL DEFAULT 1.0,
    dry_run INTEGER NOT NULL DEFAULT 0,
    auth_override TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (session_id) REFERENCES capture_sessions(id) ON DELETE CASCADE
);

-- Indexes for common queries
CREATE INDEX IF NOT EXISTS idx_captures_session ON prompt_captures(session_id);
CREATE INDEX IF NOT EXISTS idx_captures_timestamp ON prompt_captures(timestamp);
CREATE INDEX IF NOT EXISTS idx_captures_sync ON prompt_captures(litellm_synced);
CREATE INDEX IF NOT EXISTS idx_fingerprints_session ON agent_fingerprints(session_id);
CREATE INDEX IF NOT EXISTS idx_chunks_response ON stream_chunks(response_id);
