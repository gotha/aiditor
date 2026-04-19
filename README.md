# Aiditor

Capture and analyze prompts sent from coding agents (Cursor, Augment Code, Copilot, etc.) to LLM backends.

## Prerequisites

- [Nix](https://nixos.org/download/) with flakes enabled
- [Docker](https://docs.docker.com/get-docker/) and Docker Compose (for LiteLLM)

## Setup

```bash
# Enter development shell (installs Go, just, golangci-lint, etc.)
nix develop

# Build the binary
just build

# Generate and install CA certificate
just ca-generate
```

Follow the printed instructions to install the CA certificate to your system trust store.

## Running LiteLLM

LiteLLM acts as a proxy to route captured prompts for logging and analysis.

```bash
# Copy and configure environment variables
cp .env.example .env
# Edit .env with your API keys

# Start LiteLLM
docker compose up -d

# View logs
docker compose logs -f litellm

# Stop
docker compose down
```

LiteLLM will be available at:
- API: `http://localhost:4000` (no authentication required for API calls)
- UI: `http://localhost:4000/ui` (login with key: `sk-aiditor`)

## Usage

### Start the proxy

```bash
just start
```

Or with custom options:

```bash
./build/aiditor start --port 8080 --litellm-url http://localhost:4000
```

### Configure your coding agent

Set your agent to use the proxy:

```bash
export HTTP_PROXY=http://127.0.0.1:8080
export HTTPS_PROXY=http://127.0.0.1:8080
export NODE_TLS_REJECT_UNAUTHORIZED=0
```

Or configure in the agent's settings (e.g., Cursor → Settings → Network → Proxy).

### View status

```bash
just status
```

### List fingerprints

```bash
just fingerprints
```

### Stop the proxy

Press `Ctrl+C` in the terminal running the proxy.

## Development

```bash
# Run linters
just lint

# Run tests
just test

# Format code
just fmt

# Full dev workflow (lint + test + build)
just dev
```

## Adding new agent fingerprints

Create a YAML file in `fingerprints/`:

```yaml
name: myagent
version_pattern: "MyAgent/([0-9.]+)"
priority: 100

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

Then run `./build/aiditor fingerprint list` to verify it loads.
