# Rule: Pure-Go SQLite & Storage Discipline

1. **Pure-Go SQLite (`glebarez/sqlite`)**:
   - **NEVER** import `github.com/mattn/go-sqlite3` or any CGO SQLite driver.
   - Always use `github.com/glebarez/sqlite` (Pure-Go SQLite driver for GORM).
   - `CGO_ENABLED=1` is used solely for `hugot` ONNX Runtime embeddings; SQLite and all other modules remain Pure Go.

2. **Storage Location**:
   - All persistent SQLite files **MUST** live in `storage/` (default: `storage/kancil.db`, configurable via `KANCIL_DB_PATH`).
   - Docker deployments mount `/app/storage` as a persistent volume.
   - Unit tests may use `:memory:`.

3. **SQLite Pragmas & Graceful Shutdown**:
   - Initialize SQLite with WAL mode and busy timeout:
     ```
     file:storage/kancil.db?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)
     ```
   - On `SIGINT` / `SIGTERM`, cancel active agent workers first, shut down Fiber, execute `PRAGMA wal_checkpoint(TRUNCATE);`, and close `sql.DB`.
