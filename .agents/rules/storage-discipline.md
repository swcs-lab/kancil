# Rule: Backend Runtime & Storage Discipline (`storage/`)

1. **Single Runtime Directory (`storage/`)**:
   - **ALL** backend-managed runtime data, generated files, and caches **MUST** live inside `storage/` (in Docker: `/app/storage/`).
   - Never create or write runtime directories (`models/`, `uploads/`, `cache/`, `*.db`) at the repository root.
   - Standard layout inside `storage/`:
     - `storage/master.db` — Relational Pure-Go SQLite (`glebarez/sqlite` / `modernc.org/sqlite`)
     - `storage/vector.db` — Pure-Go SQLite Vector (`github.com/viant/sqlite-vec`)
     - `storage/models/` — Downloaded offline ONNX embedding models (`EMBEDDING_MODEL_PATH=storage/models/all-MiniLM-L6-v2`)

2. **Git & Persistence**:
   - `storage/` is ignored by Git (`.gitignore`) so user data and downloaded models are never committed to the repository.
