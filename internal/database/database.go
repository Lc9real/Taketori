package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Lc9real/Taketori/internal/config"
)

type Database struct {
	*sql.DB
}

func Connect(cfg *config.DatabaseConfig) (*Database, error) {

	slog.Info("Connecting to database")
	if cfg == nil {
		return nil, fmt.Errorf("Database config is nil")
	}

	dir := filepath.Dir(cfg.Path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("Creating database directory: %w", err)
	}

	db, err := sql.Open("sqlite", cfg.Path)
	if err != nil {
		return nil, fmt.Errorf("Opening database: %w", err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("Connecting to database: %w", err)
	}

	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("Enabling foreign keys: %w", err)
	}

	d := &Database{DB: db}

	if err := d.Initialize(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("Initializing database: %w", err)
	}

	slog.Info("Successfully connected to database")

	return d, nil
}

func (d *Database) Disconnect() error {
	if d == nil || d.DB == nil {
		return nil
	}
	err := d.DB.Close()

	slog.Info("Successfully disconnected database")

	return err
}
