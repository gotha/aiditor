# Quickstart: Aiditor

## Prerequisites

- Go 1.22+
- LiteLLM running locally (or accessible URL)
- Coding agent to capture (Cursor, Augment Code, etc.)

## Installation

```bash
# Clone and build
git clone https://github.com/gotha/aiditor.git
cd aiditor
go build -o aiditor ./cmd/aiditor

# Or install directly
go install github.com/gotha/aiditor/cmd/aiditor@latest
```

## Initial Setup

### 1. Generate CA Certificate

```bash
# Generate and install CA certificate
aiditor ca install --generate

# This will:
# - Generate CA certificate at ~/.aiditor/ca.crt
# - Prompt to install to system trust store
# - macOS: Adds to Keychain
# - Linux: Adds to /usr/local/share/ca-certificates/
```

### 2. Configure Your Agent

Point your coding agent to use the proxy:

**Cursor**: Set in Settings → Network → Proxy: `http://localhost:8080`

**Augment Code**: Set environment variable `HTTPS_PROXY=http://localhost:8080`

**VS Code / Copilot**: Set `http.proxy` in settings.json

### 3. Start LiteLLM (if not running)

```bash
# Using Docker
docker run -p 4000:4000 ghcr.io/berriai/litellm:main

# Or pip
pip install litellm
litellm --port 4000
```

## Basic Usage

### Start Capturing

```bash
# Start proxy with defaults
aiditor start

# Start with custom LiteLLM URL
aiditor start --litellm-url http://litellm.local:4000

# Start with session name
aiditor start --session-name "cursor-analysis-001"
```

### Use Your Agent

Now use your coding agent normally. All LLM requests will be:
1. Captured with full context
2. Forwarded to the original endpoint
3. Logged to LiteLLM for analysis

### View Status

```bash
aiditor status
```

### Stop and Export

```bash
# Stop capturing
aiditor stop

# Export session to JSON
aiditor capture export --format json ./captures/session-001.json

# Export to Markdown
aiditor capture export --format markdown ./captures/session-001.md
```

## Replay Captures

```bash
# Dry run (validate without sending)
aiditor replay abc123-session --dry-run

# Replay against different endpoint
aiditor replay abc123-session --target http://localhost:11434/v1

# Replay at 2x speed
aiditor replay abc123-session --speed 2.0
```

## Adding New Agents

Create a YAML fingerprint file:

```yaml
# fingerprints/myagent.yaml
name: myagent
version_pattern: "MyAgent/([0-9.]+)"
endpoints:
  - pattern: "api.myagent.com"
  - pattern: "*.myagent.io"
headers:
  - name: "User-Agent"
    pattern: "MyAgent.*"
model_extraction:
  location: body
  json_path: "$.model"
```

Add to aiditor:

```bash
aiditor fingerprint add ./myagent.yaml
```

## Troubleshooting

### Certificate errors

```bash
# Regenerate CA
rm ~/.aiditor/ca.*
aiditor ca install --generate
```

### Agent not detected

```bash
# Check loaded fingerprints
aiditor fingerprint list

# Captures will show as "unknown" agent if no match
# Export and inspect to create new fingerprint
```

### LiteLLM connection issues

```bash
# Check status
aiditor status

# Captures are buffered locally and synced when available
# Force sync pending captures
aiditor capture sync
```
