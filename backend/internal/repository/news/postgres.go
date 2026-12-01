package news

import (
	"context"
	"errors"
	"fmt"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct{ queries *sqlc.Queries }

func New(queries *sqlc.Queries) *Repository { return &Repository{queries: queries} }

// Each query projects the same eight fields. A changed projection must also
// compile against this conversion; storage-only fields never leave the query.
func fromRow(row sqlc.ListNewsRow) entity.News {
	return entity.News{
		ID: row.ID, Title: row.Title, URL: row.Url, Category: string(row.Category),
		PublishedAt: row.PublishedAt.UTC(), Summary: row.Summary,
		ImageURL: row.ImageUrl, Published: row.IsPublished,
	}
}

func (r *Repository) List(ctx context.Context, q entity.NewsListQuery) ([]entity.News, error) {
	params := sqlc.ListNewsParams{IncludeUnpublished: q.All, PageSize: q.Limit, PageOffset: q.Offset}
	if q.Category != "" {
		params.CategoryFilter = &q.Category
	}
	rows, err := r.queries.ListNews(ctx, params)
	if err != nil {
		return nil, err
	}
	result := make([]entity.News, len(rows))
	for i, row := range rows {
		result[i] = fromRow(row)
	}
	return result, nil
}

func (r *Repository) Ingest(ctx context.Context, in entity.NewsIngest) (entity.News, error) {
	inserted, err := r.queries.InsertNews(ctx, sqlc.InsertNewsParams{
		ID: uuid.New(), Title: in.Title, Url: in.URL, SourceID: *in.SourceID,
		Category: sqlc.NewsCategory(in.Category), PublishedAt: *in.PublishedAt,
		Summary: in.Summary, ImageUrl: in.ImageURL,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// Read a fresh snapshot after ON CONFLICT waited for another importer.
		row, err := r.queries.NewsByURL(ctx, in.URL)
		return fromRow(sqlc.ListNewsRow(row)), err
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return entity.News{}, entity.NewsNotFound(fmt.Sprintf("Источник %s не найден", in.SourceID))
	}
	return fromRow(sqlc.ListNewsRow(inserted)), err
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, edit entity.NewsEdit) (entity.News, error) {
	row, err := r.queries.EditNews(ctx, sqlc.EditNewsParams{ID: id, Title: edit.Title, Category: sqlc.NewsCategory(edit.Category), Summary: edit.Summary, ImageUrl: edit.ImageURL})
	return existing(sqlc.ListNewsRow(row), id, err)
}

func (r *Repository) SetPublished(ctx context.Context, id uuid.UUID, published bool) (entity.News, error) {
	row, err := r.queries.SetNewsPublished(ctx, sqlc.SetNewsPublishedParams{ID: id, Published: published})
	return existing(sqlc.ListNewsRow(row), id, err)
}

func existing(row sqlc.ListNewsRow, id uuid.UUID, err error) (entity.News, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.News{}, entity.NewsNotFound(fmt.Sprintf("Новость %s не найдена", id))
	}
	return fromRow(row), err
}
