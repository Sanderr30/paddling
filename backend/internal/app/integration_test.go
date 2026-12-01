package app

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
)

// Each run owns a new schema. Queries and application bootstrap see only this
// schema; the supplied test database's default search_path is never migrated.
func contractDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run the HTTP/PostgreSQL contract")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	name := "paddling_contract_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	schema := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("remove test schema: %v", err)
		}
	})
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = name
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	const resources = "../../../app/src/main/resources/db/changelog"
	for _, migration := range []string{
		"001-create-sources-and-news-tables.sql",
		"002-seed-sources.sql",
		"003-create-admin-users-table.sql",
	} {
		sql, err := os.ReadFile(filepath.Join(resources, migration))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("apply %s: %v", migration, err)
		}
	}
	return db
}

type contractObject = map[string]any

func contractRequest(t *testing.T, h http.Handler, method, path string, headers http.Header, payload any, status int) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			t.Fatal(err)
		}
	}
	r := httptest.NewRequest(method, path, &body).WithContext(t.Context())
	for k, values := range headers {
		for _, v := range values {
			r.Header.Add(k, v)
		}
	}
	if payload != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: expected %d, received %d: %s", method, path, status, w.Code, w.Body)
	}
	return w
}

func contractJSON[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var result T
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("expected JSON, got %q", w.Header().Get("Content-Type"))
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}
	return result
}

func contractID(t *testing.T, record contractObject) string {
	t.Helper()
	id, ok := record["id"].(string)
	if _, err := uuid.Parse(id); !ok || err != nil {
		t.Fatalf("expected UUID, got %v", record["id"])
	}
	return id
}

func TestPostgresHTTPContract(t *testing.T) {
	db := contractDatabase(t)
	const key = "test-parser-key"
	queries := sqlc.New(db)
	access, err := newAuth(queries, key, strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}
	const password = "test-editor-password"
	if err := access.Bootstrap(t.Context(), "editor", password); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	const page = "<!doctype html><title>Test editor</title>"
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(page), 0600); err != nil {
		t.Fatal(err)
	}
	static, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer static.Close()
	h := newHandler(queries, access, static)
	call := func(method, path string, headers http.Header, payload any, status int) *httptest.ResponseRecorder {
		t.Helper()
		return contractRequest(t, h, method, path, headers, payload, status)
	}

	adminPage := call("GET", "/admin", nil, nil, 200)
	if adminPage.Body.String() != page || !strings.HasPrefix(adminPage.Header().Get("Content-Type"), "text/html") {
		t.Fatal("/admin did not serve the frontend")
	}
	badLogin := contractJSON[contractObject](t, call("POST", "/api/auth/login", nil, contractObject{"username": "editor", "password": "incorrect"}, 401))
	if badLogin["message"] == nil || badLogin["time"] == nil {
		t.Fatalf("invalid login error object: %v", badLogin)
	}
	login := contractJSON[map[string]string](t, call("POST", "/api/auth/login", nil, contractObject{"username": "editor", "password": password}, 200))
	if len(login) != 1 || login["token"] == "" {
		t.Fatal("login did not return token")
	}
	admin := http.Header{"Authorization": {"Bearer " + login["token"]}}
	service := http.Header{"X-Api-Key": {key}}
	call("GET", "/api/news/all", nil, nil, 401)
	call("GET", "/api/news/all", service, nil, 403)
	call("POST", "/api/news", admin, contractObject{}, 403)
	call("POST", "/api/sources", service, contractObject{}, 403)

	sourceInput := contractObject{"name": "Test press", "slug": "test-press", "baseUrl": "https://press.example"}
	created := contractJSON[contractObject](t, call("POST", "/api/sources", admin, sourceInput, 201))
	sourceID := contractID(t, created)
	wantSource := maps.Clone(sourceInput)
	wantSource["id"], wantSource["active"] = sourceID, true
	if !maps.Equal(created, wantSource) {
		t.Fatalf("source response: %v", created)
	}
	findSource := func(records []contractObject) contractObject {
		for _, v := range records {
			if v["id"] == sourceID {
				return v
			}
		}
		return nil
	}
	if !maps.Equal(findSource(contractJSON[[]contractObject](t, call("GET", "/api/sources", nil, nil, 200))), wantSource) {
		t.Fatal("active source absent from public list")
	}

	const originalURL = "https://press.example/story"
	ingest := contractObject{"sourceId": sourceID, "title": "Source title", "url": originalURL, "category": "GEAR", "publishedAt": "2030-07-01T11:00:00+03:00", "summary": nil, "imageUrl": nil}
	first := contractJSON[contractObject](t, call("POST", "/api/news", service, ingest, 201))
	id := contractID(t, first)
	wantNews := contractObject{"id": id, "title": "Source title", "url": originalURL, "category": "gear", "publishedAt": "2030-07-01T08:00:00Z", "summary": "", "imageUrl": nil, "published": true}
	if !maps.Equal(first, wantNews) {
		t.Fatalf("ingest response: %v", first)
	}

	secondInput := maps.Clone(ingest)
	secondInput["category"], secondInput["url"], secondInput["publishedAt"] = "ROUTES", "https://press.example/earlier", "2029-01-01T00:00:00Z"
	second := contractJSON[contractObject](t, call("POST", "/api/news", service, secondInput, 201))
	list := func(path string, credentials http.Header, want ...contractObject) {
		t.Helper()
		got := contractJSON[[]contractObject](t, call("GET", path, credentials, nil, 200))
		if got == nil || len(got) != len(want) {
			t.Fatalf("%s: wrong list: %v", path, got)
		}
		for i := range got {
			if !maps.Equal(got[i], want[i]) {
				t.Fatalf("%s[%d]: got %v, want %v", path, i, got[i], want[i])
			}
		}
	}
	list("/api/news", nil, wantNews, second)
	list("/api/news?category=GEAR", nil, wantNews)
	list("/api/news?category=GENERAL", nil)
	list("/api/news?limit=1&offset=1", nil, second)

	newsPath := "/api/news/" + id
	editorInput := contractObject{"title": "Corrected", "category": "WATER_LEVELS", "summary": "Updated summary", "imageUrl": "https://press.example/image.png"}
	edited := contractJSON[contractObject](t, call("PUT", newsPath, admin, editorInput, 200))
	wantNews["title"], wantNews["category"], wantNews["summary"], wantNews["imageUrl"] = "Corrected", "water_levels", "Updated summary", "https://press.example/image.png"
	if !maps.Equal(edited, wantNews) {
		t.Fatalf("edit response: %v", edited)
	}
	call("POST", newsPath+"/unpublish", service, nil, 403)
	hidden := contractJSON[contractObject](t, call("POST", newsPath+"/unpublish", admin, nil, 200))
	wantNews["published"] = false
	if !maps.Equal(hidden, wantNews) {
		t.Fatalf("unpublish response: %v", hidden)
	}

	retry := contractJSON[contractObject](t, call("POST", "/api/news", service, ingest, 201))
	if !maps.Equal(retry, wantNews) {
		t.Fatalf("duplicate changed editorial fields, ID or publication state: %v", retry)
	}
	list("/api/news", nil, second)
	list("/api/news/all?category=WATER_LEVELS", admin, wantNews)
	shown := contractJSON[contractObject](t, call("POST", newsPath+"/publish", admin, nil, 200))
	wantNews["published"] = true
	if !maps.Equal(shown, wantNews) {
		t.Fatalf("publish response: %v", shown)
	}
	list("/api/news?category=WATER_LEVELS", nil, wantNews)

	inactive := contractJSON[contractObject](t, call("POST", "/api/sources/"+sourceID+"/deactivate", admin, nil, 200))
	wantSource["active"] = false
	if !maps.Equal(inactive, wantSource) {
		t.Fatalf("inactive source: %v", inactive)
	}
	if found := findSource(contractJSON[[]contractObject](t, call("GET", "/api/sources", nil, nil, 200))); found != nil {
		t.Fatal("inactive source present in public list")
	}
	if found := findSource(contractJSON[[]contractObject](t, call("GET", "/api/sources/all", admin, nil, 200))); !maps.Equal(found, wantSource) {
		t.Fatal("inactive source absent from admin list")
	}
}
