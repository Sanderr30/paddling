package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrIssueToken         = errors.New("cannot sign session token")
)

type Repository interface {
	PasswordHash(ctx context.Context, username string) (hash string, found bool, err error)
	CreateIfMissing(ctx context.Context, username, hash string) error
}

type Service struct {
	users  Repository
	apiKey []byte
	key    []byte
	method *jwt.SigningMethodHMAC
}

func New(store Repository, apiKey, jwtSecret string) (*Service, error) {
	if apiKey == "" {
		return nil, errors.New("API_KEY must be configured")
	}
	// JJWT selects the HMAC algorithm by the number of bytes in the UTF-8 key.
	var method *jwt.SigningMethodHMAC
	switch {
	case len(jwtSecret) >= 64:
		method = jwt.SigningMethodHS512
	case len(jwtSecret) >= 48:
		method = jwt.SigningMethodHS384
	case len(jwtSecret) >= 32:
		method = jwt.SigningMethodHS256
	default:
		return nil, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	return &Service{users: store, apiKey: []byte(apiKey), key: []byte(jwtSecret), method: method}, nil
}

func (a *Service) Bootstrap(ctx context.Context, username, password string) error {
	if strings.TrimSpace(username) == "" {
		return errors.New("bootstrap username must be set")
	}
	_, found, err := a.users.PasswordHash(ctx, username)
	if err != nil || found {
		return err
	}
	if strings.TrimSpace(password) == "" {
		return errors.New("bootstrap password must be set")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return a.users.CreateIfMissing(ctx, username, string(hash))
}

func (a *Service) Login(ctx context.Context, username, password string) (string, error) {
	hash, found, err := a.users.PasswordHash(ctx, username)
	if err != nil {
		return "", err
	}
	if !found || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", ErrInvalidCredentials
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{Subject: username, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(12 * time.Hour))}
	token, err := jwt.NewWithClaims(a.method, claims).SignedString(a.key)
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
	if tokenString != "" {
		var claims jwt.RegisteredClaims
		token, err := jwt.ParseWithClaims(tokenString, &claims, func(*jwt.Token) (any, error) { return a.key, nil }, jwt.WithValidMethods([]string{a.method.Alg()}))
		if err == nil && token.Valid && claims.Subject != "" && claims.ExpiresAt != nil {
			return Administrator
		}
	}
	if subtle.ConstantTimeCompare([]byte(apiKey), a.apiKey) == 1 {
		return Parser
	}
	return Anonymous
}
