package database

import (
	"context"
	"embed"
	"fmt"
)

//go:embed migrations/*.sql
var migrations embed.FS

func (d *Database) Initialize(ctx context.Context) error {
	schema, err := migrations.ReadFile("migrations/001_initial_schema.sql")
	if err != nil {
		return fmt.Errorf("reading initial schema: %w", err)
	}

	if _, err := d.ExecContext(ctx, string(schema)); err != nil {
		return fmt.Errorf("executing initial schema: %w", err)
	}

	return nil
}
