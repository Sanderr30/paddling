package news

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
)

// An isolated schema exercises the same foreign keys, enum and unique index used
// in production, including the concurrent parser retry path.
func TestPostgresNews(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL for PostgreSQL integration tests")
	}
	ctx := t.Context()
	control, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer control.Close()
	schema := "news_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{schema}.Sanitize()
	if _, err := control.Exec(ctx, "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := control.Exec(cleanup, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Errorf("clean schema: %v", err)
		}
	}()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	migration, err := os.ReadFile("../../../../app/src/main/resources/db/changelog/001-create-sources-and-news-tables.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(migration)); err != nil {
		t.Fatal(err)
	}
	source := uuid.New()
	if _, err := pool.Exec(ctx, `INSERT INTO sources(id,name,slug,base_url) VALUES ($1,'Test','news','https://test.example')`, source); err != nil {
		t.Fatal(err)
	}
	store := New(sqlc.New(pool))
	publishedAt := time.Date(2026, 1, 25, 11, 45, 0, 500000000, time.FixedZone("MSK", 3*3600))
	v := entity.NewsIngest{NewsEdit: entity.NewsEdit{Title: "First", Category: "WATER_LEVELS"}, URL: "https://test.example/news", PublishedAt: publishedAt, SourceID: source}
	type result struct {
		record entity.News
		err    error
	}
	const writers = 8
	results := make(chan result, writers)
	start := make(chan struct{})
	for range writers {
		go func() {
			<-start
			row, err := store.Ingest(ctx, v)
			results <- result{row, err}
		}()
	}
	close(start)
	var saved entity.News
	for range writers {
		got := <-results
		if got.err != nil {
			t.Errorf("ingest: %v", got.err)
			continue
		}
		if saved.ID != uuid.Nil && saved.ID != got.record.ID {
			t.Errorf("multiple IDs for URL: %s vs %s", saved.ID, got.record.ID)
		}
		saved = got.record
	}
	if t.Failed() {
		return
	}
	if !saved.Published || saved.Category != "WATER_LEVELS" || saved.ImageURL != nil || saved.PublishedAt.Location() != time.UTC || !saved.PublishedAt.Equal(publishedAt) {
		t.Fatalf("saved: %+v", saved)
	}
	updatedAt := func() time.Time {
		t.Helper()
		var ts time.Time
		if err := pool.QueryRow(ctx, "SELECT updated_at FROM news WHERE id=$1", saved.ID).Scan(&ts); err != nil {
			t.Fatal(err)
		}
		return ts
	}
	initialStamp := updatedAt()
	if _, err := store.SetPublished(ctx, saved.ID, false); err != nil {
		t.Fatal(err)
	}
	moderatedStamp := updatedAt()
	if !moderatedStamp.After(initialStamp) {
		t.Fatalf("moderation did not advance timestamp: %v -> %v", initialStamp, moderatedStamp)
	}
	if _, err := store.SetPublished(ctx, saved.ID, false); err != nil {
		t.Fatal(err)
	}
	if after := updatedAt(); !after.Equal(moderatedStamp) {
		t.Fatalf("timestamp changed on repeat moderation: %v -> %v", moderatedStamp, after)
	}
	unknown := uuid.New()
	v.SourceID = unknown
	v.Title = "Duplicate from unknown source"
	again, err := store.Ingest(ctx, v)
	if err != nil || again.ID != saved.ID || again.Title != "First" || again.Published {
		t.Fatalf("duplicate changed original: %+v %v", again, err)
	}
	if after := updatedAt(); !after.Equal(moderatedStamp) {
		t.Fatalf("timestamp changed on duplicate import: %v -> %v", moderatedStamp, after)
	}
	v.URL = "https://test.example/another"
	_, err = store.Ingest(ctx, v)
	var missing entity.NewsNotFound
	if !errors.As(err, &missing) || missing.ID != unknown || !errors.Is(err, entity.ErrSourceNotFound) {
		t.Fatalf("unknown source: %v", err)
	}
	revision := entity.NewsEdit{Title: "Edited", Category: "GEAR", Summary: "description"}
	edited, err := store.Update(ctx, saved.ID, revision)
	if err != nil || edited.Published || edited.URL != saved.URL || edited.Category != "GEAR" {
		t.Fatalf("edit: %+v %v", edited, err)
	}
	editedStamp := updatedAt()
	if !editedStamp.After(moderatedStamp) {
		t.Fatalf("edit did not advance timestamp: %v -> %v", moderatedStamp, editedStamp)
	}
	if _, err := store.Update(ctx, saved.ID, revision); err != nil {
		t.Fatal(err)
	}
	if after := updatedAt(); !after.Equal(editedStamp) {
		t.Fatalf("timestamp changed on repeat edit: %v -> %v", editedStamp, after)
	}
	public, err := store.List(ctx, entity.NewsListQuery{Limit: 20})
	if err != nil || public == nil || len(public) != 0 {
		t.Fatalf("public hidden feed: %v %v", public, err)
	}
	all, err := store.List(ctx, entity.NewsListQuery{All: true, Category: "GEAR", Limit: 20})
	if err != nil || len(all) != 1 || all[0].ID != saved.ID {
		t.Fatalf("admin hidden feed: %v %v", all, err)
	}
	if _, err := store.Update(ctx, unknown, revision); !errors.As(err, &missing) || missing.ID != unknown || !errors.Is(err, entity.ErrNewsNotFound) {
		t.Fatalf("edit missing news: %v", err)
	}
	if _, err := store.SetPublished(ctx, unknown, true); !errors.As(err, &missing) || missing.ID != unknown || !errors.Is(err, entity.ErrNewsNotFound) {
		t.Fatalf("publish missing news: %v", err)
	}

	later := publishedAt.Add(time.Hour)
	v.SourceID, v.PublishedAt = source, later
	latest, err := store.Ingest(ctx, v)
	if err != nil {
		t.Fatal(err)
	}
	for offset, want := range []uuid.UUID{latest.ID, saved.ID} {
		page, err := store.List(ctx, entity.NewsListQuery{All: true, Limit: 1, Offset: int32(offset)})
		if err != nil || len(page) != 1 || page[0].ID != want {
			t.Fatalf("page %d: %+v %v", offset, page, err)
		}
	}

}
