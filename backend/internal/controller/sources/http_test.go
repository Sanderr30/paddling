package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	sourceusecase "github.com/Sanderr30/paddling/backend/internal/usecase/sources"
)

type input struct{ Name, Slug, BaseURL string }

type stubStore struct {
	called string
	id     uuid.UUID
	in     input
	flag   bool
	result entity.Source
	err    error
}

func (s *stubStore) List(_ context.Context, activeOnly bool) ([]entity.Source, error) {
	s.called, s.flag = "list", activeOnly
	return []entity.Source{s.result}, s.err
}

func (s *stubStore) Create(_ context.Context, name, slug, baseURL string) (entity.Source, error) {
	s.called, s.in = "create", input{Name: name, Slug: slug, BaseURL: baseURL}
	return s.result, s.err
}

func (s *stubStore) Update(_ context.Context, id uuid.UUID, name, baseURL string) (entity.Source, error) {
	s.called, s.id, s.in = "update", id, input{Name: name, BaseURL: baseURL}
	return s.result, s.err
}

func (s *stubStore) SetActive(_ context.Context, id uuid.UUID, active bool) (entity.Source, error) {
	s.called, s.id, s.flag = "toggle", id, active
	return s.result, s.err
}

func serve(s *stubStore, method, path, body string, authenticated bool) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	Register(mux, sourceusecase.New(s), func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !authenticated {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next(w, r)
		}
	})
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestSourceContract(t *testing.T) {
	id := uuid.MustParse("86156ddc-f60a-43c6-bbf7-f76a67b60a8d")
	item := entity.Source{
		ID:      id,
		Name:    "Новости",
		Slug:    "news-42",
		BaseURL: "https://news.example",
		Active:  true,
	}
	wantBody := input{Name: item.Name, Slug: item.Slug, BaseURL: item.BaseURL}
	wantResponse := map[string]any{
		"id":      id.String(),
		"name":    item.Name,
		"slug":    item.Slug,
		"baseUrl": item.BaseURL,
		"active":  item.Active,
	}
	body := `{"name":"Новости","slug":"news-42","baseUrl":"https://news.example"}`
	base := "/api/sources"
	object := base + "/" + id.String()

	tests := []struct {
		method, path string
		auth         bool
		status       int
		called       string
		flag         bool
		wantID       uuid.UUID
	}{
		{method: "GET", path: base, status: 200, called: "list", flag: true},
		{method: "GET", path: base + "/all", auth: true, status: 200, called: "list"},
		{method: "POST", path: base, auth: true, status: 201, called: "create"},
		{method: "PUT", path: object, auth: true, status: 200, called: "update", wantID: id},
		{method: "POST", path: object + "/activate", auth: true, status: 200, called: "toggle", flag: true, wantID: id},
		{method: "POST", path: object + "/deactivate", auth: true, status: 200, called: "toggle", wantID: id},
	}

	for _, tt := range tests {
		t.Run(tt.method+tt.path, func(t *testing.T) {
			s := &stubStore{result: item}
			if tt.auth {
				w := serve(s, tt.method, tt.path, body, false)
				if w.Code != http.StatusUnauthorized || s.called != "" {
					t.Fatal("admin guard failed")
				}
			}

			w := serve(s, tt.method, tt.path, body, tt.auth)
			if w.Code != tt.status || s.called != tt.called || s.flag != tt.flag || s.id != tt.wantID {
				t.Fatalf("status %d, call %+v", w.Code, s)
			}
			if tt.called == "create" || tt.called == "update" {
				expected := wantBody
				if tt.called == "update" {
					expected.Slug = ""
				}
				if s.in != expected {
					t.Fatalf("body %+v", s.in)
				}
			}

			var received map[string]any
			if tt.called == "list" {
				var list []map[string]any
				if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 {
					t.Fatal(w.Body.String())
				}
				received = list[0]
			} else if err := json.Unmarshal(w.Body.Bytes(), &received); err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(received, wantResponse) {
				t.Fatalf("source response = %v, want %v", received, wantResponse)
			}
		})
	}
}

func TestInvalidRequests(t *testing.T) {
	const path = "/api/sources"
	const item = path + "/7d63ae68-ef56-42bd-a2cd-b4c876f3e46a"

	tests := []struct{ method, path, body, message string }{
		{"POST", path, "{", "Некорректное тело запроса"},
		{"POST", path, `{"name":"Name","slug":"feed"}`, "baseUrl: Поле 'baseUrl' не может быть пустым"},
		{"PUT", item, `{"name":"Name"}`, "baseUrl: Поле 'baseUrl' не может быть пустым"},
		{"POST", path, `{}`, "name: Поле 'name' не может быть пустым; slug: Поле 'slug' не может быть пустым; baseUrl: Поле 'baseUrl' не может быть пустым"},
		{"PUT", item, `{}`, "name: Поле 'name' не может быть пустым; baseUrl: Поле 'baseUrl' не может быть пустым"},
		{"POST", path, `{"name":"Name","slug":"bad_slug","baseUrl":"bad-url"}`, "Невалидный slug: 'bad_slug'"},
		{"PUT", item, `{"name":"Name","baseUrl":"bad-url"}`, "Невалидный URL: 'bad-url'"},
		{"POST", path + "/not-a-uuid/activate", "", "Некорректный идентификатор источника"},
	}

	for _, tt := range tests {
		s := &stubStore{}
		w := serve(s, tt.method, tt.path, tt.body, true)
		if w.Code != 400 || s.called != "" {
			t.Fatalf("%s %s: %d / %q", tt.method, tt.path, w.Code, s.called)
		}
		var payload map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || len(payload) != 2 || payload["message"] != tt.message || payload["time"] == "" {
			t.Fatalf("%s %s: %s", tt.method, tt.path, w.Body.String())
		}
	}
}

func TestStorageFailures(t *testing.T) {
	tests := []struct {
		err    error
		status int
	}{
		{entity.ErrSourceSlugUsed, 400},
		{entity.ErrSourceURLUsed, 400},
		{entity.ErrSourceNotFound, 404},
		{errors.New("connection failed"), 500},
	}

	for _, tt := range tests {
		w := serve(&stubStore{err: tt.err}, "PUT", "/api/sources/dac2d99c-bee3-469e-885a-4076805dded2", `{"name":"Name","baseUrl":"https://example.com"}`, true)
		var payload map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || payload["message"] == "" || payload["time"] == "" || w.Code != tt.status {
			t.Fatalf("%d: %s", w.Code, w.Body.String())
		}
	}
}
