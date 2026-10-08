// Package db opens the GORM connection (SQLite pure-Go or Postgres) and runs
// the schema migration.
package db

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"sevinde/internal/config"
	"sevinde/internal/models"
)

// Open connects to the database configured in cfg (DB_DRIVER / DB_DSN).
func Open(cfg *config.Config) (*gorm.DB, error) {
	gcfg := &gorm.Config{
		NowFunc: func() time.Time { return time.Now().UTC() },
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			SlowThreshold:             500 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
		}),
	}
	switch cfg.DBDriver {
	case "postgres":
		db, err := gorm.Open(postgres.Open(cfg.DBDSN), gcfg)
		if err != nil {
			return nil, fmt.Errorf("db: open postgres: %w", err)
		}
		return db, nil
	case "sqlite", "":
		return OpenSQLite(cfg.DBDSN, gcfg)
	default:
		return nil, fmt.Errorf("db: unsupported driver %q", cfg.DBDriver)
	}
}

// OpenSQLite opens a SQLite database with foreign keys, WAL and a busy timeout
// enabled on every pooled connection (via _pragma DSN parameters).
func OpenSQLite(dsn string, gcfg *gorm.Config) (*gorm.DB, error) {
	if gcfg == nil {
		gcfg = &gorm.Config{NowFunc: func() time.Time { return time.Now().UTC() }}
	}
	memory := strings.Contains(dsn, ":memory:") || strings.Contains(dsn, "mode=memory")
	if !memory {
		path := strings.TrimPrefix(strings.SplitN(dsn, "?", 2)[0], "file:")
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("db: create dir: %w", err)
			}
		}
	}
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	full := dsn + sep + "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	if !memory {
		full += "&_pragma=journal_mode(WAL)"
	}
	db, err := gorm.Open(sqlite.Open(full), gcfg)
	if err != nil {
		return nil, fmt.Errorf("db: open sqlite: %w", err)
	}
	if memory {
		// A single connection keeps the in-memory DB consistent and avoids
		// SQLITE_LOCKED in shared-cache mode. Always use `tx` inside
		// db.Transaction callbacks (using the outer db would deadlock).
		sqlDB, err := db.DB()
		if err != nil {
			return nil, err
		}
		sqlDB.SetMaxOpenConns(1)
	}
	return db, nil
}

// AutoMigrate creates/updates the tables of every model in SPEC §2.
func AutoMigrate(db *gorm.DB) error {
	all := models.All()
	// models/blocks.go, models/verification.go
	all = append(all, &models.UserBlock{}, &models.EmailVerification{})
	all = append(all, &models.Page{}) // pages.go
	if err := db.AutoMigrate(all...); err != nil {
		return fmt.Errorf("db: migrate: %w", err)
	}
	return nil
}
