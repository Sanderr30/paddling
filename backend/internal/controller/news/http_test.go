package news

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	newsusecase "github.com/Sanderr30/paddling/backend/internal/usecase/news"
)

type stubStore struct {
	query   entity.NewsListQuery
	input   entity.NewsIngest
	updated entity.NewsEdit
	id      uuid.UUID
	visible bool
	result  entity.News
	err     error
}

func (s *stubStore) List(_ context.Context, q entity.NewsListQuery) ([]entity.News, error) {
	s.query = q
	return []entity.News{s.result}, s.err
}

func (s *stubStore) Ingest(_ context.Context, v entity.NewsIngest) (entity.News, error) {
	s.input = v
	return s.result, s.err
}

func (s *stubStore) Update(_ context.Context, id uuid.UUID, v entity.NewsEdit) (entity.News, error) {
	s.id = id
	s.updated = v
	return s.result, s.err
}

func (s *stubStore) SetPublished(_ context.Context, id uuid.UUID, value bool) (entity.News, error) {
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

func testMux(s newsusecase.Repository) *http.ServeMux {
	mux := http.NewServeMux()
	Register(mux, newsusecase.New(s), testGuard("admin"), testGuard("service"))
	return mux
}

func request(mux *http.ServeMux, method, url, role, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	r.Header.Set("Role", role)
	mux.ServeHTTP(w, r)
	return w
}

func TestFeed(t *testing.T) {
	id := uuid.New()
	store := &stubStore{result: entity.News{
		ID:          id,
		Title:       "River news",
		URL:         "https://test.example/story",
		Category:    "WATER_LEVELS",
		PublishedAt: time.Unix(0, 0).UTC(),
		Summary:     "A summary",
		Published:   true,
	}}
	wantBody := map[string]any{
		"id":          id.String(),
		"title":       "River news",
		"url":         "https://test.example/story",
		"category":    "water_levels",
		"publishedAt": "1970-01-01T00:00:00Z",
		"summary":     "A summary",
		"imageUrl":    nil,
		"published":   true,
	}
	mux := testMux(store)

	tests := []struct {
		url  string
		role string
		want entity.NewsListQuery
	}{
		{url: "/api/news", want: entity.NewsListQuery{Limit: 20}},
		{url: "/api/news?offset=-1", want: entity.NewsListQuery{Limit: 20}},
		{url: "/api/news?limit=80000", want: entity.NewsListQuery{Limit: 80000}},
		{url: "/api/news/all?limit=20&offset=-19", role: "admin", want: entity.NewsListQuery{All: true, Limit: 20}},
		{
			url:  "/api/news/all?category=WATER_LEVELS&limit=5&offset=8",
			role: "admin",
			want: entity.NewsListQuery{All: true, Category: "WATER_LEVELS", Limit: 5, Offset: 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			w := request(mux, "GET", tt.url, tt.role, "")
			if w.Code != 200 || store.query != tt.want {
				t.Fatalf("%s: status=%d query=%+v", tt.url, w.Code, store.query)
			}

			var body []map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body) != 1 {
				t.Fatalf("invalid feed: %s", w.Body)
			}

			row := body[0]
			if !maps.Equal(row, wantBody) {
				t.Fatalf("wrong response fields: %v", row)
			}
		})
	}
}

func TestValidationAndGuards(t *testing.T) {
	mux := testMux(nil) // any attempt to call the repository fails the test
	id := uuid.NewString()
	tests := []struct {
		name    string
		method  string
		path    string
		role    string
		body    string
		status  int
		message string
	}{
		{name: "parser reads admin feed", method: "GET", path: "/api/news/all", role: "service", status: 403},
		{name: "admin imports article", method: "POST", path: "/api/news", role: "admin", body: "{}", status: 403},
		{name: "parser edits article", method: "PUT", path: "/api/news/" + id, role: "service", body: "{}", status: 403},
		{name: "anonymous publishes article", method: "POST", path: "/api/news/" + id + "/publish", status: 403},
		{name: "parser hides article", method: "POST", path: "/api/news/" + id + "/unpublish", role: "service", status: 403},
		{
			name: "unknown category", method: "GET", path: "/api/news?category=routes",
			status:  400,
			message: "Некорректная категория новости",
		},
		{
			name: "offset overflow", method: "GET", path: "/api/news?offset=2147483648",
			status:  400,
			message: "Некорректное смещение страницы",
		},
		{
			name: "non-numeric limit", method: "GET", path: "/api/news?limit=invalid",
			status:  400,
			message: "limit должен быть положительным целым числом",
		},
		{
			name: "zero limit", method: "GET", path: "/api/news?limit=0",
			status:  400,
			message: "limit должен быть положительным целым числом",
		},
		{
			name: "negative page offset", method: "GET", path: "/api/news?offset=-20",
			status:  400,
			message: "Некорректное смещение страницы",
		},
		{
			name: "invalid article ID", method: "PUT", path: "/api/news/no-id", role: "admin",
			body: "{}", status: 400,
			message: "Некорректный идентификатор новости",
		},
		{
			name: "blank title", method: "PUT", path: "/api/news/" + id, role: "admin",
			body: `{"title":" ","category":"GENERAL"}`, status: 400,
			message: "title: Поле 'title' не может быть пустым",
		},
		{
			name: "unknown edit category", method: "PUT", path: "/api/news/" + id, role: "admin",
			body: `{"title":"A","category":"GEN"}`, status: 400,
			message: "Некорректная категория новости",
		},
		{
			name: "invalid image URL", method: "PUT", path: "/api/news/" + id, role: "admin",
			body: `{"title":"A","category":"GEAR","imageUrl":"https://site.test/a b"}`, status: 400,
			message: "Невалидный URL: 'https://site.test/a b'",
		},
		{
			name: "missing import fields", method: "POST", path: "/api/news", role: "service",
			body: "{}", status: 400,
			message: "title: Поле 'title' не может быть пустым; category: Поле 'category' обязательно; url: Поле 'url' не может быть пустым; sourceId: Поле 'sourceId' обязательно; publishedAt: Поле 'publishedAt' обязательно",
		},
		{
			name: "unsupported URL scheme", method: "POST", path: "/api/news", role: "service",
			body: `{"title":"A","url":"ftp://a","category":"GENERAL"}`, status: 400,
			message: "Невалидный URL: 'ftp://a'; sourceId: Поле 'sourceId' обязательно; publishedAt: Поле 'publishedAt' обязательно",
		},
		{
			name: "null source and date", method: "POST", path: "/api/news", role: "service",
			body: `{"title":"A","url":"bad URL","category":"GENERAL","sourceId":null,"publishedAt":null}`, status: 400,
			message: "Невалидный URL: 'bad URL'; sourceId: Поле 'sourceId' обязательно; publishedAt: Поле 'publishedAt' обязательно",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := request(mux, tt.method, tt.path, tt.role, tt.body)

			if w.Code != tt.status {
				t.Errorf("%s %s: got %d want %d", tt.method, tt.path, w.Code, tt.status)
			}
			if tt.message != "" {
				requireMessage(t, w, tt.message)
			}
		})
	}
}

func requireMessage(t *testing.T, w *httptest.ResponseRecorder, want string) {
	t.Helper()
	var response struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Message != want {
		t.Errorf("error message: got %q; want %q (%v)", response.Message, want, err)
	}
}

func TestMutations(t *testing.T) {
	s := new(stubStore)
	mux := testMux(s)
	id := uuid.New()
	body := fmt.Sprintf(`{"title":"original","category":"ROUTES","sourceId":"%s","url":"https://example.org/article","publishedAt":"2026-01-25T13:20:00+03:00"}`, id)
	w := request(mux, "POST", "/api/news", "service", body)
	if w.Code != 201 || s.input.SourceID != id || s.input.Summary != "" || s.input.ImageURL != nil || s.input.PublishedAt.UTC().Hour() != 10 {
		t.Fatalf("ingest: status=%d payload=%+v", w.Code, s.input)
	}
	w = request(mux, "PUT", "/api/news/"+id.String(), "admin", `{"title":"new","category":"GEAR","summary":null,"imageUrl":null}`)
	if w.Code != 200 || s.id != id || s.updated != (entity.NewsEdit{Title: "new", Category: "GEAR"}) {
		t.Fatalf("edit: status=%d payload=%+v", w.Code, s.updated)
	}
	w = request(mux, "PUT", "/api/news/"+id.String(), "admin", `{"title":"new","category":"GEAR","imageUrl":"https://test.example/pic.jpg"}`)
	if w.Code != 200 || s.updated.ImageURL == nil || *s.updated.ImageURL != "https://test.example/pic.jpg" {
		t.Fatalf("edit image: status=%d payload=%+v", w.Code, s.updated)
	}
	for _, op := range []string{"publish", "unpublish"} {
		w = request(mux, "POST", "/api/news/"+id.String()+"/"+op, "admin", "")
		if w.Code != 200 || s.id != id || s.visible != (op == "publish") {
			t.Fatalf("%s: %d %v", op, w.Code, s.visible)
		}
	}
	s.err = fmt.Errorf("store: %w", entity.NewsNotFound{ID: id, Cause: entity.ErrNewsNotFound})
	w = request(mux, "POST", "/api/news/"+id.String()+"/publish", "admin", "")
	if w.Code != 404 {
		t.Fatalf("missing article: %d %s", w.Code, w.Body)
	}
	requireMessage(t, w, "Новость "+id.String()+" не найдена")
	s.err = fmt.Errorf("store: %w", entity.NewsNotFound{ID: id, Cause: entity.ErrSourceNotFound})
	w = request(mux, "POST", "/api/news", "service", body)
	if w.Code != 404 {
		t.Fatalf("missing source: %d %s", w.Code, w.Body)
	}
	requireMessage(t, w, "Источник "+id.String()+" не найден")
}
