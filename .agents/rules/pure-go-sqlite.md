# Rule: Pure-Go SQLite & Vector Storage Discipline

1. **Dual Pure-Go SQLite Engines**:
   - **NEVER** import `github.com/mattn/go-sqlite3` or any CGO SQLite driver.
   - **Relational / Regular Data**: Always use `github.com/glebarez/sqlite` + GORM (`storage/kancil.db`, configurable via `KANCIL_DB_PATH`).
   - **Vector Embeddings & Similarity Search**: Always use `github.com/viant/sqlite-vec` (`engine.Open`, `vec.Register`, `vector.EncodeEmbedding`, `vec_docs` virtual table + `_vec_vec_docs` shadow table) in `storage/kancil_vec.db` (configurable via `KANCIL_VECTOR_DB_PATH`).
   - `CGO_ENABLED=1` is used solely for `hugot` ONNX Runtime embeddings; both SQLite engines and all other modules remain Pure Go.

2. **Model Vector Dimension Sync (`vector_dim`)**:
   - Every embedding model in `web/public/embedding-models.json` **MUST** declare its exact `vector_dim`.
   - When an embedding model is recommended, selected, or downloaded, `embedding_model_id` and `embedding_vector_dim` **MUST** be persisted in `settings` and applied as the enforced `VectorDim()` for `viant/sqlite-vec` (`Upsert` and `Search` must reject mismatched vector sizes).

3. **Storage Location**:
   - All persistent SQLite files (`kancil.db` and `kancil_vec.db`) **MUST** live in `storage/`.
   - Docker deployments mount `/app/storage` as a persistent volume.
   - Unit tests may use `:memory:` or `t.TempDir()`.

4. **SQLite Pragmas & Graceful Shutdown**:
   - Initialize `glebarez/sqlite` with WAL mode (`_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)`) and `viant/sqlite-vec` with `PRAGMA journal_mode=WAL; PRAGMA busy_timeout=5000;`.
   - On `SIGINT` / `SIGTERM`, cancel active agent workers first, shut down Fiber, close `vectorStore.Close()`, execute `PRAGMA wal_checkpoint(TRUNCATE);` on `kancil.db`, and close `sql.DB`.
