package config

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresConnectionSettings(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "::1")
	t.Setenv("POSTGRES_USER", "reader@news")
	t.Setenv("POSTGRES_PASSWORD", "p@ss/%:?#")
	t.Setenv("POSTGRES_DB", "news/weekly?test#1")
	t.Setenv("POSTGRES_PORT", "5439")
	t.Setenv("SERVER_ADDRESS", "::1")
	t.Setenv("SERVER_PORT", "08080")
	settings, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if settings.ListenAddress != "[::1]:8080" {
		t.Fatalf("unexpected listen address %s", settings.ListenAddress)
	}
	cfg, err := pgxpool.ParseConfig(settings.DatabaseURL)
	if err != nil {
		t.Fatal("generated invalid PostgreSQL URL")
	}
	got := cfg.ConnConfig
	if got.Host != "::1" || got.Port != 5439 || got.User != "reader@news" || got.Password != "p@ss/%:?#" || got.Database != "news/weekly?test#1" {
		t.Fatal("PostgreSQL connection settings changed on round trip")
	}
}

func TestDefaults(t *testing.T) {
	for _, key := range []string{"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "SERVER_ADDRESS", "SERVER_PORT", "STATIC_DIR", "API_KEY", "JWT_SECRET", "ADMIN_USERNAME", "ADMIN_PASSWORD"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		DatabaseURL:   "postgres://paddling:change-me@localhost:5432/paddling",
		ListenAddress: "127.0.0.1:8081", StaticDir: "../app/src/main/resources/static", AdminUsername: "admin",
	}
	if cfg != want {
		t.Fatal("default configuration does not match the application contract")
	}
}

func TestPorts(t *testing.T) {
	for _, key := range []string{"POSTGRES_PORT", "SERVER_PORT"} {
		for _, invalid := range []string{"", "0", "65536", "database-password"} {
			t.Run(key+"/"+invalid, func(t *testing.T) {
				t.Setenv("POSTGRES_PORT", "1")
				t.Setenv("SERVER_PORT", "65535")
				t.Setenv(key, invalid)
				_, err := Load()
				if err == nil || err.Error() != key+" must be a port number between 1 and 65535" {
					t.Fatalf("unexpected error: %v", err)
				}
			})
		}
	}
	t.Setenv("POSTGRES_PORT", "1")
	t.Setenv("SERVER_PORT", "65535")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("POSTGRES_PORT", "invalid")
	t.Setenv("SERVER_PORT", "invalid")
	if _, err := Load(); err == nil || err.Error() != "POSTGRES_PORT must be a port number between 1 and 65535" {
		t.Fatalf("unexpected first error: %v", err)
	}
}
