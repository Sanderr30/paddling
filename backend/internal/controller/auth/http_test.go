package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	usecase "github.com/Sanderr30/paddling/backend/internal/usecase/auth"
)

type authStub struct {
	login    func(string, string) (string, error)
	identify func(string, string) usecase.Role
}

func (s authStub) Login(_ context.Context, user, password string) (string, error) {
	return s.login(user, password)
}
func (s authStub) Identify(token, key string) usecase.Role { return s.identify(token, key) }

func TestLogin(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		err        error
		status     int
		shouldCall bool
	}{
		{"authenticated", `{"username":"editor","password":"secret"}`, nil, 200, true},
		{"credentials rejected", `{"username":"editor","password":"secret"}`, usecase.ErrInvalidCredentials, 401, true},
		{"signer failed", `{"username":"editor","password":"secret"}`, usecase.ErrIssueToken, 500, true},
		{"database unavailable", `{"username":"editor","password":"secret"}`, errors.New("unavailable"), 500, true},
		{"blank password", `{"username":"editor","password":" "}`, nil, 400, false},
		{"missing username", `{"password":"secret"}`, nil, 400, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			a := New(authStub{login: func(user, password string) (string, error) {
				called = true
				if user != "editor" || password != "secret" {
					t.Fatal("unexpected credentials passed to service")
				}
				return "session", tc.err
			}})
			w := httptest.NewRecorder()
			a.Login(w, httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(tc.body)))
			if w.Code != tc.status || called != tc.shouldCall {
				t.Fatalf("status = %d, called = %v", w.Code, called)
			}
			if w.Code == http.StatusOK {
				var body struct {
					Token string `json:"token"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Token != "session" {
					t.Fatal("missing token")
				}
			}
		})
	}
}
func TestGuards(t *testing.T) {
	for _, tc := range []struct {
		role           usecase.Role
		admin, service int
	}{
		{usecase.Anonymous, 401, 401}, {usecase.Administrator, 204, 403}, {usecase.Parser, 403, 204},
	} {
		a := New(authStub{identify: func(token, key string) usecase.Role {
			if token != "session" || key != "service-key" {
				t.Error("wrong credentials passed to service")
			}
			return tc.role
		}})
		r := httptest.NewRequest(http.MethodGet, "/api/news/all", nil)
		r.Header.Set("Authorization", "Bearer session")
		r.Header.Set("X-Api-Key", "service-key")
		for _, test := range []struct {
			guard  func(http.HandlerFunc) http.HandlerFunc
			status int
		}{{a.Admin, tc.admin}, {a.Service, tc.service}} {
			w := httptest.NewRecorder()
			test.guard(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })(w, r)
			if w.Code != test.status {
				t.Errorf("role %d status %d, want %d", tc.role, w.Code, test.status)
			}
		}
	}
}
