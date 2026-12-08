package config

import "testing"

func TestLoad(t *testing.T) {
	for _, k := range []string{"SERVER_HOST", "SERVER_PORT", "DATABASE_PATH"} {
		t.Setenv(k, "")
	}
	c := Load()
	if c.Server.Host != "localhost" || c.Server.Port != "8000" || c.Database.Path != "./data/database.db" {
		t.Fatalf("defaults: %+v", c)
	}
	t.Setenv("SERVER_HOST", "127.0.0.1")
	t.Setenv("SERVER_PORT", "9000")
	t.Setenv("DATABASE_PATH", "custom.db")
	c = Load()
	if c.Server.Host != "127.0.0.1" || c.Server.Port != "9000" || c.Database.Path != "custom.db" {
		t.Fatalf("overrides: %+v", c)
	}
}
func TestGetEnvInt(t *testing.T) {
	for _, v := range []string{"", "bad", "12"} {
		t.Setenv("TEST_INT", v)
		want := 5
		if v == "12" {
			want = 12
		}
		if got := getEnvInt("TEST_INT", 5); got != want {
			t.Errorf("%q: %d", v, got)
		}
	}
}
