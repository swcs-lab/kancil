package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"kancil/server/config/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"kancil/server/modules/chat"
	"kancil/server/modules/mcp"
	"kancil/server/modules/memory"
	"kancil/server/modules/models"
	"kancil/server/modules/settings"
	"kancil/server/modules/setup"
	"kancil/server/modules/workspace"
)

// BuildSQLiteDSN builds a Pure-Go SQLite DSN tuned for low-spec environments.
func BuildSQLiteDSN(dbPath string) string {
	if dbPath == "" || dbPath == ":memory:" || strings.HasPrefix(dbPath, "file::memory:") {
		return ":memory:"
	}
	if strings.Contains(dbPath, "_pragma=") {
		return dbPath
	}
	return fmt.Sprintf(
		"file:%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=cache_size(-16000)&_pragma=temp_store(MEMORY)&_pragma=mmap_size(67108864)&_pragma=wal_autocheckpoint(1000)",
		dbPath,
	)
}

// NewSilentGormLogger returns a GORM logger that ignores record-not-found errors globally.
func NewSilentGormLogger() logger.Interface {
	return logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)
}

// OpenPureGoSQLite opens a pure-Go SQLite connection with low-RAM pragmas and ensures its directory exists.
func OpenPureGoSQLite(dbPath string) (*gorm.DB, error) {
	if dbPath != "" && dbPath != ":memory:" && !strings.HasPrefix(dbPath, "file::memory:") {
		if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				return nil, fmt.Errorf("create sqlite storage dir: %w", err)
			}
		}
	}

	gormLogger := NewSilentGormLogger()
	logger.Default = gormLogger

	db, err := gorm.Open(sqlite.Open(BuildSQLiteDSN(dbPath)), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}

	return db, nil
}

// NewDatabase opens the SQLite database and runs module migrations.
func NewDatabase(dbPath string) (*gorm.DB, error) {
	db, err := OpenPureGoSQLite(dbPath)
	if err != nil {
		return nil, err
	}

	if err := settings.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate settings: %w", err)
	}
	if err := setup.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate setup: %w", err)
	}
	if err := mcp.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate mcp: %w", err)
	}
	if err := memory.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate memory: %w", err)
	}
	if err := models.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate models: %w", err)
	}
	if err := chat.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate chat: %w", err)
	}
	if err := workspace.Migrate(db); err != nil {
		return nil, fmt.Errorf("auto-migrate workspace: %w", err)
	}

	return db, nil
}
