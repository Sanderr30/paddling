package sources

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type source struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Slug    string    `json:"slug"`
	BaseURL string    `json:"baseUrl"`
	Active  bool      `json:"active"`
}

type input struct {
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	BaseURL string `json:"baseUrl"`
}

type store interface {
	list(ctx context.Context, activeOnly bool) ([]source, error)
	create(ctx context.Context, in input) (source, error)
	update(ctx context.Context, id uuid.UUID, in input) (source, error)
	setActive(ctx context.Context, id uuid.UUID, active bool) (source, error)
}

type handler struct{ store store }

func Register(mux *http.ServeMux, db *pgxpool.Pool, admin httpapi.Guard) {
	handler{postgres{db}}.register(mux, admin)
}

func (h handler) register(mux *http.ServeMux, admin httpapi.Guard) {
	mux.HandleFunc("GET /api/sources", h.list(true))
	mux.HandleFunc("GET /api/sources/all", admin(h.list(false)))
	mux.HandleFunc("POST /api/sources", admin(h.create))
	mux.HandleFunc("PUT /api/sources/{sourceId}", admin(h.update))
	mux.HandleFunc("POST /api/sources/{sourceId}/activate", admin(h.setActive(true)))
	mux.HandleFunc("POST /api/sources/{sourceId}/deactivate", admin(h.setActive(false)))
}

func (h handler) list(activeOnly bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := h.store.list(r.Context(), activeOnly)
		if err != nil {
			internalError(w, err)
			return
		}
		httpapi.JSON(w, http.StatusOK, items)
	}
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	in, ok := readInput(w, r, true)
	if !ok {
		return
	}
	result, err := h.store.create(r.Context(), in)
	respond(w, http.StatusCreated, result, err, uuid.Nil, in)
}

func (h handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	in, ok := readInput(w, r, false)
	if !ok {
		return
	}
	result, err := h.store.update(r.Context(), id, in)
	respond(w, http.StatusOK, result, err, id, in)
}

func (h handler) setActive(active bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := readID(w, r)
		if !ok {
			return
		}
		result, err := h.store.setActive(r.Context(), id, active)
		respond(w, http.StatusOK, result, err, id, input{})
	}
}

func readID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	raw := r.PathValue("sourceId")
	id, err := uuid.Parse(raw)
	if err != nil || len(raw) != 36 {
		httpapi.Error(w, http.StatusBadRequest, "Некорректный идентификатор источника")
		return uuid.Nil, false
	}
	return id, true
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
var hostPattern = regexp.MustCompile(`(?i)^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*\.?$`)

func readInput(w http.ResponseWriter, r *http.Request, create bool) (input, bool) {
	var in input
	if create {
		if !httpapi.Decode(w, r, &in) {
			return in, false
		}
	} else {
		var editable struct {
			Name    string `json:"name"`
			BaseURL string `json:"baseUrl"`
		}
		if !httpapi.Decode(w, r, &editable) {
			return in, false
		}
		in.Name, in.BaseURL = editable.Name, editable.BaseURL
	}
	if message := in.validate(create); message != "" {
		httpapi.Error(w, http.StatusBadRequest, message)
		return in, false
	}
	return in, true
}

func (in input) validate(create bool) string {
	var messages []string
	require := func(field, value string) {
		if strings.TrimSpace(value) == "" {
			messages = append(messages, fmt.Sprintf("%s: Поле '%s' не может быть пустым", field, field))
		}
	}
	require("name", in.Name)
	if create {
		require("slug", in.Slug)
	}
	require("baseUrl", in.BaseURL)
	if len(messages) > 0 {
		return strings.Join(messages, "; ")
	}
	if create && !slugPattern.MatchString(in.Slug) {
		return fmt.Sprintf("Невалидный slug: '%s'", in.Slug)
	}
	if !validURL(in.BaseURL) {
		return fmt.Sprintf("Невалидный URL: '%s'", in.BaseURL)
	}
	return ""
}

func validURL(raw string) bool {
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return false
	}
	parsed, err := url.Parse(raw)
	if err != nil || strings.ContainsAny(raw, " <>\"{}|\\^`") {
		return false
	}
	host := parsed.Hostname()
	if strings.HasPrefix(parsed.Host, "[") {
		return strings.Contains(host, ":") && net.ParseIP(host) != nil
	}
	return hostPattern.MatchString(host)
}

var (
	errNotFound = errors.New("source not found")
	errSlugUsed = errors.New("source slug already in use")
	errURLUsed  = errors.New("source URL already in use")
)

func respond(w http.ResponseWriter, status int, result source, err error, id uuid.UUID, in input) {
	switch {
	case err == nil:
		httpapi.JSON(w, status, result)
	case errors.Is(err, errNotFound):
		httpapi.Error(w, http.StatusNotFound, "Источник "+id.String()+" не найден")
	case errors.Is(err, errSlugUsed):
		httpapi.Error(w, http.StatusBadRequest, "Источник со slug '"+in.Slug+"' уже существует")
	case errors.Is(err, errURLUsed):
		httpapi.Error(w, http.StatusBadRequest, "Источник с таким baseUrl уже существует")
	default:
		internalError(w, err)
	}
}

func internalError(w http.ResponseWriter, err error) {
	slog.Error("source repository failed", "error", err)
	httpapi.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
}
