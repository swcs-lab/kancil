# Workflow: Add an LLM Provider

1. Add the LangChainGo provider constructor (`openai`, `anthropic`, `ollama`, `googleai`, or OpenAI-compatible base URL) in `server/core/agent/provider.go`.
2. Ensure zero-CGO compatibility (`CGO_ENABLED=0`).
3. Expose provider metadata & safe config validation in `server/modules/providers/` (never return raw API keys in GET responses; mask secrets).
4. Update `erd.dbml` if provider schema changed.
5. Add provider option and form fields in `web/src/views/providers/`.
6. Run `./.agents/scripts/verify.sh`.
