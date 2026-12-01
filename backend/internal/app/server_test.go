package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFrontendAndAPIPaths(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0755); err != nil {
		t.Fatal(err)
	}

	files := map[string]string{
		"index.html":     "<html>Reader</html>",
		"assets/main.js": "console.log('reader')",
		"logo.txt":       "Paddling",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	access, err := newAuth(nil, "test-service-key", strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}
	handler := newHandler(nil, access, root)

	tests := []struct {
		method, path string
		status       int
		expected     string
	}{
		{method: http.MethodGet, path: "/", status: http.StatusOK, expected: "<html>Reader</html>"},
		{method: http.MethodGet, path: "/admin", status: http.StatusOK, expected: "<html>Reader</html>"},
		{method: http.MethodGet, path: "/index.html", status: http.StatusOK, expected: "<html>Reader</html>"},
		{method: http.MethodGet, path: "/assets/main.js", status: http.StatusOK, expected: "console.log"},
		{method: http.MethodGet, path: "/logo.txt", status: http.StatusOK, expected: "Paddling"},
		{method: http.MethodHead, path: "/assets/main.js", status: http.StatusOK},
		{method: http.MethodGet, path: "/assets", status: http.StatusNotFound},
		{method: http.MethodGet, path: "/assets/", status: http.StatusNotFound},
		{method: http.MethodGet, path: "/missing", status: http.StatusNotFound},
		{method: http.MethodGet, path: "/api/missing", status: http.StatusNotFound},
		{method: http.MethodGet, path: "/api/news/all", status: http.StatusUnauthorized, expected: "message"},
		{method: http.MethodPost, path: "/api/news", status: http.StatusUnauthorized, expected: "message"},
		{method: http.MethodGet, path: "/api/auth/login", status: http.StatusMethodNotAllowed},
		{method: http.MethodPost, path: "/login.html", status: http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.method+tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, tt.path, nil)

			handler.ServeHTTP(w, request)

			if w.Code != tt.status || !strings.Contains(w.Body.String(), tt.expected) {
				t.Fatalf("status/body: got %d %q", w.Code, w.Body.String())
			}
			if tt.method == http.MethodHead && w.Body.Len() != 0 {
				t.Fatal("HEAD returned a body")
			}
		})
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

func TestAuthConfigurationErrors(t *testing.T) {
	tests := []struct{ apiKey, secret, want string }{
		{want: "API_KEY must be configured"},
		{apiKey: "service-key", secret: strings.Repeat("x", 31), want: "JWT_SECRET must be at least 32 bytes"},
	}

	for _, tt := range tests {
		_, err := newAuth(nil, tt.apiKey, tt.secret)
		if err == nil || err.Error() != tt.want {
			t.Errorf("configuration error = %v, want %q", err, tt.want)
		}
	}
}
