# Workflow: Add an Agent Tool

1. Implement `tools.Tool` (`Name()`, `Description()`, `Call(ctx, input)`) under `server/core/tools/<tool_name>.go` with strict context timeout and structured input validation.
2. Register the tool in the agent tool registry (`server/core/tools/registry.go`) so it is selectable per agent configuration.
3. Add or update GORM models/DTOs in `server/modules/tools/` if tool config or audit fields changed, and update `erd.dbml` in the same change.
4. Add unit tests covering valid inputs, malformed inputs, and context cancellation (`CGO_ENABLED=0 go test ./server/core/tools/...`).
5. Update the Vue UI in `web/src/views/tools/` (and tool-call card renderer if custom display is needed).
6. Run `./.agents/scripts/verify.sh`.
