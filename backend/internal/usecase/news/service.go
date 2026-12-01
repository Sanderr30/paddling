package news

import (
	"context"
	"strings"
	"time"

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

// IngestInput keeps absence distinct from an explicitly supplied zero ID or time.
type IngestInput struct {
	entity.NewsEdit
	URL         string
	PublishedAt *time.Time
	SourceID    *uuid.UUID
}

type Service struct{ repository Repository }

func New(repository Repository) *Service { return &Service{repository: repository} }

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
		return nil, validation.Problems{{Field: "category", Rule: validation.InvalidCategory, Value: q.Category}}
	}
	if q.Limit <= 0 {
		return nil, validation.Problems{{Field: "limit", Rule: validation.InvalidLimit}}
	}
	// Page offsets are rounded towards zero, matching the original feed.
	q.Offset = q.Offset / q.Limit * q.Limit
	if q.Offset < 0 {
		return nil, validation.Problems{{Field: "offset", Rule: validation.InvalidOffset}}
	}
	return s.repository.List(ctx, q)
}

func validateEdit(v entity.NewsEdit) validation.Problems {
	var failures validation.Problems
	if strings.TrimSpace(v.Title) == "" {
		failures = append(failures, validation.Problem{Field: "title", Rule: validation.Blank})
	}
	switch {
	case v.Category == "":
		failures = append(failures, validation.Problem{Field: "category", Rule: validation.Missing})
	case !validCategory(v.Category):
		failures = append(failures, validation.Problem{Field: "category", Rule: validation.InvalidCategory, Value: v.Category})
	}
	if v.ImageURL != nil && !validation.ValidURL(*v.ImageURL) {
		failures = append(failures, validation.Problem{Field: "image_url", Rule: validation.InvalidURL, Value: *v.ImageURL})
	}
	return failures
}

func (s *Service) Ingest(ctx context.Context, v IngestInput) (entity.News, error) {
	failures := validateEdit(v.NewsEdit)
	switch {
	case strings.TrimSpace(v.URL) == "":
		failures = append(failures, validation.Problem{Field: "url", Rule: validation.Blank})
	case !validation.ValidURL(v.URL):
		failures = append(failures, validation.Problem{Field: "url", Rule: validation.InvalidURL, Value: v.URL})
	}
	if v.SourceID == nil {
		failures = append(failures, validation.Problem{Field: "source_id", Rule: validation.Missing})
	}
	if v.PublishedAt == nil {
		failures = append(failures, validation.Problem{Field: "published_at", Rule: validation.Missing})
	}
	if len(failures) != 0 {
		return entity.News{}, failures
	}
	return s.repository.Ingest(ctx, entity.NewsIngest{
		NewsEdit: v.NewsEdit, URL: v.URL, SourceID: *v.SourceID, PublishedAt: *v.PublishedAt,
	})
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, v entity.NewsEdit) (entity.News, error) {
	if failures := validateEdit(v); len(failures) > 0 {
		return entity.News{}, failures
	}
	return s.repository.Update(ctx, id, v)
}

func (s *Service) SetPublished(ctx context.Context, id uuid.UUID, published bool) (entity.News, error) {
	return s.repository.SetPublished(ctx, id, published)
}
