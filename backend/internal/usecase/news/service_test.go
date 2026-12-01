package news

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/validation"
)

type feedSpy struct {
	Repository
	query    entity.NewsListQuery
	ingested entity.NewsIngest
}

func (s *feedSpy) List(_ context.Context, q entity.NewsListQuery) ([]entity.News, error) {
	s.query = q
	return nil, nil
}

func (s *feedSpy) Ingest(_ context.Context, in entity.NewsIngest) (entity.News, error) {
	s.ingested = in
	return entity.News{}, nil
}

func TestIngestWithExplicitZeroValues(t *testing.T) {
	repo := new(feedSpy)
	id, timestamp := uuid.Nil, time.Time{}
	input := IngestInput{NewsEdit: entity.NewsEdit{Title: "Example", Category: "GENERAL"}, URL: "https://test.example/article", SourceID: &id, PublishedAt: &timestamp}
	_, err := New(repo).Ingest(t.Context(), input)
	want := entity.NewsIngest{NewsEdit: input.NewsEdit, URL: input.URL, SourceID: id, PublishedAt: timestamp}
	if err != nil || repo.ingested != want {
		t.Fatalf("ingest: %+v, %v", repo.ingested, err)
	}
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
	var invalid validation.Problems
	want := validation.Problems{
		{Field: "title", Rule: validation.Blank},
		{Field: "category", Rule: validation.Missing},
		{Field: "url", Rule: validation.Blank},
		{Field: "source_id", Rule: validation.Missing},
		{Field: "published_at", Rule: validation.Missing},
	}
	if _, err := s.Ingest(t.Context(), IngestInput{}); !errors.As(err, &invalid) || !slices.Equal(invalid, want) {
		t.Fatalf("ingest error: %v", err)
	}
	if _, err := s.Update(t.Context(), uuid.New(), entity.NewsEdit{Title: "Title", Category: "invalid"}); !errors.As(err, &invalid) {
		t.Fatalf("update error: %v", err)
	}
}
