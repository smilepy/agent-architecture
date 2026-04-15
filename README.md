# agent-architecture

A production-grade Go implementation of an AI agent harness — a full rewrite of [claw-code](https://github.com/ultraworkers/claw-code) in idiomatic Go, with Kubernetes-native deployment support.

## Overview

This project implements a complete CLI AI agent runtime powered by Anthropic's Claude API. It preserves all core architectural components of the original Rust implementation while adopting Go idioms and adding native Kubernetes deployment support.

## Architecture

```
agent-architecture/
├── cmd/
│   ├── claw/           # Interactive CLI (REPL + one-shot prompt)
│   ├── claw-server/    # HTTP API Server (K8s Deployment)
│   └── claw-worker/    # Job / CronJob Worker
│
├── internal/
│   ├── api/            # Provider clients: Anthropic, OpenAI-compatible + SSE streaming
│   ├── runtime/        # Core agent runtime: ConversationRuntime, session, config,
│   │                   #   permissions, hooks, MCP, lane/multi-agent, compact
│   ├── tools/          # Built-in tools: Bash, ReadFile, WriteFile, EditFile,
│   │                   #   GlobSearch, GrepSearch, WebFetch, WebSearch, Agent, TodoWrite
│   ├── commands/       # Slash command registry (/compact, /status, /mcp, etc.)
│   ├── plugins/        # Plugin install/enable/disable management
│   ├── telemetry/      # Usage tracking (token counts, cost estimation)
│   └── repl/           # Interactive REPL (readline, Markdown rendering, Tab completion)
│
├── pkg/agent/          # Public agent API (used by HTTP server)
│
└── deploy/             # Kubernetes manifests
    ├── base/           # ConfigMap, Secret, kustomization
    ├── server/         # Deployment + Service + HPA
    ├── worker/         # batch/v1 Job
    └── cron/           # batch/v1 CronJob
```

### Core Components vs Original Rust Crates

| Go Package | Original Rust Crate | Responsibility |
|---|---|---|
| `internal/api/` | `api` | Provider clients, SSE streaming, auth |
| `internal/runtime/conversation.go` | `runtime/conversation.rs` | Main agent loop |
| `internal/runtime/session*.go` | `runtime/session.rs` + `session_control.rs` | Session persistence |
| `internal/runtime/config.go` | `runtime/config.rs` | Config loading |
| `internal/runtime/permissions.go` | `runtime/permissions.rs` | Permission policies |
| `internal/runtime/hooks.go` | `runtime/hooks.rs` | Lifecycle hooks |
| `internal/runtime/compact.go` | `runtime/compact.rs` | Session compaction |
| `internal/runtime/mcp*.go` | `runtime/mcp*.rs` | MCP protocol |
| `internal/runtime/lane_events.go` | `runtime/lane_events.rs` | Multi-agent lanes |
| `internal/tools/` | `tools` | All built-in tools |
| `internal/commands/` | `commands` | Slash command registry |
| `internal/plugins/` | `plugins` | Plugin management |
| `internal/telemetry/` | `telemetry` | Usage tracking |
| `internal/repl/` | `rusty-claude-cli` (REPL) | Interactive UI |
| `cmd/claw-server/` | *(new)* | K8s Deployment mode |
| `cmd/claw-worker/` | *(new)* | K8s Job/CronJob mode |

## Agent Loop (ConversationRuntime)

```
RunTurn(ctx, prompt):
  1. Append user message to session
  loop:
    2. Check maxIterations limit
    3. Check auto-compact threshold → Compact if needed
    4. Build MessageRequest (system prompts + tool specs + message history)
    5. Call LLM API (SSE streaming)
    6. Parse stream → assistant blocks + usage + stop_reason
    7. Append assistant message to session
    8. Extract tool_use calls
    9. If no tool_use or stop_reason=end_turn → break
    10. For each tool call:
        - pre_tool_call hook → block if denied
        - Permission check → block if denied
        - Execute tool
        - post_tool_call hook → optionally override result
    11. Append tool_results to session
    12. Persist session
  13. Final session persist → return TurnSummary
```

## Quick Start

### Build

```bash
make build
# or
go build ./...
```

### Run (CLI)

```bash
export ANTHROPIC_API_KEY=sk-ant-...

# One-shot prompt
./bin/claw prompt "explain this codebase"

# Interactive REPL
./bin/claw

# Resume last session
./bin/claw --resume latest
```

### Run (HTTP Server)

```bash
./bin/claw-server
# POST http://localhost:8080/v1/run
# GET  http://localhost:8080/healthz
```

### Run (Worker/Job mode)

```bash
WORKER_PROMPT="run tests and fix failures" \
ANTHROPIC_API_KEY=sk-ant-... \
./bin/claw-worker
```

## Configuration

Config file: `.claw/settings.json` (searched from CWD up to home dir)

```json
{
  "model": "claude-opus-4-5-20251101",
  "session_storage": {
    "backend": "file",
    "directory": "~/.claw/sessions"
  },
  "permission": {
    "mode": "default"
  },
  "feature": {
    "maxIterations": 50,
    "maxOutputBytes": 16384,
    "bashTimeout": "120s"
  },
  "mcpServers": [],
  "hooks": {}
}
```

Environment variable overrides: `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, `ANTHROPIC_BASE_URL`.

## Kubernetes Deployment

### HTTP API Server (Deployment)

```bash
kubectl apply -k deploy/base/
kubectl apply -k deploy/server/
```

- Scales 2–10 replicas via HPA (CPU-based)
- Liveness/Readiness: `GET /healthz`
- Session backend: Redis (shared across replicas)

### One-shot Worker (Job)

```bash
kubectl apply -f deploy/worker/job.yaml
```

### Scheduled Task (CronJob)

```bash
kubectl apply -f deploy/cron/cronjob.yaml
```

## Session Storage

| Backend | Config | Use Case |
|---|---|---|
| Local JSONL file | `backend: "file"` | CLI, CronJob with PVC |
| Redis | `backend: "redis"` | HTTP Server, multi-replica |

## Slash Commands (REPL)

```
/help          Show available commands
/status        Session info and usage stats
/compact       Manually compress conversation history
/resume <id>   Resume a previous session
/config        Show current config
/mcp           List MCP server status
/agents        List active sub-agents
/hooks         Show configured hooks
/cost          Show token usage and estimated cost
/clear         Clear screen
/exit          Exit REPL
```

## Tools

| Tool | Description |
|---|---|
| `Bash` | Execute shell commands (16KB output truncation) |
| `ReadFile` | Read file contents with line numbers |
| `WriteFile` | Write/overwrite a file |
| `EditFile` | Precise text replacement (old_str/new_str, unique match required) |
| `GlobSearch` | Find files by glob pattern (** and brace expansion supported) |
| `GrepSearch` | Search file contents by regex |
| `WebFetch` | Fetch and extract web page content |
| `WebSearch` | Web search |
| `Agent` | Spawn a sub-agent for a sub-task |
| `TodoWrite` | Track task progress |

## License

Apache 2.0
