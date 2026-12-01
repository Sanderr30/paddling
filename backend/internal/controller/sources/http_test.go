package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	sourceusecase "github.com/Sanderr30/paddling/backend/internal/usecase/sources"
	"github.com/google/uuid"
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
	s.called, s.in = "create", input{name, slug, baseURL}
	return s.result, s.err
}
func (s *stubStore) Update(_ context.Context, id uuid.UUID, name, baseURL string) (entity.Source, error) {
	s.called, s.id, s.in = "update", id, input{name, "", baseURL}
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
	item := entity.Source{ID: id, Name: "Новости", Slug: "news-42", BaseURL: "https://news.example", Active: true}
	wantBody := input{item.Name, item.Slug, item.BaseURL}
	body := `{"name":"Новости","slug":"news-42","baseUrl":"https://news.example"}`
	base := "/api/sources"
	object := base + "/" + id.String()
	for _, tc := range []struct {
		method, path, called string
		status               int
		auth, flag           bool
		wantID               uuid.UUID
	}{
		{"GET", base, "list", 200, false, true, uuid.Nil},
		{"GET", base + "/all", "list", 200, true, false, uuid.Nil},
		{"POST", base, "create", 201, true, false, uuid.Nil},
		{"PUT", object, "update", 200, true, false, id},
		{"POST", object + "/activate", "toggle", 200, true, true, id},
		{"POST", object + "/deactivate", "toggle", 200, true, false, id},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			s := &stubStore{result: item}
			if tc.auth {
				w := serve(s, tc.method, tc.path, body, false)
				if w.Code != http.StatusUnauthorized || s.called != "" {
					t.Fatal("admin guard failed")
				}
			}
			w := serve(s, tc.method, tc.path, body, tc.auth)
			if w.Code != tc.status || s.called != tc.called || s.flag != tc.flag || s.id != tc.wantID {
				t.Fatalf("status %d, call %+v", w.Code, s)
			}
			if tc.called == "create" || tc.called == "update" {
				expected := wantBody
				if tc.called == "update" {
					expected.Slug = ""
				}
				if s.in != expected {
					t.Fatalf("body %+v", s.in)
				}
			}
			var received map[string]any
			if tc.called == "list" {
				var list []map[string]any
				if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil || len(list) != 1 {
					t.Fatal(w.Body.String())
				}
				received = list[0]
			} else if err := json.Unmarshal(w.Body.Bytes(), &received); err != nil {
				t.Fatal(err)
			}
			if len(received) != 5 || received["id"] != id.String() || received["name"] != item.Name || received["slug"] != item.Slug || received["baseUrl"] != item.BaseURL || received["active"] != item.Active {
				t.Fatal(received)
			}
		})
	}
}

func TestInvalidRequests(t *testing.T) {
	const path = "/api/sources"
	const item = path + "/7d63ae68-ef56-42bd-a2cd-b4c876f3e46a"
	for _, req := range []struct{ method, path, body, message string }{
		{"POST", path, "{", "Некорректное тело запроса"},
		{"POST", path, `{"name":"Name","slug":"feed"}`, "baseUrl: Поле 'baseUrl' не может быть пустым"},
		{"PUT", item, `{"name":"Name"}`, "baseUrl: Поле 'baseUrl' не может быть пустым"},
		{"POST", path, `{}`, "name: Поле 'name' не может быть пустым; slug: Поле 'slug' не может быть пустым; baseUrl: Поле 'baseUrl' не может быть пустым"},
		{"PUT", item, `{}`, "name: Поле 'name' не может быть пустым; baseUrl: Поле 'baseUrl' не может быть пустым"},
		{"POST", path, `{"name":"Name","slug":"bad_slug","baseUrl":"bad-url"}`, "Невалидный slug: 'bad_slug'"},
		{"PUT", item, `{"name":"Name","baseUrl":"bad-url"}`, "Невалидный URL: 'bad-url'"},
		{"POST", path + "/not-a-uuid/activate", "", "Некорректный идентификатор источника"},
	} {
		s := &stubStore{}
		w := serve(s, req.method, req.path, req.body, true)
		if w.Code != 400 || s.called != "" {
			t.Fatalf("%s %s: %d / %q", req.method, req.path, w.Code, s.called)
		}
		var payload map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || len(payload) != 2 || payload["message"] != req.message || payload["time"] == "" {
			t.Fatalf("%s %s: %s", req.method, req.path, w.Body.String())
		}
	}
}

func TestStorageFailures(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{
		{entity.ErrSourceSlugUsed, 400},
		{entity.ErrSourceURLUsed, 400},
		{entity.ErrSourceNotFound, 404},
		{errors.New("connection failed"), 500},
	} {
		w := serve(&stubStore{err: tc.err}, "PUT", "/api/sources/dac2d99c-bee3-469e-885a-4076805dded2", `{"name":"Name","baseUrl":"https://example.com"}`, true)
		var payload map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || payload["message"] == "" || payload["time"] == "" || w.Code != tc.status {
			t.Fatalf("%d: %s", w.Code, w.Body.String())
		}
	}
}
