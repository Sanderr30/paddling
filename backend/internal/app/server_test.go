package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sanderr30/paddling/backend/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFrontendAndAPIPaths(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"index.html": "<html>Reader</html>", "assets/main.js": "console.log('reader')", "logo.txt": "Paddling"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	access, err := auth.New(nil, "test-service-key", strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}
	h := newHandler(nil, access, root)
	for _, tc := range []struct {
		method, path string
		status       int
		expected     string
	}{
		{"GET", "/", 200, "<html>Reader</html>"},
		{"GET", "/admin", 200, "<html>Reader</html>"},
		{"GET", "/index.html", 200, "<html>Reader</html>"},
		{"GET", "/assets/main.js", 200, "console.log"},
		{"GET", "/logo.txt", 200, "Paddling"},
		{"HEAD", "/assets/main.js", 200, ""},
		{"GET", "/assets", 404, ""},
		{"GET", "/assets/", 404, ""},
		{"GET", "/missing", 404, ""},
		{"GET", "/api/missing", 404, ""},
		{"GET", "/api/news/all", 401, "message"},
		{"POST", "/api/news", 401, "message"},
		{"GET", "/api/auth/login", 405, ""},
		{"POST", "/login.html", 405, ""},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.expected) {
				t.Fatalf("status/body: got %d %q", w.Code, w.Body.String())
			}
			if tc.method == http.MethodHead && w.Body.Len() != 0 {
				t.Fatal("HEAD returned a body")
			}
		})
	}
}

func TestPostgresConnectionSettings(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "::1")
	t.Setenv("POSTGRES_USER", "reader@news")
	t.Setenv("POSTGRES_PASSWORD", "p@ss/%:?#")
	t.Setenv("POSTGRES_DB", "news/weekly?test#1")
	cfg, err := pgxpool.ParseConfig(databaseURL("5439"))
	if err != nil {
		t.Fatal("generated invalid PostgreSQL URL")
	}
	got := cfg.ConnConfig
	if got.Host != "::1" || got.Port != 5439 || got.User != "reader@news" || got.Password != "p@ss/%:?#" || got.Database != "news/weekly?test#1" {
		t.Fatal("PostgreSQL connection settings changed on round trip")
	}
}

func TestStartupRequiresCredentials(t *testing.T) {
	t.Setenv("API_KEY", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("SERVER_PORT", "8081")
	t.Setenv("POSTGRES_PORT", "5432")
	if err := Run(context.Background()); err == nil || !strings.Contains(err.Error(), "API_KEY") {
		t.Fatalf("unexpected startup result: %v", err)
	}
}
