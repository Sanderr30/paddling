package auth

import (
	"context"
	"errors"
	"testing"
	"time"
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

type testPasswords struct{}

func (testPasswords) Hash(password string) (string, error) {
	return "hash-" + password, nil
}

func (testPasswords) Matches(hash, password string) bool {
	return hash == "hash-"+password
}

type testSessions struct {
	issue func(string, time.Time, time.Time) (string, error)
}

func (s testSessions) Issue(name string, start, end time.Time) (string, error) {
	return s.issue(name, start, end)
}

func (testSessions) Valid(token string) bool {
	return token == "session"
}

func TestBootstrapKeepsExistingPassword(t *testing.T) {
	users := memoryUsers{}
	service := New(users, testPasswords{}, testSessions{}, "service-key")

	if err := service.Bootstrap(t.Context(), "editor", "first-password"); err != nil {
		t.Fatal(err)
	}

	if err := service.Bootstrap(t.Context(), "editor", "different-password"); err != nil {
		t.Fatal(err)
	}

	if users["editor"] != "hash-first-password" {
		t.Fatal("bootstrap replaced the existing hash")
	}

	tests := []struct {
		user     string
		password string
	}{
		{user: "editor", password: "different-password"},
		{user: "missing", password: "first-password"},
	}

	for _, tc := range tests {
		if _, err := service.Login(t.Context(), tc.user, tc.password); !errors.Is(err, ErrInvalidCredentials) {
			t.Errorf("login error = %v", err)
		}
	}
}

func TestIssueSession(t *testing.T) {
	var signErr error
	users := memoryUsers{"editor": "hash-password"}
	sessions := testSessions{
		issue: func(user string, start, end time.Time) (string, error) {
			if user != "editor" || end.Sub(start) != 12*time.Hour {
				t.Error("wrong session owner or duration")
			}
			return "session", signErr
		},
	}
	service := New(users, testPasswords{}, sessions, "service-key")

	token, err := service.Login(t.Context(), "editor", "password")
	if err != nil || token != "session" {
		t.Fatalf("login error %v, token issued %v", err, token != "")
	}

	signErr = errors.New("signing failed")
	if _, err := service.Login(t.Context(), "editor", "password"); !errors.Is(err, ErrIssueToken) {
		t.Errorf("signing error = %v", err)
	}
}

func TestRolePriority(t *testing.T) {
	service := New(memoryUsers{}, testPasswords{}, testSessions{}, "service-key")
	tests := []struct {
		token, key string
		want       Role
	}{
		{want: Anonymous},
		{key: "service-key", want: Parser},
		{token: "session", want: Administrator},
		{token: "session", key: "service-key", want: Administrator},
		{token: "expired", want: Anonymous},
		{token: "expired", key: "service-key", want: Parser},
	}

	for _, tc := range tests {
		if got := service.Identify(tc.token, tc.key); got != tc.want {
			t.Errorf("role = %d, want %d", got, tc.want)
		}
	}
}
