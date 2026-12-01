package news

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type stubStore struct {
	query   listQuery
	input   incoming
	updated editable
	id      uuid.UUID
	visible bool
	result  item
	err     error
}

func (s *stubStore) List(_ context.Context, q listQuery) ([]item, error) {
	s.query = q
	return []item{s.result}, s.err
}

func (s *stubStore) Ingest(_ context.Context, v incoming) (item, error) {
	s.input = v
	return s.result, s.err
}

func (s *stubStore) Update(_ context.Context, id uuid.UUID, v editable) (item, error) {
	s.id = id
	s.updated = v
	return s.result, s.err
}

func (s *stubStore) SetPublished(_ context.Context, id uuid.UUID, value bool) (item, error) {
	s.id = id
	s.visible = value
	return s.result, s.err
}

func testGuard(role string) httpapi.Guard {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Role") != role {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			next(w, r)
		}
	}
}

func testMux(s store) *http.ServeMux {
	mux := http.NewServeMux()
	handler{news: service{store: s}}.routes(mux, testGuard("admin"), testGuard("service"))
	return mux
}

func request(mux *http.ServeMux, method, url, role, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	r.Header.Set("Role", role)
	mux.ServeHTTP(w, r)
	return w
}

func TestNewsUseCasesWithoutHTTP(t *testing.T) {
	repo := new(stubStore)
	s := service{store: repo}
	if _, err := s.List(t.Context(), listQuery{Category: " ROUTES ", Limit: 3, Offset: 5}); err != nil {
		t.Fatal(err)
	}
	if repo.query != (listQuery{Category: "ROUTES", Limit: 3, Offset: 3}) {
		t.Fatalf("repository received %+v", repo.query)
	}

	s = service{} // Invalid input must be rejected before reaching storage.
	var invalid validationError
	if _, err := s.Ingest(t.Context(), incoming{}); !errors.As(err, &invalid) || !strings.Contains(invalid.Error(), "sourceId") {
		t.Fatalf("ingest error: %v", err)
	}
	if _, err := s.Update(t.Context(), uuid.New(), editable{Title: "Title", Category: "invalid"}); !errors.As(err, &invalid) {
		t.Fatalf("update error: %v", err)
	}
}

func TestFeed(t *testing.T) {
	id := uuid.New()
	s := &stubStore{result: item{ID: id, Title: "River news", URL: "https://test.example/story",
		Category: "water_levels", PublishedAt: time.Unix(0, 0).UTC(), Summary: "A summary", Published: true}}
	wantBody := map[string]any{"id": id.String(), "title": "River news", "url": "https://test.example/story",
		"category": "water_levels", "publishedAt": "1970-01-01T00:00:00Z", "summary": "A summary",
		"imageUrl": nil, "published": true}
	mux := testMux(s)
	tests := []struct {
		url, role string
		want      listQuery
	}{
		{"/api/news", "", listQuery{Limit: 20}},
		{"/api/news?offset=-1", "", listQuery{Limit: 20}},
		{"/api/news?limit=80000", "", listQuery{Limit: 80000}},
		{"/api/news/all?limit=20&offset=-19", "admin", listQuery{All: true, Limit: 20}},
		{"/api/news/all?category=WATER_LEVELS&limit=5&offset=8", "admin", listQuery{All: true, Category: "WATER_LEVELS", Limit: 5, Offset: 5}},
	}
	for _, tc := range tests {
		w := request(mux, "GET", tc.url, tc.role, "")
		if w.Code != 200 || s.query != tc.want {
			t.Fatalf("%s: status=%d query=%+v", tc.url, w.Code, s.query)
		}
		var body []map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body) != 1 {
			t.Fatalf("invalid feed: %s", w.Body)
		}
		row := body[0]
		if !maps.Equal(row, wantBody) {
			t.Fatalf("wrong response fields: %v", row)
		}
	}
}

func TestValidationAndGuards(t *testing.T) {
	mux := testMux(nil) // any attempt to call the repository fails the test
	id := uuid.NewString()
	for _, tc := range []struct {
		method, path, role, body string
		status                   int
	}{
		{"GET", "/api/news/all", "service", "", 403},
		{"POST", "/api/news", "admin", "{}", 403},
		{"PUT", "/api/news/" + id, "service", "{}", 403},
		{"POST", "/api/news/" + id + "/publish", "", "", 403},
		{"POST", "/api/news/" + id + "/unpublish", "service", "", 403},
		{"GET", "/api/news?category=routes", "", "", 400},
		{"GET", "/api/news?offset=2147483648", "", "", 400},
		{"GET", "/api/news?limit=0", "", "", 400},
		{"GET", "/api/news?offset=-20", "", "", 400},
		{"PUT", "/api/news/no-id", "admin", "{}", 400},
		{"PUT", "/api/news/" + id, "admin", `{"title":" ","category":"GENERAL"}`, 400},
		{"PUT", "/api/news/" + id, "admin", `{"title":"A","category":"GEN"}`, 400},
		{"PUT", "/api/news/" + id, "admin", `{"title":"A","category":"GEAR","imageUrl":"https://site.test/a b"}`, 400},
		{"POST", "/api/news", "service", "{}", 400},
		{"POST", "/api/news", "service", `{"title":"A","url":"ftp://a","category":"GENERAL"}`, 400},
	} {
		w := request(mux, tc.method, tc.path, tc.role, tc.body)
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
}

func TestMutations(t *testing.T) {
	s := new(stubStore)
	mux := testMux(s)
	id := uuid.New()
	body := fmt.Sprintf(`{"title":"original","category":"ROUTES","sourceId":"%s","url":"https://example.org/article","publishedAt":"2026-01-25T13:20:00+03:00"}`, id)
	w := request(mux, "POST", "/api/news", "service", body)
	if w.Code != 201 || s.input.SourceID == nil || *s.input.SourceID != id || s.input.Summary != "" || s.input.ImageURL != nil || s.input.PublishedAt.UTC().Hour() != 10 {
		t.Fatalf("ingest: status=%d payload=%+v", w.Code, s.input)
	}
	w = request(mux, "PUT", "/api/news/"+id.String(), "admin", `{"title":"new","category":"GEAR","summary":null,"imageUrl":null}`)
	if w.Code != 200 || s.id != id || s.updated != (editable{Title: "new", Category: "GEAR"}) {
		t.Fatalf("edit: status=%d payload=%+v", w.Code, s.updated)
	}
	for _, op := range []string{"publish", "unpublish"} {
		w = request(mux, "POST", "/api/news/"+id.String()+"/"+op, "admin", "")
		if w.Code != 200 || s.id != id || s.visible != (op == "publish") {
			t.Fatalf("%s: %d %v", op, w.Code, s.visible)
		}
	}
	s.err = notFound("Новость не найдена")
	w = request(mux, "POST", "/api/news/"+id.String()+"/publish", "admin", "")
	if w.Code != 404 || !strings.Contains(w.Body.String(), s.err.Error()) {
		t.Fatalf("not found: %d %s", w.Code, w.Body)
	}
}

// An isolated schema exercises the same foreign keys, enum and unique index used
// in production, including the concurrent parser retry path.
func TestPostgresNews(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration tests")
	}
	ctx := t.Context()
	control, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer control.Close()
	schema := "news_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := control.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := control.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("clean schema: %v", err)
		}
	}()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	migration, err := os.ReadFile("../../../app/src/main/resources/db/changelog/001-create-sources-and-news-tables.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	source := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO sources(id,name,slug,base_url) VALUES ($1,'Test','news','https://test.example')`, source); err != nil {
		t.Fatal(err)
	}
	store := postgres{pool}
	publishedAt := time.Date(2026, 1, 25, 11, 45, 0, 500000000, time.FixedZone("MSK", 3*3600))
	v := incoming{editable: editable{Title: "First", Category: "WATER_LEVELS"}, URL: "https://test.example/news", PublishedAt: &publishedAt, SourceID: &source}
	type result struct {
		item item
		err  error
	}
	const writers = 8
	results := make(chan result, writers)
	start := make(chan struct{})
	for range writers {
		go func() {
			<-start
			row, err := store.Ingest(ctx, v)
			results <- result{row, err}
		}()
	}
	close(start)
	var saved item
	for range writers {
		got := <-results
		if got.err != nil {
			t.Errorf("ingest: %v", got.err)
			continue
		}
		if saved.ID != uuid.Nil && saved.ID != got.item.ID {
			t.Errorf("multiple IDs for URL: %s vs %s", saved.ID, got.item.ID)
		}
		saved = got.item
	}
	if t.Failed() {
		return
	}
	if !saved.Published || saved.Category != "water_levels" || saved.ImageURL != nil || saved.PublishedAt.Location() != time.UTC || !saved.PublishedAt.Equal(publishedAt) {
		t.Fatalf("saved: %+v", saved)
	}
	updatedAt := func() time.Time {
		t.Helper()
		var ts time.Time
		if err := pool.QueryRow(ctx, "SELECT updated_at FROM news WHERE id=$1", saved.ID).Scan(&ts); err != nil {
			t.Fatal(err)
		}
		return ts
	}
	initialStamp := updatedAt()
	if _, err := store.SetPublished(ctx, saved.ID, false); err != nil {
		t.Fatal(err)
	}
	moderatedStamp := updatedAt()
	if !moderatedStamp.After(initialStamp) {
		t.Fatalf("moderation did not advance timestamp: %v -> %v", initialStamp, moderatedStamp)
	}
	if _, err := store.SetPublished(ctx, saved.ID, false); err != nil {
		t.Fatal(err)
	}
	if after := updatedAt(); !after.Equal(moderatedStamp) {
		t.Fatalf("timestamp changed on repeat moderation: %v -> %v", moderatedStamp, after)
	}
	unknown := uuid.New()
	v.SourceID = &unknown
	v.Title = "Duplicate from unknown source"
	again, err := store.Ingest(ctx, v)
	if err != nil || again.ID != saved.ID || again.Title != "First" || again.Published {
		t.Fatalf("duplicate changed original: %+v %v", again, err)
	}
	if after := updatedAt(); !after.Equal(moderatedStamp) {
		t.Fatalf("timestamp changed on duplicate import: %v -> %v", moderatedStamp, after)
	}
	v.URL = "https://test.example/another"
	_, err = store.Ingest(ctx, v)
	var missing notFound
	if !errors.As(err, &missing) {
		t.Fatalf("unknown source: %v", err)
	}
	revision := editable{Title: "Edited", Category: "GEAR", Summary: "description"}
	edited, err := store.Update(ctx, saved.ID, revision)
	if err != nil || edited.Published || edited.URL != saved.URL || edited.Category != "gear" {
		t.Fatalf("edit: %+v %v", edited, err)
	}
	editedStamp := updatedAt()
	if !editedStamp.After(moderatedStamp) {
		t.Fatalf("edit did not advance timestamp: %v -> %v", moderatedStamp, editedStamp)
	}
	if _, err := store.Update(ctx, saved.ID, revision); err != nil {
		t.Fatal(err)
	}
	if after := updatedAt(); !after.Equal(editedStamp) {
		t.Fatalf("timestamp changed on repeat edit: %v -> %v", editedStamp, after)
	}
	public, err := store.List(ctx, listQuery{Limit: 20})
	if err != nil || public == nil || len(public) != 0 {
		t.Fatalf("public hidden feed: %v %v", public, err)
	}
	all, err := store.List(ctx, listQuery{All: true, Category: "GEAR", Limit: 20})
	if err != nil || len(all) != 1 || all[0].ID != saved.ID {
		t.Fatalf("admin hidden feed: %v %v", all, err)
	}
}
