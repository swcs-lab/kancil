---
name: sqlite-pure-go
description: Pure-Go SQLite (glebarez/sqlite) configuration, WAL concurrency, and session/message storage for Kancil.
---

# Skill: Pure-Go SQLite (`glebarez/sqlite`)

## 1. Connection & Pragmas
Always open SQLite with WAL mode and a generous busy timeout so concurrent agent runs, tool logs, and API reads do not hit `SQLITE_BUSY`:

```go
dsn := fmt.Sprintf(
	"file:%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=cache_size(-16000)&_pragma=temp_store(MEMORY)&_pragma=mmap_size(67108864)&_pragma=wal_autocheckpoint(1000)",
	dbPath,
)
db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
```

## 2. Connection Pool Tuning
For SQLite in Go, restrict writer contention by setting:
```go
sqlDB, _ := db.DB()
sqlDB.SetMaxOpenConns(1)
```

## 3. Graceful Shutdown
On `SIGINT` / `SIGTERM`, cancel active agent execution contexts, shut down Fiber, run `PRAGMA wal_checkpoint(TRUNCATE);`, and close `sqlDB`.
