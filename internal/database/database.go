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

	_, err := os.Stat(cfg.Path)
	databaseExists := err == nil

	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("Checking database file: %w", err)
	}

	db, err := sql.Open("sqlite", cfg.Path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("Opening database: %w", err)
	}

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)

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

	if !databaseExists {

		tx, err := d.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		defer tx.Rollback()

		result, err := tx.ExecContext(ctx,
			"INSERT INTO users (username, password_hash) VALUES (?, ?)",
			"Admin",
			"AdminPassword123",
		)
		if err != nil {
			return nil, fmt.Errorf("inserting initial admin: %w", err)
		}

		userId, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}

		_, err = tx.ExecContext(ctx,
			"INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)",
			userId,
			2,
		)
		if err != nil {
			return nil, fmt.Errorf("assigning admin role: %w", err)
		}

		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("committing initial admin: %w", err)
		}

		slog.Info("Created initial admin user")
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
