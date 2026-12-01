package sources

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/validation"
	"github.com/google/uuid"
)

type Repository interface {
	List(ctx context.Context, activeOnly bool) ([]entity.Source, error)
	Create(ctx context.Context, name, slug, baseURL string) (entity.Source, error)
	Update(ctx context.Context, id uuid.UUID, name, baseURL string) (entity.Source, error)
	SetActive(ctx context.Context, id uuid.UUID, active bool) (entity.Source, error)
}

type Service struct{ repo Repository }

func New(repo Repository) *Service { return &Service{repo} }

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

type ValidationError string

func (e ValidationError) Error() string { return string(e) }

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func validate(name string, slug *string, baseURL string) error {
	var messages []string
	require := func(field, value string) {
		if strings.TrimSpace(value) == "" {
			messages = append(messages, fmt.Sprintf("%s: Поле '%s' не может быть пустым", field, field))
		}
	}
	require("name", name)
	if slug != nil {
		require("slug", *slug)
	}
	require("baseUrl", baseURL)
	if len(messages) > 0 {
		return ValidationError(strings.Join(messages, "; "))
	}
	if slug != nil && !slugPattern.MatchString(*slug) {
		return ValidationError(fmt.Sprintf("Невалидный slug: '%s'", *slug))
	}
	if !validation.ValidURL(baseURL) {
		return ValidationError(fmt.Sprintf("Невалидный URL: '%s'", baseURL))
	}
	return nil
}
