package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrIssueToken         = errors.New("cannot sign session token")
)

type Repository interface {
	PasswordHash(ctx context.Context, username string) (hash string, found bool, err error)
	CreateIfMissing(ctx context.Context, username, hash string) error
}

type Passwords interface {
	Hash(password string) (string, error)
	Matches(hash, password string) bool
}

type Sessions interface {
	Issue(username string, issuedAt, expiresAt time.Time) (string, error)
	Valid(token string) bool
}

type Service struct {
	users     Repository
	passwords Passwords
	sessions  Sessions
	apiKey    []byte
}

func New(users Repository, passwords Passwords, sessions Sessions, apiKey string) *Service {
	return &Service{
		users:     users,
		passwords: passwords,
		sessions:  sessions,
		apiKey:    []byte(apiKey),
	}
}

func (a *Service) Bootstrap(ctx context.Context, username, password string) error {
	if strings.TrimSpace(username) == "" {
		return errors.New("bootstrap username must be set")
	}

	_, found, err := a.users.PasswordHash(ctx, username)
	if err != nil {
		return err
	}
	if found {
		return nil
	}

	if strings.TrimSpace(password) == "" {
		return errors.New("bootstrap password must be set")
	}

	hash, err := a.passwords.Hash(password)
	if err != nil {
		return err
	}

	return a.users.CreateIfMissing(ctx, username, hash)
}

func (a *Service) Login(ctx context.Context, username, password string) (string, error) {
	hash, found, err := a.users.PasswordHash(ctx, username)
	if err != nil {
		return "", err
	}
	if !found || !a.passwords.Matches(hash, password) {
		return "", ErrInvalidCredentials
	}

	issuedAt := time.Now()
	expiresAt := issuedAt.Add(12 * time.Hour)
	token, err := a.sessions.Issue(username, issuedAt, expiresAt)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrIssueToken, err)
	}

	return token, nil
}

type Role uint8

const (
	Anonymous Role = iota
	Administrator
	Parser
)

func (a *Service) Identify(tokenString, apiKey string) Role {
	if tokenString != "" && a.sessions.Valid(tokenString) {
		return Administrator
	}
	if apiKey != "" && subtle.ConstantTimeCompare([]byte(apiKey), a.apiKey) == 1 {
		return Parser
	}

	return Anonymous
}
