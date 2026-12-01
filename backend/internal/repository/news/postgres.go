package news

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
)

type Repository struct {
	queries *sqlc.Queries
}

func New(queries *sqlc.Queries) *Repository {
	return &Repository{queries: queries}
}

// Each query projects the same eight fields. A changed projection must also
// compile against this conversion; storage-only fields never leave the query.
func fromRow(row sqlc.ListNewsRow) entity.News {
	return entity.News{
		ID:          row.ID,
		Title:       row.Title,
		URL:         row.Url,
		Category:    string(row.Category),
		PublishedAt: row.PublishedAt.UTC(),
		Summary:     row.Summary,
		ImageURL:    row.ImageUrl,
		Published:   row.IsPublished,
	}
}

func (r *Repository) List(ctx context.Context, query entity.NewsListQuery) ([]entity.News, error) {
	params := sqlc.ListNewsParams{
		IncludeUnpublished: query.All,
		PageSize:           query.Limit,
		PageOffset:         query.Offset,
	}

	if query.Category != "" {
		params.CategoryFilter = &query.Category
	}

	rows, err := r.queries.ListNews(ctx, params)
	if err != nil {
		return nil, err
	}

	articles := make([]entity.News, len(rows))
	for i, row := range rows {
		articles[i] = fromRow(row)
	}

	return articles, nil
}

func (r *Repository) Ingest(ctx context.Context, input entity.NewsIngest) (entity.News, error) {
	inserted, err := r.queries.InsertNews(ctx, sqlc.InsertNewsParams{
		ID:          uuid.New(),
		Title:       input.Title,
		Url:         input.URL,
		SourceID:    input.SourceID,
		Category:    sqlc.NewsCategory(input.Category),
		PublishedAt: input.PublishedAt,
		Summary:     input.Summary,
		ImageUrl:    input.ImageURL,
	})

	if errors.Is(err, pgx.ErrNoRows) {
		// Read a fresh snapshot after ON CONFLICT waited for another importer.
		row, err := r.queries.NewsByURL(ctx, input.URL)
		return fromRow(sqlc.ListNewsRow(row)), err
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return entity.News{}, entity.NewsNotFound{ID: input.SourceID, Cause: entity.ErrSourceNotFound}
	}

	return fromRow(sqlc.ListNewsRow(inserted)), err
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, edit entity.NewsEdit) (entity.News, error) {
	row, err := r.queries.EditNews(ctx, sqlc.EditNewsParams{
		ID:       id,
		Title:    edit.Title,
		Category: sqlc.NewsCategory(edit.Category),
		Summary:  edit.Summary,
		ImageUrl: edit.ImageURL,
	})

	return existing(sqlc.ListNewsRow(row), id, err)
}

func (r *Repository) SetPublished(ctx context.Context, id uuid.UUID, published bool) (entity.News, error) {
	row, err := r.queries.SetNewsPublished(ctx, sqlc.SetNewsPublishedParams{ID: id, Published: published})

	return existing(sqlc.ListNewsRow(row), id, err)
}

func existing(row sqlc.ListNewsRow, id uuid.UUID, err error) (entity.News, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.News{}, entity.NewsNotFound{ID: id, Cause: entity.ErrNewsNotFound}
	}

	return fromRow(row), err
}
