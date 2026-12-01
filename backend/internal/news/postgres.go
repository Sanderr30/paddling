package news

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgres struct{ pool *pgxpool.Pool }

const columns = "id, title, url, lower(category::text), published_at, summary, image_url, is_published"

func scan(row pgx.Row) (item, error) {
	var v item
	err := row.Scan(&v.ID, &v.Title, &v.URL, &v.Category, &v.PublishedAt, &v.Summary, &v.ImageURL, &v.Published)
	v.PublishedAt = v.PublishedAt.UTC()
	return v, err
}

func (p postgres) List(ctx context.Context, q listQuery) ([]item, error) {
	query := "SELECT " + columns + " FROM news WHERE ($1::boolean OR is_published)"
	args := []any{q.All, q.Limit, q.Offset}
	if q.Category != "" {
		query += " AND category = $4::text::news_category"
		args = append(args, q.Category)
	}
	query += " ORDER BY published_at DESC, id LIMIT $2 OFFSET $3"
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]item, 0)
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}

func (p postgres) Ingest(ctx context.Context, v incoming) (item, error) {
	const insert = `
		INSERT INTO news(id, title, url, source_id, category, published_at, summary, image_url, is_published)
		VALUES ($1, $2, $3, $4, $5::text::news_category, $6, $7, $8, TRUE)
		ON CONFLICT (url) DO NOTHING RETURNING ` + columns
	saved, err := scan(p.pool.QueryRow(ctx, insert, uuid.New(), v.Title, v.URL, *v.SourceID, v.Category, *v.PublishedAt, v.Summary, v.ImageURL))
	if errors.Is(err, pgx.ErrNoRows) {
		// A second statement gets a fresh snapshot after a concurrent insert wins.
		// Preserve the original content and moderation state on parser retries.
		return scan(p.pool.QueryRow(ctx, "SELECT "+columns+" FROM news WHERE url = $1", v.URL))
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return item{}, notFound(fmt.Sprintf("Источник %s не найден", v.SourceID))
	}
	return saved, err
}

func (p postgres) Update(ctx context.Context, id uuid.UUID, v editable) (item, error) {
	const update = `UPDATE news SET title = $2::varchar, category = $3::text::news_category, summary = $4::text, image_url = $5::varchar,
		updated_at = CASE WHEN (title, category, summary, image_url)
			IS DISTINCT FROM ($2::varchar, $3::text::news_category, $4::text, $5::varchar)
			THEN clock_timestamp() ELSE updated_at END
		WHERE id = $1 RETURNING ` + columns
	return scanExisting(p.pool.QueryRow(ctx, update, id, v.Title, v.Category, v.Summary, v.ImageURL), id)
}

func (p postgres) SetPublished(ctx context.Context, id uuid.UUID, value bool) (item, error) {
	const update = `UPDATE news SET is_published = $2,
		updated_at = CASE WHEN is_published <> $2 THEN clock_timestamp() ELSE updated_at END
		WHERE id = $1 RETURNING ` + columns
	return scanExisting(p.pool.QueryRow(ctx, update, id, value), id)
}

func scanExisting(row pgx.Row, id uuid.UUID) (item, error) {
	v, err := scan(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return item{}, notFound(fmt.Sprintf("Новость %s не найдена", id))
	}
	return v, err
}
