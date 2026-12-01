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

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	newsusecase "github.com/Sanderr30/paddling/backend/internal/usecase/news"
	"github.com/google/uuid"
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
	s := &stubStore{result: entity.News{ID: id, Title: "River news", URL: "https://test.example/story",
		Category: "WATER_LEVELS", PublishedAt: time.Unix(0, 0).UTC(), Summary: "A summary", Published: true}}
	wantBody := map[string]any{"id": id.String(), "title": "River news", "url": "https://test.example/story",
		"category": "water_levels", "publishedAt": "1970-01-01T00:00:00Z", "summary": "A summary",
		"imageUrl": nil, "published": true}
	mux := testMux(s)
	tests := []struct {
		url, role string
		want      entity.NewsListQuery
	}{
		{"/api/news", "", entity.NewsListQuery{Limit: 20}},
		{"/api/news?offset=-1", "", entity.NewsListQuery{Limit: 20}},
		{"/api/news?limit=80000", "", entity.NewsListQuery{Limit: 80000}},
		{"/api/news/all?limit=20&offset=-19", "admin", entity.NewsListQuery{All: true, Limit: 20}},
		{"/api/news/all?category=WATER_LEVELS&limit=5&offset=8", "admin", entity.NewsListQuery{All: true, Category: "WATER_LEVELS", Limit: 5, Offset: 5}},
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
		message                  string
	}{
		{"GET", "/api/news/all", "service", "", 403, ""},
		{"POST", "/api/news", "admin", "{}", 403, ""},
		{"PUT", "/api/news/" + id, "service", "{}", 403, ""},
		{"POST", "/api/news/" + id + "/publish", "", "", 403, ""},
		{"POST", "/api/news/" + id + "/unpublish", "service", "", 403, ""},
		{"GET", "/api/news?category=routes", "", "", 400, "Некорректная категория новости"},
		{"GET", "/api/news?offset=2147483648", "", "", 400, "Некорректное смещение страницы"},
		{"GET", "/api/news?limit=invalid", "", "", 400, "limit должен быть положительным целым числом"},
		{"GET", "/api/news?limit=0", "", "", 400, "limit должен быть положительным целым числом"},
		{"GET", "/api/news?offset=-20", "", "", 400, "Некорректное смещение страницы"},
		{"PUT", "/api/news/no-id", "admin", "{}", 400, "Некорректный идентификатор новости"},
		{"PUT", "/api/news/" + id, "admin", `{"title":" ","category":"GENERAL"}`, 400, "title: Поле 'title' не может быть пустым"},
		{"PUT", "/api/news/" + id, "admin", `{"title":"A","category":"GEN"}`, 400, "Некорректная категория новости"},
		{"PUT", "/api/news/" + id, "admin", `{"title":"A","category":"GEAR","imageUrl":"https://site.test/a b"}`, 400, "Невалидный URL: 'https://site.test/a b'"},
		{"POST", "/api/news", "service", "{}", 400, "title: Поле 'title' не может быть пустым; category: Поле 'category' обязательно; url: Поле 'url' не может быть пустым; sourceId: Поле 'sourceId' обязательно; publishedAt: Поле 'publishedAt' обязательно"},
		{"POST", "/api/news", "service", `{"title":"A","url":"ftp://a","category":"GENERAL"}`, 400, "Невалидный URL: 'ftp://a'; sourceId: Поле 'sourceId' обязательно; publishedAt: Поле 'publishedAt' обязательно"},
		{"POST", "/api/news", "service", `{"title":"A","url":"bad URL","category":"GENERAL","sourceId":null,"publishedAt":null}`, 400, "Невалидный URL: 'bad URL'; sourceId: Поле 'sourceId' обязательно; publishedAt: Поле 'publishedAt' обязательно"},
	} {
		w := request(mux, tc.method, tc.path, tc.role, tc.body)
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
		if tc.message != "" {
			requireMessage(t, w, tc.message)
		}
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
