# Rule: Mandatory `erd.dbml` Synchronization

Whenever any GORM model table, column, type, index, or relation is **added, renamed, modified, or removed** in `server/modules/*/model/*.model.go`:
1. **`erd.dbml` at the project root MUST be updated in the same change** (before verification/commit).
2. Table names, column names, types, nullability, defaults, and unique/PK constraints in `erd.dbml` must match the Go struct tags and `TableName()` methods.
