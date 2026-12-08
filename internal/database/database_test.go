package database_test

import (
	"github.com/Lc9real/Taketori/internal/config"
	"github.com/Lc9real/Taketori/internal/database"
	"github.com/Lc9real/Taketori/internal/testutil"
	"path/filepath"
	"testing"
)

func TestInitializationAndPersistence(t *testing.T) {
	ctx := testutil.Context(t)
	cfg := config.DatabaseConfig{Path: filepath.Join(t.TempDir(), "nested", "db.sqlite")}
	d, e := database.Connect(&cfg)
	testutil.OK(t, e)
	defer d.Disconnect()
	var n int
	testutil.OK(t, d.QueryRowContext(ctx, "SELECT count(*) FROM users JOIN user_roles ON users.id=user_roles.user_id WHERE username='Admin' AND role_id=2").Scan(&n))
	if n != 1 {
		t.Fatal(n)
	}
	testutil.OK(t, d.Initialize(ctx))
	_, e = d.ExecContext(ctx, "INSERT INTO users(username,password_hash) VALUES ('persist','hash')")
	testutil.OK(t, e)
	testutil.OK(t, d.Disconnect())
	d2, e := database.Connect(&cfg)
	testutil.OK(t, e)
	defer d2.Disconnect()
	testutil.OK(t, d2.QueryRowContext(ctx, "SELECT count(*) FROM users").Scan(&n))
	if n != 2 {
		t.Fatal(n)
	}
}
func TestForeignKeys(t *testing.T) {
	d := testutil.DB(t)
	ctx := testutil.Context(t)
	a, e := d.Conn(ctx)
	testutil.OK(t, e)
	defer a.Close()
	b, e := d.Conn(ctx)
	testutil.OK(t, e)
	defer b.Close()
	var n int
	testutil.OK(t, a.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&n))
	if n != 1 {
		t.Fatal(n)
	}
	testutil.OK(t, b.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&n))
	if n != 1 {
		t.Fatal(n)
	}
	if _, e = b.ExecContext(ctx, "INSERT INTO sessions(user_id) VALUES (-1)"); e == nil {
		t.Fatal("foreign key accepted")
	}
}
func TestNilConfig(t *testing.T) {
	if _, e := database.Connect(nil); e == nil {
		t.Fatal("nil config accepted")
	}
	var d *database.Database
	testutil.OK(t, d.Disconnect())
}
