package sources

import (
	"context"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/validation"
)

type Repository interface {
	List(ctx context.Context, activeOnly bool) ([]entity.Source, error)
	Create(ctx context.Context, name, slug, baseURL string) (entity.Source, error)
	Update(ctx context.Context, id uuid.UUID, name, baseURL string) (entity.Source, error)
	SetActive(ctx context.Context, id uuid.UUID, active bool) (entity.Source, error)
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, activeOnly bool) ([]entity.Source, error) {
	return s.repo.List(ctx, activeOnly)
}

func (s *Service) Create(ctx context.Context, name, slug, baseURL string) (entity.Source, error) {
	if err := validate(name, &slug, baseURL); err != nil {
		return entity.Source{}, err
	}

	return s.repo.Create(ctx, name, slug, baseURL)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, name, baseURL string) (entity.Source, error) {
	if err := validate(name, nil, baseURL); err != nil {
		return entity.Source{}, err
	}

	return s.repo.Update(ctx, id, name, baseURL)
}

func (s *Service) SetActive(ctx context.Context, id uuid.UUID, active bool) (entity.Source, error) {
	return s.repo.SetActive(ctx, id, active)
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func validate(name string, slug *string, baseURL string) error {
	var problems validation.Problems
	require := func(field, value string) {
		if strings.TrimSpace(value) == "" {
			problems = append(problems, validation.Problem{Field: field, Rule: validation.Blank})
		}
	}

	require("name", name)
	if slug != nil {
		require("slug", *slug)
	}
	require("base_url", baseURL)

	if len(problems) > 0 {
		return problems
	}

	if slug != nil && !slugPattern.MatchString(*slug) {
		return validation.Problems{{Field: "slug", Rule: validation.InvalidSlug, Value: *slug}}
	}

	if !validation.ValidURL(baseURL) {
		return validation.Problems{{Field: "base_url", Rule: validation.InvalidURL, Value: baseURL}}
	}

	return nil
}
