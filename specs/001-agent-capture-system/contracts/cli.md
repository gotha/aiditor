# CLI Contract: aiditor

**Version**: 1.0.0

## Global Flags

| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--config` | `-c` | string | `~/.aiditor/config.yaml` | Config file path |
| `--verbose` | `-v` | bool | false | Verbose output |
| `--json` | | bool | false | JSON output format |

## Commands

### `aiditor start`

Start the capture proxy.

```
aiditor start [flags]
```

| Flag | Short | Type | Default | Description |
|------|-------|------|---------|-------------|
| `--port` | `-p` | int | 8080 | Proxy listen port |
| `--litellm-url` | | string | `http://localhost:4000` | LiteLLM proxy URL |
| `--ca-cert` | | string | `~/.aiditor/ca.crt` | CA certificate path |
| `--ca-key` | | string | `~/.aiditor/ca.key` | CA private key path |
| `--fingerprints` | `-f` | string | `./fingerprints/` | Fingerprints directory |
| `--buffer-path` | | string | `~/.aiditor/buffer.db` | Local buffer database |
| `--session-name` | `-n` | string | auto-generated | Session name |

**Output** (success):
```
Proxy started on :8080
CA certificate: ~/.aiditor/ca.crt
Session: abc123-def456
LiteLLM: http://localhost:4000 (connected)
Loaded fingerprints: cursor, augment, copilot
```

**Exit codes**: 0 = success, 1 = port in use, 2 = LiteLLM unreachable (warning, continues)

---

### `aiditor stop`

Stop the running proxy.

```
aiditor stop [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--force` | bool | false | Force stop without sync |

**Output**: `Proxy stopped. Session abc123 completed. 142 captures synced.`

---

### `aiditor status`

Show proxy and session status.

```
aiditor status [flags]
```

**Output**:
```
Status: running
Port: 8080
Session: abc123-def456 (active, 2h 15m)
Captures: 142 (138 synced, 4 pending)
Agents: cursor (v0.45.2), augment (v1.2.3)
LiteLLM: connected
```

---

### `aiditor capture list`

List captured prompts.

```
aiditor capture list [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--session` | string | current | Session ID or name |
| `--agent` | string | all | Filter by agent |
| `--limit` | int | 50 | Max results |
| `--offset` | int | 0 | Pagination offset |

---

### `aiditor capture export`

Export captures to file.

```
aiditor capture export [flags] <output-path>
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--session` | string | current | Session ID |
| `--format` | string | json | Output format: `json`, `markdown` |
| `--include-response` | bool | true | Include response bodies |

---

### `aiditor replay`

Replay a capture session.

```
aiditor replay [flags] <session-id>
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--target` | string | original | Override target URL |
| `--speed` | float | 1.0 | Timing multiplier |
| `--dry-run` | bool | false | Validate only |
| `--auth` | string | | Replacement auth token |
| `--output` | string | | Save responses to file |

---

### `aiditor fingerprint list`

List loaded fingerprint definitions.

```
aiditor fingerprint list
```

---

### `aiditor fingerprint add`

Add a new fingerprint definition.

```
aiditor fingerprint add <yaml-file>
```

---

### `aiditor ca install`

Install CA certificate to system trust store.

```
aiditor ca install [flags]
```

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `--generate` | bool | false | Generate new CA if missing |

---

### `aiditor ca show`

Display CA certificate info.

```
aiditor ca show
```

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | General error |
| 2 | Warning (non-fatal) |
| 3 | Configuration error |
| 4 | Connection error |
| 5 | Not found |
