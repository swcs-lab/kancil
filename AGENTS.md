# AGENTS.md — Kancil (SWCS Foundation)

Project guidelines and architecture rules for AI agents and contributors working on **Kancil** by **SWCS Foundation**.

**Kancil** is a straightforward AI Agent pairing a pure Go + LangChainGo backend with a clean Vue.js UI. Built for quick setup, minimal config, and effortless tool orchestration. It compiles into a **single self-contained Go binary** with the **Vue.js frontend embedded** (`//go:embed all:web/dist`) and uses **Pure-Go SQLite** (`CGO_ENABLED=0`) with zero external database or runtime dependencies.

---

## Tech Stack

- **Backend (`server/` & `main.go`)**:
  - **Go** (Pure-Go SQLite & HTTP/agent core; `CGO_ENABLED=1` solely for `hugot` ONNX Runtime)
  - **GoFiber v2** (`github.com/gofiber/fiber/v2`, `github.com/gofiber/websocket/v2`) — HTTP API, SSE/WebSocket streaming, static SPA serving
  - **LangChainGo** (`github.com/tmc/langchaingo`) — LLM provider abstraction, agent chains, and tool orchestration
  - **GORM** (`gorm.io/gorm`) + **Pure-Go SQLite** (`github.com/glebarez/sqlite`) — relational data (`storage/master.db`, WAL mode)
  - **Pure-Go SQLite Vector** (`github.com/viant/sqlite-vec`) — vector storage & `MATCH` similarity search (`storage/vector.db`, synced to model `vector_dim`)
  - **Validator** (`github.com/go-playground/validator/v10`), `godotenv`, `bcrypt`, JWT
- **Frontend (`web/`)**:
  - **Vue 3** (TypeScript, `<script setup>`, Vite)
  - **Tailwind CSS v4** (`@tailwindcss/vite`)
  - **Vue Router**, **Pinia**, **`@pinia/colada`**, **`ky`**, **`zod`**
  - **Icons**: `vue-icons-plus` (never use `lucide-vue-next`)
- **Single-Binary Embed & Distribution**:
  - `main.go` embeds `web/dist` via `//go:embed all:web/dist` and `fs.Sub(embeddedFrontend, "web/dist")`.
  - `Dockerfile`: Multi-stage build (`node:22-alpine` -> `golang:1.27-alpine` `CGO_ENABLED=0` -> `scratch`) with `/app/bin/kancil` and `/app/storage`.

---

## Architecture Rules

### 1. Single-Binary & Embedded Frontend (`main.go`)
- `main.go` **MUST** embed the built Vue.js bundle using:
  ```go
  //go:embed all:web/dist
  var embeddedFrontend embed.FS
  ```
- Extract `webFS, err := fs.Sub(embeddedFrontend, "web/dist")` and pass it to the router.
- The router **MUST** serve `/api/v1/*` routes first, static assets from `webFS`, and fall back to `index.html` for client-side Vue Router history routes (never intercepting `/api/*`).
- Always ensure `web/dist` is built before running `go build`.
- All compiled binaries **MUST** be placed in `bin/` (e.g., `bin/kancil`), never in the repository root or `tmp/`.

### 2. Pure-Go SQLite & Vector Storage Discipline
- **NEVER** introduce CGO dependencies for SQLite (such as `mattn/go-sqlite3`). All non-ONNX components MUST remain Pure Go (`CGO_ENABLED=1` is permitted solely for `hugot` ONNX Runtime).
- **Relational Data**: Use `github.com/glebarez/sqlite` + GORM with WAL mode (`_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)`) in `storage/master.db` (`KANCIL_DB_PATH`).
- **Vector Data**: Use `github.com/viant/sqlite-vec` (`engine.Open`, `vec.Register`, `vec_docs` + `_vec_vec_docs`) in `storage/vector.db` (`KANCIL_VECTOR_DB_PATH`). Its enforced `VectorDim()` **MUST** match the active embedding model's `vector_dim` from `web/public/embedding-models.json` (persisted in `settings`).
- All SQLite `.db` files **MUST** live inside `storage/` (in Docker: `/app/storage/`). Unit tests may use `:memory:` or `t.TempDir()`.
- **Backend Runtime Files in `storage/`**: All backend-managed runtime files (SQLite `master.db`, `vector.db`, downloaded ONNX embedding `storage/models/`, uploads, caches) **MUST** live inside `storage/`, never in the repository root.
- On graceful shutdown (`SIGINT` / `SIGTERM`), `main.go` **MUST** cancel active agent workers cleanly, shut down Fiber, close `vectorStore`, execute `PRAGMA wal_checkpoint(TRUNCATE);`, and close the SQL connection.

### 3. Backend Modular Structure (`server/`)
- **`server/config/`**: Environment config (`godotenv`) and Pure-Go SQLite initialization + auto-migration.
- **`server/core/`**: Shared infrastructure:
  - `response/`: Standardized JSON response helpers (`Success`, `Created`, `Error`).
  - `security/`: Password hashing (`bcrypt`), JWT middleware, API token validation.
  - `realtime/`: WebSocket hot-reload & agent stream helpers.
  - `agent/`: LangChainGo agent runner, LLM provider factory, memory/session integration, streaming callbacks.
  - `tools/`: Registered `tools.Tool` implementations, input schema validation, execution timeouts, audit hooks.
- **`server/modules/<name>/`**: Self-contained feature modules (e.g., `auth`, `chats`, `agents`, `tools`, `providers`, `settings`):
  - `model/<name>.model.go` (GORM models & DTOs)
  - `service/<name>.service.go` (business logic & validation)
  - `handler/<name>.handler.go` (GoFiber v2 `func(c *fiber.Ctx) error`)
  - `<name>.router.go` (`Routes(v1, db, ...)` & `PublicRoutes(...)`)
  - `<name>.generate.go` (`Migrate(db)`)
- **`server/router/`**: Registers `/api/v1/*`, `/ws/hot-reload`, `/api/v1/health`, and embedded SPA fallback.
- **GoFiber v2 Only**: Never import `github.com/gofiber/fiber/v3`.

### 4. Frontend Modular Structure (`web/src/`)
- **`web/src/views/`**: Feature pages (`chat/`, `skills/`, `tools/`, `providers/`, `memories/`, `settings/`).
- **`web/src/services/`**: Typed HTTP client (`http.ts`) and per-module API services.
- **`web/src/stores/`**: Pinia stores (`authStore.ts`, `themeStore.ts`, `chatStore.ts`).
- **`web/src/components/`**: Reusable UI components (chat messages, tool-call trace cards, markdown renderer, modals).
- **`web/src/routers/`**: Modular Vue Router configuration.
- **Import Alias `@/`**: Always use `@/` for cross-directory imports inside `web/src/` (never `../`).
- **No Native Browser Dialogs**: Never use `window.alert()`, `window.confirm()`, or `window.prompt()`. Use custom modal/toast components.
- **Mandatory Delete Confirmation & Non-Dismissible Modal Overlays**: Every delete, remove, or uninstall button anywhere in the UI MUST open `ConfirmDialog.vue` asking the user before deleting, and ALL popups/modals (`ConfirmDialog.vue` and feature modals) MUST use `<Teleport to="body">` and MUST NOT close when clicking the overlay or outside the dialog (see `.agents/rules/delete-confirmation.md` and `.agents/skills/delete-confirmation/SKILL.md`).
- **Mandatory 1-Second Icon Button Tooltips**: Every icon-only `<button>` (without a visible text label) anywhere in `web/src/` MUST define a localized `:title` / `title` attribute so `TooltipOverlay.vue` renders a 1-second hover tooltip (see `.agents/rules/icon-button-tooltip.md` and `.agents/skills/icon-button-tooltip/SKILL.md`).
- **Mandatory `DynamicForm` Usage**: All data entry, configuration, and settings forms MUST use `<DynamicForm>` (`@/components/pkg/DynamicForm.vue`) with `DynamicFormField[]` schemas rather than hand-coded raw form grids (see `.agents/rules/dynamic-form.md`).
- **English Identifiers**: All code symbols, DB tables/columns, and API fields must use English.
- **Pinia Store Destructuring**: Never chain store calls directly (`useLanguageStore().setLanguage(...)`). Always destructure actions/helpers (`const { setLanguage, language } = useLanguageStore()`) and use `storeToRefs(...)` when destructuring reactive state.
- **Pure Frontend i18n & Chain Keys**: All user-facing UI text MUST be localized on the frontend by destructuring `const { language } = useLanguageStore()` and calling `language(key, params)` using `web/src/languages/locales/*.json`. The Go backend and `web/public/*.json` catalogs MUST NEVER embed `*_i18n` translation maps or return hardcoded localized UI sentences — return only structured booleans/metrics (`connected`, `latency_ms`, `reply`) or i18n chain keys (`notes_key`, `error_key`) that the frontend resolves via `language(...)`.
- **Mandatory `erd.dbml` Synchronization**: Whenever any GORM model table, column, type, or relation is added, revised, or removed in `server/modules/*/model/*.model.go`, `erd.dbml` at the project root MUST be updated in the same change (see `.agents/rules/dbml-sync.md`).
- **Implementation Plan Alignment**: Whenever creating or revising `implementation_plan.md`, `Goal Description` and `Proposed Changes` MUST match 1-to-1 in scope and context—never add items to `Proposed Changes` without a matching entry in `Goal Description`, and vice versa.
- **Workspace Terminology (`no folder` / `no project` / `chat bebas`)**: Refers to free chat sessions with `project_path = ""` (not bound to any project directory; Secondary Side Bar and toggle button remain hidden). Unsent `New Chat` tabs remain client-side only until the first prompt is sent, at which point the session is persisted in `master.db` (`chat_sessions`).

---

## Standard Commands

- **Verify all (FE lint/build, BE lint, Go tests, `CGO_ENABLED=0` build)**:
  ```sh
  ./.agents/scripts/verify.sh
  ```
- **Build single binary (`web/dist` + `bin/kancil`)**:
  ```sh
  ./.agents/scripts/build_binary.sh
  ```
- **Run locally**:
  ```sh
  make run
  ```
- **Build multi-arch release binaries (`bin/releases/`)**:
  ```sh
  ./.agents/scripts/build_release.sh
  ```
- **Auto commit & hot-reload trigger**:
  Write commit message to `.agents/scripts/COMMIT_MSG` and run `bash .agents/scripts/auto_commit.sh` (never `git push` unless requested).

---

## `.agents/` Directory Guide

- **`.agents/rules/`**: Architectural constraints (Pure-Go SQLite, Single-Binary Embed, GoFiber v2 modular backend, Vue 3 modular frontend, REST JSON standard, naming conventions, `@/` alias, DBML sync).
- **`.agents/scripts/`**: Automation scripts (`verify.sh`, `build_binary.sh`, `build_server.sh`, `build_release.sh`, `clear_sqlite.sh`, `cleanup_air_port.sh`, `hot_reload_key.sh`, `auto_commit.sh`).
- **`.agents/skills/`**: Domain guides for agents (`single-binary-embed`, `sqlite-pure-go`, `curl-docker-distribution`, `langchaingo-agent-orchestration`, `tool-orchestration`).
- **`.agents/workflows/`**: Step-by-step playbooks (`verify-and-run.md`, `add-agent-tool.md`, `add-llm-provider.md`, `release-build.md`, `auto-commit.md`).
