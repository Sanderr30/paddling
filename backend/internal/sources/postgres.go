package sources

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct{ db *pgxpool.Pool }

const fields = "id, name, slug, base_url, is_active"

func readSource(row pgx.Row) (source, error) {
	var result source
	err := row.Scan(&result.ID, &result.Name, &result.Slug, &result.BaseURL, &result.Active)
	if errors.Is(err, pgx.ErrNoRows) {
		return source{}, errNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "sources_slug_key":
			return source{}, errSlugUsed
		case "sources_base_url_key":
			return source{}, errURLUsed
		}
	}
	return result, err
}

func (p postgres) list(ctx context.Context, activeOnly bool) ([]source, error) {
	rows, err := p.db.Query(ctx, "SELECT "+fields+
		" FROM sources WHERE (NOT $1::boolean OR is_active) ORDER BY created_at, id", activeOnly)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (source, error) {
		return readSource(row)
	})
}

func (p postgres) create(ctx context.Context, in input) (source, error) {
	return readSource(p.db.QueryRow(ctx,
		"INSERT INTO sources (id, name, slug, base_url) VALUES ($1, $2, $3, $4) RETURNING "+fields,
		uuid.New(), in.Name, in.Slug, in.BaseURL))
}

func (p postgres) update(ctx context.Context, id uuid.UUID, in input) (source, error) {
	return readSource(p.db.QueryRow(ctx,
		"UPDATE sources SET name = $2, base_url = $3, updated_at = now() WHERE id = $1 RETURNING "+fields,
		id, in.Name, in.BaseURL))
}

func (p postgres) setActive(ctx context.Context, id uuid.UUID, active bool) (source, error) {
	return readSource(p.db.QueryRow(ctx,
		"UPDATE sources SET is_active = $2, updated_at = now() WHERE id = $1 RETURNING "+fields,
		id, active))
}
