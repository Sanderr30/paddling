package news

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/google/uuid"
)

type feedSpy struct {
	Repository
	query entity.NewsListQuery
}

func (s *feedSpy) List(_ context.Context, q entity.NewsListQuery) ([]entity.News, error) {
	s.query = q
	return nil, nil
}

func TestPaginationAndValidation(t *testing.T) {
	repo := new(feedSpy)
	s := New(repo)
	if _, err := s.List(t.Context(), entity.NewsListQuery{Category: " ROUTES ", Limit: 3, Offset: 5}); err != nil {
		t.Fatal(err)
	}
	if repo.query != (entity.NewsListQuery{Category: "ROUTES", Limit: 3, Offset: 3}) {
		t.Fatalf("repository received %+v", repo.query)
	}

	s = New(nil) // Invalid input must be rejected before reaching storage.
	var invalid entity.NewsValidationError
	if _, err := s.Ingest(t.Context(), entity.NewsIngest{}); !errors.As(err, &invalid) || !strings.Contains(invalid.Error(), "sourceId") {
		t.Fatalf("ingest error: %v", err)
	}
	if _, err := s.Update(t.Context(), uuid.New(), entity.NewsEdit{Title: "Title", Category: "invalid"}); !errors.As(err, &invalid) {
		t.Fatalf("update error: %v", err)
	}
}
