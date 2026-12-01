package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	usecase "github.com/Sanderr30/paddling/backend/internal/usecase/auth"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type memoryUsers map[string]string

func (m memoryUsers) PasswordHash(_ context.Context, username string) (string, bool, error) {
	hash, exists := m[username]
	return hash, exists, nil
}

func (m memoryUsers) CreateIfMissing(_ context.Context, username, hash string) error {
	if _, exists := m[username]; exists {
		return errors.New("unexpected duplicate bootstrap")
	}
	m[username] = hash
	return nil
}

func login(a *Controller, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	a.Login(w, httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body)))
	return w
}

func TestLoginAndBootstrap(t *testing.T) {
	users := memoryUsers{}
	svc, err := usecase.New(users, "service-key", strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}
	a := New(svc)
	if err := svc.Bootstrap(t.Context(), "editor", "first-password"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Bootstrap(t.Context(), "editor", "different-password"); err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(users["editor"]), []byte("first-password")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"username":"editor","password":"first-password"}`, 200},
		{`{"username":"editor","password":"different-password"}`, 401},
		{`{"username":"missing","password":"invalid"}`, 401},
		{`{"username":"editor","password":" "}`, 400},
		{`{"password":"secret"}`, 400},
	} {
		w := login(a, tc.body)
		if w.Code != tc.status {
			t.Errorf("status: got %d, want %d", w.Code, tc.status)
		}
	}
}

func TestJWTAndRoles(t *testing.T) {
	for _, tc := range []struct {
		length int
		alg    string
	}{{32, "HS256"}, {48, "HS384"}, {64, "HS512"}} {
		t.Run(tc.alg, func(t *testing.T) {
			secret := strings.Repeat("x", tc.length)
			users := memoryUsers{}
			svc, err := usecase.New(users, "service-key", secret)
			if err != nil {
				t.Fatal(err)
			}
			hash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
			if err != nil {
				t.Fatal(err)
			}
			users["editor"] = string(hash)
			a := New(svc)
			response := login(a, `{"username":"editor","password":"test-password"}`)
			var body struct {
				Token string `json:"token"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			var claims jwt.RegisteredClaims
			token, err := jwt.ParseWithClaims(body.Token, &claims, func(*jwt.Token) (any, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{tc.alg}))
			if err != nil {
				t.Fatal(err)
			}
			if !token.Valid || claims.Subject != "editor" || claims.ExpiresAt.Sub(claims.IssuedAt.Time) != 12*time.Hour {
				t.Fatal("unexpected session claims")
			}
			next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
			for _, test := range []struct {
				name, apiKey, token        string
				adminStatus, serviceStatus int
			}{
				{"anonymous", "", "", 401, 401},
				{"service", "service-key", "", 403, 204},
				{"admin", "", body.Token, 204, 403},
				{"both", "service-key", body.Token, 204, 403},
			} {
				t.Run(test.name, func(t *testing.T) {
					r := httptest.NewRequest(http.MethodGet, "/api/news/all", nil)
					if test.apiKey != "" {
						r.Header.Set("X-Api-Key", test.apiKey)
					}
					if test.token != "" {
						r.Header.Set("Authorization", "Bearer "+test.token)
					}
					for _, check := range []struct {
						guard  func(http.HandlerFunc) http.HandlerFunc
						status int
					}{{a.Admin, test.adminStatus}, {a.Service, test.serviceStatus}} {
						w := httptest.NewRecorder()
						check.guard(next)(w, r)
						if w.Code != check.status {
							t.Errorf("status: got %d want %d", w.Code, check.status)
						}
					}
				})
			}
		})
	}
}

func TestExpiredSessionNeedsLogin(t *testing.T) {
	secret := strings.Repeat("x", 32)
	svc, err := usecase.New(memoryUsers{}, "service-key", secret)
	if err != nil {
		t.Fatal(err)
	}
	a := New(svc)
	claims := jwt.RegisteredClaims{Subject: "editor", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/api/news/all", nil)
	r.Header.Set("Authorization", "Bearer "+signed)
	w := httptest.NewRecorder()
	a.Admin(func(http.ResponseWriter, *http.Request) { t.Fatal("expired session accepted") })(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", w.Code)
	}
}
