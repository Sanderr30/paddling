package news

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// item is the response shared by the public feed, parser and admin UI.
type item struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Category    string    `json:"category"`
	PublishedAt time.Time `json:"publishedAt"`
	Summary     string    `json:"summary"`
	ImageURL    *string   `json:"imageUrl"`
	Published   bool      `json:"published"`
}

type editable struct {
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Summary  string  `json:"summary"`
	ImageURL *string `json:"imageUrl"`
}

type incoming struct {
	editable
	URL         string     `json:"url"`
	PublishedAt *time.Time `json:"publishedAt"`
	SourceID    *uuid.UUID `json:"sourceId"`
}

type listQuery struct {
	All      bool
	Category string
	Limit    int
	Offset   int
}

type store interface {
	List(context.Context, listQuery) ([]item, error)
	Ingest(context.Context, incoming) (item, error)
	Update(context.Context, uuid.UUID, editable) (item, error)
	SetPublished(context.Context, uuid.UUID, bool) (item, error)
}

type handler struct{ store store }

func Register(mux *http.ServeMux, db *pgxpool.Pool, admin, service httpapi.Guard) {
	handler{postgres{db}}.routes(mux, admin, service)
}

func (h handler) routes(mux *http.ServeMux, admin, service httpapi.Guard) {
	mux.HandleFunc("GET /api/news", h.list(false))
	mux.HandleFunc("GET /api/news/all", admin(h.list(true)))
	mux.HandleFunc("POST /api/news", service(h.ingest))
	mux.HandleFunc("PUT /api/news/{id}", admin(h.update))
	mux.HandleFunc("POST /api/news/{id}/publish", admin(h.publish(true)))
	mux.HandleFunc("POST /api/news/{id}/unpublish", admin(h.publish(false)))
}

func validCategory(s string) bool {
	switch s {
	case "COMPETITIONS", "GEAR", "WATER_LEVELS", "ROUTES", "GENERAL":
		return true
	}
	return false
}

func (h handler) list(all bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		category := strings.TrimSpace(q.Get("category"))
		if category != "" && !validCategory(category) {
			httpapi.Error(w, http.StatusBadRequest, "Некорректная категория новости")
			return
		}
		limit, err := queryInt(q.Get("limit"), 20)
		if err != nil || limit <= 0 {
			httpapi.Error(w, http.StatusBadRequest, "limit должен быть положительным целым числом")
			return
		}
		offset, err := queryInt(q.Get("offset"), 0)
		// PageRequest.of(offset / limit, limit) truncates towards zero. Even
		// negative offsets smaller than one page in magnitude select page zero.
		pageOffset := offset / limit * limit
		if err != nil || pageOffset < 0 {
			httpapi.Error(w, http.StatusBadRequest, "Некорректное смещение страницы")
			return
		}
		rows, err := h.store.List(r.Context(), listQuery{all, category, limit, pageOffset})
		if err != nil {
			writeError(w, err)
			return
		}
		httpapi.JSON(w, http.StatusOK, rows)
	}
}

func queryInt(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	v, err := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
	return int(v), err
}

func validURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")) &&
		u.Hostname() != "" && strings.IndexFunc(s, unicode.IsSpace) == -1 && !strings.ContainsAny(s, "\\<>\"{}|`^")
}

func (v editable) validation() []string {
	var failures []string
	if strings.TrimSpace(v.Title) == "" {
		failures = append(failures, "title: Поле 'title' не может быть пустым")
	}
	switch {
	case v.Category == "":
		failures = append(failures, "category: Поле 'category' обязательно")
	case !validCategory(v.Category):
		failures = append(failures, "Некорректная категория новости")
	}
	if v.ImageURL != nil && !validURL(*v.ImageURL) {
		failures = append(failures, fmt.Sprintf("Невалидный URL: '%s'", *v.ImageURL))
	}
	return failures
}

func (h handler) ingest(w http.ResponseWriter, r *http.Request) {
	var v incoming
	if !httpapi.Decode(w, r, &v) {
		return
	}
	failures := v.validation()
	switch {
	case strings.TrimSpace(v.URL) == "":
		failures = append(failures, "url: Поле 'url' не может быть пустым")
	case !validURL(v.URL):
		failures = append(failures, fmt.Sprintf("Невалидный URL: '%s'", v.URL))
	}
	if v.SourceID == nil {
		failures = append(failures, "sourceId: Поле 'sourceId' обязательно")
	}
	if v.PublishedAt == nil {
		failures = append(failures, "publishedAt: Поле 'publishedAt' обязательно")
	}
	if len(failures) != 0 {
		httpapi.Error(w, http.StatusBadRequest, strings.Join(failures, "; "))
		return
	}
	saved, err := h.store.Ingest(r.Context(), v)
	writeItem(w, http.StatusCreated, saved, err)
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "Некорректный идентификатор новости")
	}
	return id, err == nil
}

func (h handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var v editable
	if !httpapi.Decode(w, r, &v) {
		return
	}
	if failures := v.validation(); len(failures) > 0 {
		httpapi.Error(w, http.StatusBadRequest, strings.Join(failures, "; "))
		return
	}
	saved, err := h.store.Update(r.Context(), id, v)
	writeItem(w, http.StatusOK, saved, err)
}

func (h handler) publish(value bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		saved, err := h.store.SetPublished(r.Context(), id, value)
		writeItem(w, http.StatusOK, saved, err)
	}
}

func writeItem(w http.ResponseWriter, status int, v item, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, status, v)
}

type notFound string

func (e notFound) Error() string { return string(e) }

func writeError(w http.ResponseWriter, err error) {
	var missing notFound
	if errors.As(err, &missing) {
		httpapi.Error(w, http.StatusNotFound, missing.Error())
		return
	}
	slog.Error("news storage failed", "error", err)
	httpapi.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
}
