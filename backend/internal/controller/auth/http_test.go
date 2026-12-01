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

func (s authStub) Identify(token, key string) usecase.Role {
	return s.identify(token, key)
}

func TestLogin(t *testing.T) {
	const credentials = `{"username":"editor","password":"secret"}`

	tests := []struct {
		name, body string
		err        error
		status     int
		shouldCall bool
	}{
		{name: "authenticated", body: credentials, status: http.StatusOK, shouldCall: true},
		{name: "credentials rejected", body: credentials, err: usecase.ErrInvalidCredentials, status: http.StatusUnauthorized, shouldCall: true},
		{name: "signer failed", body: credentials, err: usecase.ErrIssueToken, status: http.StatusInternalServerError, shouldCall: true},
		{name: "database unavailable", body: credentials, err: errors.New("unavailable"), status: http.StatusInternalServerError, shouldCall: true},
		{name: "blank password", body: `{"username":"editor","password":" "}`, status: http.StatusBadRequest},
		{name: "missing username", body: `{"password":"secret"}`, status: http.StatusBadRequest},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			service := authStub{
				login: func(user, password string) (string, error) {
					called = true
					if user != "editor" || password != "secret" {
						t.Fatal("unexpected credentials passed to service")
					}
					return "session", tc.err
				},
			}
			controller := New(service)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(tc.body))

			controller.Login(w, r)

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
	tests := []struct {
		role           usecase.Role
		admin, service int
	}{
		{role: usecase.Anonymous, admin: http.StatusUnauthorized, service: http.StatusUnauthorized},
		{role: usecase.Administrator, admin: http.StatusNoContent, service: http.StatusForbidden},
		{role: usecase.Parser, admin: http.StatusForbidden, service: http.StatusNoContent},
	}

	for _, tc := range tests {
		service := authStub{
			identify: func(token, key string) usecase.Role {
				if token != "session" || key != "service-key" {
					t.Error("wrong credentials passed to service")
				}
				return tc.role
			},
		}
		controller := New(service)
		r := httptest.NewRequest(http.MethodGet, "/api/news/all", nil)
		r.Header.Set("Authorization", "Bearer session")
		r.Header.Set("X-Api-Key", "service-key")

		guards := []struct {
			guard  func(http.HandlerFunc) http.HandlerFunc
			status int
		}{
			{guard: controller.Admin, status: tc.admin},
			{guard: controller.Service, status: tc.service},
		}

		for _, test := range guards {
			w := httptest.NewRecorder()
			next := func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}
			test.guard(next)(w, r)

			if w.Code != test.status {
				t.Errorf("role %d status %d, want %d", tc.role, w.Code, test.status)
			}
		}
	}
}
