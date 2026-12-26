---
name: tool-orchestration
description: Patterns for implementing, validating, sandboxing, and logging LangChainGo tools in Kancil.
---

# Skill: Effortless Tool Orchestration

## 1. Tool Interface (`server/core/tools/`)
Implement `github.com/tmc/langchaingo/tools.Tool`:
- `Name() string`: concise `snake_case` identifier (e.g., `http_fetch`, `sqlite_query`, `calculator`).
- `Description() string`: clear prompt-ready explanation of arguments and expected JSON/text format.
- `Call(ctx context.Context, input string) (string, error)`: validate input, enforce a per-tool timeout, and return deterministic text/JSON output (never panic).

## 2. Safety & Observability
- Validate URLs, file paths, or shell inputs strictly before execution.
- Cap tool output length to prevent blowing up the model context window.
- Emit structured start/finish events so the Vue UI displays live tool-call cards and execution latency.
