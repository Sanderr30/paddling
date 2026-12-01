package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type stubStore struct {
	called string
	id     uuid.UUID
	in     input
	flag   bool
	result source
	err    error
}

func (s *stubStore) list(_ context.Context, activeOnly bool) ([]source, error) {
	s.called, s.flag = "list", activeOnly
	return []source{s.result}, s.err
}
func (s *stubStore) create(_ context.Context, in input) (source, error) {
	s.called, s.in = "create", in
	return s.result, s.err
}
func (s *stubStore) update(_ context.Context, id uuid.UUID, in input) (source, error) {
	s.called, s.id, s.in = "update", id, in
	return s.result, s.err
}
func (s *stubStore) setActive(_ context.Context, id uuid.UUID, active bool) (source, error) {
	s.called, s.id, s.flag = "toggle", id, active
	return s.result, s.err
}

func serve(s *stubStore, method, path, body string, authenticated bool) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	handler{s}.register(mux, func(next http.HandlerFunc) http.HandlerFunc {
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
	item := source{id, "Новости", "news-42", "https://news.example", true}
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

func TestInputValidation(t *testing.T) {
	valid := input{"Name", "feed-2", "https://example.com/feed"}
	for _, tc := range []struct {
		in      input
		create  bool
		invalid string
	}{
		{valid, true, ""},
		{input{"Second name", "", "https://example.com/feed"}, false, ""},
		{input{"Name", "", "http://[::1]:8000/"}, false, ""},
		{input{" ", "", ""}, true, "name: Поле 'name'"},
		{input{"Name", "bad_slug", valid.BaseURL}, true, "Невалидный slug"},
		{input{"Name", "feed", "ftp://example.com"}, true, "Невалидный URL"},
		{input{"Name", "feed", "//example.com"}, true, "Невалидный URL"},
		{input{"Name", "feed", "https://example.com/with space"}, true, "Невалидный URL"},
	} {
		got := tc.in.validate(tc.create)
		if tc.invalid == "" && got != "" || !strings.Contains(got, tc.invalid) {
			t.Fatalf("input %+v: %q, wanted %q", tc.in, got, tc.invalid)
		}
	}
	for _, req := range []struct{ method, path, body string }{
		{"POST", "/api/sources", "{"},
		{"POST", "/api/sources", `{"name":"Name","slug":"feed"}`},
		{"PUT", "/api/sources/7d63ae68-ef56-42bd-a2cd-b4c876f3e46a", `{"name":"Name"}`},
		{"POST", "/api/sources/not-a-uuid/activate", ""},
	} {
		s := &stubStore{}
		w := serve(s, req.method, req.path, req.body, true)
		if w.Code != 400 || s.called != "" {
			t.Fatalf("%s %s: %d / %q", req.method, req.path, w.Code, s.called)
		}
	}
}

type errorRow struct{ err error }

func (r errorRow) Scan(...any) error { return r.err }

func TestStorageFailures(t *testing.T) {
	internal := errors.New("connection failed")
	for _, tc := range []struct {
		err, want error
		status    int
	}{
		{&pgconn.PgError{Code: "23505", ConstraintName: "sources_slug_key"}, errSlugUsed, 400},
		{&pgconn.PgError{Code: "23505", ConstraintName: "sources_base_url_key"}, errURLUsed, 400},
		{pgx.ErrNoRows, errNotFound, 404},
		{internal, internal, 500},
	} {
		_, got := readSource(errorRow{tc.err})
		if !errors.Is(got, tc.want) {
			t.Fatalf("got %v; want %v", got, tc.want)
		}
		w := serve(&stubStore{err: got}, "PUT", "/api/sources/dac2d99c-bee3-469e-885a-4076805dded2", `{"name":"Name","baseUrl":"https://example.com"}`, true)
		var payload map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || payload["message"] == "" || payload["time"] == "" || w.Code != tc.status {
			t.Fatalf("%d: %s", w.Code, w.Body.String())
		}
	}
}
