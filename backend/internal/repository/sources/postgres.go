package sources

import (
	"context"
	"errors"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Postgres struct{ queries *sqlc.Queries }

func New(queries *sqlc.Queries) *Postgres { return &Postgres{queries} }

func source(row sqlc.Source) entity.Source {
	return entity.Source{ID: row.ID, Name: row.Name, Slug: row.Slug, BaseURL: row.BaseUrl, Active: row.IsActive}
}

func result(row sqlc.Source, err error) (entity.Source, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Source{}, entity.ErrSourceNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "sources_slug_key":
			return entity.Source{}, entity.ErrSourceSlugUsed
		case "sources_base_url_key":
			return entity.Source{}, entity.ErrSourceURLUsed
		}
	}
	return source(row), err
}

func (p *Postgres) List(ctx context.Context, activeOnly bool) ([]entity.Source, error) {
	rows, err := p.queries.ListSources(ctx, activeOnly)
	if err != nil {
		return nil, err
	}
	items := make([]entity.Source, len(rows))
	for i, row := range rows {
		items[i] = source(row)
	}
	return items, nil
}

func (p *Postgres) Create(ctx context.Context, name, slug, baseURL string) (entity.Source, error) {
	return result(p.queries.CreateSource(ctx, sqlc.CreateSourceParams{
		ID: uuid.New(), Name: name, Slug: slug, BaseUrl: baseURL,
	}))
}

func (p *Postgres) Update(ctx context.Context, id uuid.UUID, name, baseURL string) (entity.Source, error) {
	return result(p.queries.UpdateSource(ctx, sqlc.UpdateSourceParams{ID: id, Name: name, BaseUrl: baseURL}))
}

func (p *Postgres) SetActive(ctx context.Context, id uuid.UUID, active bool) (entity.Source, error) {
	return result(p.queries.SetSourceActive(ctx, sqlc.SetSourceActiveParams{ID: id, IsActive: active}))
}

func (p *Postgres) ListBaseURLs(ctx context.Context) ([]string, error) {
	return p.queries.ListSourceBaseURLs(ctx)
}
