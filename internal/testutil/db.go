// Package testutil provides isolated databases for integration tests.
package testutil

import (
	"context"
	"github.com/Lc9real/Taketori/internal/config"
	"github.com/Lc9real/Taketori/internal/database"
	"path/filepath"
	"testing"
	"time"
)

func DB(t *testing.T) *database.Database {
	t.Helper()
	d, e := database.Connect(&config.DatabaseConfig{Path: filepath.Join(t.TempDir(), "test.db")})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := d.Disconnect(); e != nil {
			t.Error(e)
		}
	})
	return d
}
func Context(t *testing.T) context.Context {
	t.Helper()
	c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	return c
}
func OK(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
