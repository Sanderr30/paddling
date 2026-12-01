package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	"github.com/golang-jwt/jwt/v4"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type users interface {
	passwordHash(ctx context.Context, username string) (hash string, found bool, err error)
	createIfMissing(ctx context.Context, username, hash string) error
}

type Auth struct {
	users  users
	apiKey []byte
	key    []byte
	method *jwt.SigningMethodHMAC
}

func New(pool *pgxpool.Pool, apiKey, jwtSecret string) (*Auth, error) {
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
	return &Auth{users: postgresUsers{pool}, apiKey: []byte(apiKey), key: []byte(jwtSecret), method: method}, nil
}

func (a *Auth) Bootstrap(ctx context.Context, username, password string) error {
	if strings.TrimSpace(username) == "" {
		return errors.New("bootstrap username must be set")
	}
	_, found, err := a.users.passwordHash(ctx, username)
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
	return a.users.createIfMissing(ctx, username, string(hash))
}

func (a *Auth) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !httpapi.Decode(w, r, &req) {
		return
	}
	var messages []string
	if strings.TrimSpace(req.Username) == "" {
		messages = append(messages, "username: Поле 'username' не может быть пустым")
	}
	if strings.TrimSpace(req.Password) == "" {
		messages = append(messages, "password: Поле 'password' не может быть пустым")
	}
	if len(messages) > 0 {
		httpapi.Error(w, http.StatusBadRequest, strings.Join(messages, "; "))
		return
	}
	hash, found, err := a.users.passwordHash(r.Context(), req.Username)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "Не удалось проверить учётные данные")
		return
	}
	if !found || bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil {
		httpapi.Error(w, http.StatusUnauthorized, "Неверный логин или пароль")
		return
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{Subject: req.Username, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(12 * time.Hour))}
	token, err := jwt.NewWithClaims(a.method, claims).SignedString(a.key)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "Не удалось создать токен")
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"token": token})
}

type role uint8

const (
	anonymous role = iota
	admin
	service
)

func (a *Auth) role(r *http.Request) role {
	if raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		var claims jwt.RegisteredClaims
		token, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return a.key, nil }, jwt.WithValidMethods([]string{a.method.Alg()}))
		if err == nil && token.Valid && claims.Subject != "" && claims.ExpiresAt != nil {
			return admin
		}
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Api-Key")), a.apiKey) == 1 {
		return service
	}
	return anonymous
}

func (a *Auth) guard(required role, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch a.role(r) {
		case required:
			next(w, r)
		case anonymous:
			httpapi.Error(w, http.StatusUnauthorized, "Требуется заголовок X-Api-Key")
		default:
			httpapi.Error(w, http.StatusForbidden, "Доступ запрещён")
		}
	}
}

func (a *Auth) Admin(next http.HandlerFunc) http.HandlerFunc   { return a.guard(admin, next) }
func (a *Auth) Service(next http.HandlerFunc) http.HandlerFunc { return a.guard(service, next) }
