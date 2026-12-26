---
name: langchaingo-agent-orchestration
description: Patterns for building LangChainGo LLM providers, agent loops, streaming responses, and SQLite conversation memory in Kancil.
---

# Skill: LangChainGo Agent Orchestration

## 1. Core Principles
- Keep agent orchestration inside `server/core/agent/` using `github.com/tmc/langchaingo`.
- Never require external Python processes or vector-DB daemons; everything runs inside the single Go binary with SQLite persistence.

## 2. Provider Factory
- Support clean provider instantiation (`openai`, `anthropic`, `ollama`, `googleai`, or custom OpenAI-compatible `base_url`) via `llms.Model`.
- Always pass `context.Context` with explicit timeouts and cancellation propagation from the HTTP/WebSocket request.

## 3. Streaming & Persistence
- Stream token deltas and tool-call lifecycle events (`tool_start`, `tool_end`, `token`, `done`, `error`) to the Vue UI via SSE or WebSocket.
- Persist user messages, assistant responses, and tool-call traces in SQLite tables under `server/modules/chats/` (and keep `erd.dbml` synced).
