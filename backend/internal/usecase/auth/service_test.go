package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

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

func TestBootstrapKeepsExistingPassword(t *testing.T) {
	users := memoryUsers{}
	svc, err := New(users, "service-key", strings.Repeat("x", 32))
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Bootstrap(t.Context(), "editor", "first-password"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Bootstrap(t.Context(), "editor", "different-password"); err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(users["editor"]), []byte("first-password")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ user, password string }{{"editor", "different-password"}, {"missing", "first-password"}} {
		if _, err := svc.Login(t.Context(), tc.user, tc.password); !errors.Is(err, ErrInvalidCredentials) {
			t.Fatalf("login error = %v", err)
		}
	}
}

func TestSessionClaimsAndRoles(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("test-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		length int
		alg    string
	}{{32, "HS256"}, {48, "HS384"}, {64, "HS512"}} {
		t.Run(tc.alg, func(t *testing.T) {
			secret := strings.Repeat("x", tc.length)
			svc, err := New(memoryUsers{"editor": string(hash)}, "service-key", secret)
			if err != nil {
				t.Fatal(err)
			}
			session, err := svc.Login(t.Context(), "editor", "test-password")
			if err != nil {
				t.Fatal(err)
			}
			var claims jwt.RegisteredClaims
			token, err := jwt.ParseWithClaims(session, &claims, func(*jwt.Token) (any, error) { return []byte(secret), nil }, jwt.WithValidMethods([]string{tc.alg}))
			if err != nil {
				t.Fatal(err)
			}
			if !token.Valid || claims.Subject != "editor" || claims.ExpiresAt.Sub(claims.IssuedAt.Time) != 12*time.Hour {
				t.Fatal("unexpected session claims")
			}
			for _, test := range []struct {
				token, key string
				want       Role
			}{{"", "", Anonymous}, {"", "service-key", Parser}, {session, "", Administrator}, {session, "service-key", Administrator}} {
				if got := svc.Identify(test.token, test.key); got != test.want {
					t.Errorf("role = %d, want %d", got, test.want)
				}
			}
			claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
			expired, err := jwt.NewWithClaims(token.Method, claims).SignedString([]byte(secret))
			if err != nil {
				t.Fatal(err)
			}
			if got := svc.Identify(expired, ""); got != Anonymous {
				t.Errorf("expired session role = %d", got)
			}
		})
	}
}
