package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	usecase "github.com/Sanderr30/paddling/backend/internal/usecase/auth"
)

type authService interface {
	Login(context.Context, string, string) (string, error)
	Identify(token, apiKey string) usecase.Role
}

type Controller struct {
	service authService
}

func New(service authService) *Controller {
	return &Controller{service: service}
}

func (c *Controller) Login(w http.ResponseWriter, r *http.Request) {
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

	token, err := c.service.Login(r.Context(), req.Username, req.Password)
	if err == nil {
		httpapi.JSON(w, http.StatusOK, map[string]string{"token": token})
		return
	}

	switch {
	case errors.Is(err, usecase.ErrInvalidCredentials):
		httpapi.Error(w, http.StatusUnauthorized, "Неверный логин или пароль")
	case errors.Is(err, usecase.ErrIssueToken):
		httpapi.Error(w, http.StatusInternalServerError, "Не удалось создать токен")
	default:
		httpapi.Error(w, http.StatusInternalServerError, "Не удалось проверить учётные данные")
	}
}

func (c *Controller) guard(required usecase.Role, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, hasBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !hasBearer {
			token = ""
		}

		role := c.service.Identify(token, r.Header.Get("X-Api-Key"))
		switch role {
		case required:
			next(w, r)
		case usecase.Anonymous:
			httpapi.Error(w, http.StatusUnauthorized, "Требуется заголовок X-Api-Key")
		default:
			httpapi.Error(w, http.StatusForbidden, "Доступ запрещён")
		}
	}
}

func (c *Controller) Admin(next http.HandlerFunc) http.HandlerFunc {
	return c.guard(usecase.Administrator, next)
}

func (c *Controller) Service(next http.HandlerFunc) http.HandlerFunc {
	return c.guard(usecase.Parser, next)
}
