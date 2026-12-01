package news

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	"github.com/google/uuid"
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

// SetPublished is a single atomic moderation operation implemented by the store.
type service struct{ store }

type validationError string

const (
	invalidLimit  validationError = "limit должен быть положительным целым числом"
	invalidOffset validationError = "Некорректное смещение страницы"
)

func (e validationError) Error() string { return string(e) }

type notFound string

func (e notFound) Error() string { return string(e) }

func validCategory(s string) bool {
	switch s {
	case "COMPETITIONS", "GEAR", "WATER_LEVELS", "ROUTES", "GENERAL":
		return true
	}
	return false
}

func (s service) List(ctx context.Context, q listQuery) ([]item, error) {
	q.Category = strings.TrimSpace(q.Category)
	if q.Category != "" && !validCategory(q.Category) {
		return nil, validationError("Некорректная категория новости")
	}
	if q.Limit <= 0 {
		return nil, invalidLimit
	}
	// Page offsets are rounded towards zero, matching the original feed.
	q.Offset = q.Offset / q.Limit * q.Limit
	if q.Offset < 0 {
		return nil, invalidOffset
	}
	return s.store.List(ctx, q)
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
	if v.ImageURL != nil && !httpapi.ValidURL(*v.ImageURL) {
		failures = append(failures, fmt.Sprintf("Невалидный URL: '%s'", *v.ImageURL))
	}
	return failures
}

func (s service) Ingest(ctx context.Context, v incoming) (item, error) {
	failures := v.validation()
	switch {
	case strings.TrimSpace(v.URL) == "":
		failures = append(failures, "url: Поле 'url' не может быть пустым")
	case !httpapi.ValidURL(v.URL):
		failures = append(failures, fmt.Sprintf("Невалидный URL: '%s'", v.URL))
	}
	if v.SourceID == nil {
		failures = append(failures, "sourceId: Поле 'sourceId' обязательно")
	}
	if v.PublishedAt == nil {
		failures = append(failures, "publishedAt: Поле 'publishedAt' обязательно")
	}
	if len(failures) != 0 {
		return item{}, validationError(strings.Join(failures, "; "))
	}
	return s.store.Ingest(ctx, v)
}

func (s service) Update(ctx context.Context, id uuid.UUID, v editable) (item, error) {
	if failures := v.validation(); len(failures) > 0 {
		return item{}, validationError(strings.Join(failures, "; "))
	}
	return s.store.Update(ctx, id, v)
}
