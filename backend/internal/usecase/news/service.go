package news

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/validation"
)

type Repository interface {
	List(ctx context.Context, query entity.NewsListQuery) ([]entity.News, error)
	Ingest(ctx context.Context, input entity.NewsIngest) (entity.News, error)
	Update(ctx context.Context, id uuid.UUID, edit entity.NewsEdit) (entity.News, error)
	SetPublished(ctx context.Context, id uuid.UUID, published bool) (entity.News, error)
}

// IngestInput keeps absence distinct from an explicitly supplied zero ID or time.
type IngestInput struct {
	entity.NewsEdit
	URL         string
	PublishedAt *time.Time
	SourceID    *uuid.UUID
}

type Service struct {
	repository Repository
}

func New(repository Repository) *Service {
	return &Service{repository: repository}
}

func validCategory(category string) bool {
	switch category {
	case "COMPETITIONS", "GEAR", "WATER_LEVELS", "ROUTES", "GENERAL":
		return true
	}

	return false
}

func (s *Service) List(ctx context.Context, query entity.NewsListQuery) ([]entity.News, error) {
	query.Category = strings.TrimSpace(query.Category)
	if query.Category != "" && !validCategory(query.Category) {
		return nil, validation.Problems{{Field: "category", Rule: validation.InvalidCategory, Value: query.Category}}
	}

	if query.Limit <= 0 {
		return nil, validation.Problems{{Field: "limit", Rule: validation.InvalidLimit}}
	}

	// Page offsets are rounded towards zero, matching the original feed.
	query.Offset = query.Offset / query.Limit * query.Limit
	if query.Offset < 0 {
		return nil, validation.Problems{{Field: "offset", Rule: validation.InvalidOffset}}
	}

	return s.repository.List(ctx, query)
}

func validateEdit(edit entity.NewsEdit) validation.Problems {
	var failures validation.Problems

	if strings.TrimSpace(edit.Title) == "" {
		failures = append(failures, validation.Problem{Field: "title", Rule: validation.Blank})
	}

	switch {
	case edit.Category == "":
		failures = append(failures, validation.Problem{Field: "category", Rule: validation.Missing})
	case !validCategory(edit.Category):
		failures = append(failures, validation.Problem{Field: "category", Rule: validation.InvalidCategory, Value: edit.Category})
	}

	if edit.ImageURL != nil && !validation.ValidURL(*edit.ImageURL) {
		failures = append(failures, validation.Problem{Field: "image_url", Rule: validation.InvalidURL, Value: *edit.ImageURL})
	}

	return failures
}

func (s *Service) Ingest(ctx context.Context, input IngestInput) (entity.News, error) {
	failures := validateEdit(input.NewsEdit)

	switch {
	case strings.TrimSpace(input.URL) == "":
		failures = append(failures, validation.Problem{Field: "url", Rule: validation.Blank})
	case !validation.ValidURL(input.URL):
		failures = append(failures, validation.Problem{Field: "url", Rule: validation.InvalidURL, Value: input.URL})
	}

	if input.SourceID == nil {
		failures = append(failures, validation.Problem{Field: "source_id", Rule: validation.Missing})
	}
	if input.PublishedAt == nil {
		failures = append(failures, validation.Problem{Field: "published_at", Rule: validation.Missing})
	}

	if len(failures) != 0 {
		return entity.News{}, failures
	}

	return s.repository.Ingest(ctx, entity.NewsIngest{
		NewsEdit:    input.NewsEdit,
		URL:         input.URL,
		SourceID:    *input.SourceID,
		PublishedAt: *input.PublishedAt,
	})
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, edit entity.NewsEdit) (entity.News, error) {
	if failures := validateEdit(edit); len(failures) > 0 {
		return entity.News{}, failures
	}

	return s.repository.Update(ctx, id, edit)
}

func (s *Service) SetPublished(ctx context.Context, id uuid.UUID, published bool) (entity.News, error) {
	return s.repository.SetPublished(ctx, id, published)
}
