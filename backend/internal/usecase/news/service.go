package news

import (
	"context"
	"fmt"
	"strings"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/validation"
	"github.com/google/uuid"
)

type Repository interface {
	List(context.Context, entity.NewsListQuery) ([]entity.News, error)
	Ingest(context.Context, entity.NewsIngest) (entity.News, error)
	Update(context.Context, uuid.UUID, entity.NewsEdit) (entity.News, error)
	SetPublished(context.Context, uuid.UUID, bool) (entity.News, error)
}

type Service struct{ repository Repository }

func New(repository Repository) *Service { return &Service{repository: repository} }

const (
	InvalidLimit  entity.NewsValidationError = "limit должен быть положительным целым числом"
	InvalidOffset entity.NewsValidationError = "Некорректное смещение страницы"
)

func validCategory(s string) bool {
	switch s {
	case "COMPETITIONS", "GEAR", "WATER_LEVELS", "ROUTES", "GENERAL":
		return true
	}
	return false
}

func (s *Service) List(ctx context.Context, q entity.NewsListQuery) ([]entity.News, error) {
	q.Category = strings.TrimSpace(q.Category)
	if q.Category != "" && !validCategory(q.Category) {
		return nil, entity.NewsValidationError("Некорректная категория новости")
	}
	if q.Limit <= 0 {
		return nil, InvalidLimit
	}
	// Page offsets are rounded towards zero, matching the original feed.
	q.Offset = q.Offset / q.Limit * q.Limit
	if q.Offset < 0 {
		return nil, InvalidOffset
	}
	return s.repository.List(ctx, q)
}

func validateEdit(v entity.NewsEdit) []string {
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
	if v.ImageURL != nil && !validation.ValidURL(*v.ImageURL) {
		failures = append(failures, fmt.Sprintf("Невалидный URL: '%s'", *v.ImageURL))
	}
	return failures
}

func (s *Service) Ingest(ctx context.Context, v entity.NewsIngest) (entity.News, error) {
	failures := validateEdit(v.NewsEdit)
	switch {
	case strings.TrimSpace(v.URL) == "":
		failures = append(failures, "url: Поле 'url' не может быть пустым")
	case !validation.ValidURL(v.URL):
		failures = append(failures, fmt.Sprintf("Невалидный URL: '%s'", v.URL))
	}
	if v.SourceID == nil {
		failures = append(failures, "sourceId: Поле 'sourceId' обязательно")
	}
	if v.PublishedAt == nil {
		failures = append(failures, "publishedAt: Поле 'publishedAt' обязательно")
	}
	if len(failures) != 0 {
		return entity.News{}, entity.NewsValidationError(strings.Join(failures, "; "))
	}
	return s.repository.Ingest(ctx, v)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, v entity.NewsEdit) (entity.News, error) {
	if failures := validateEdit(v); len(failures) > 0 {
		return entity.News{}, entity.NewsValidationError(strings.Join(failures, "; "))
	}
	return s.repository.Update(ctx, id, v)
}

func (s *Service) SetPublished(ctx context.Context, id uuid.UUID, published bool) (entity.News, error) {
	return s.repository.SetPublished(ctx, id, published)
}
