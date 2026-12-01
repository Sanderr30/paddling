-- name: ListNews :many
SELECT id, title, url, category, published_at, summary, image_url, is_published
FROM news
WHERE (sqlc.arg(include_unpublished)::boolean OR is_published)
  AND (sqlc.narg(category_filter)::text IS NULL
       OR category = sqlc.narg(category_filter)::text::news_category)
ORDER BY published_at DESC, id
LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;

-- name: InsertNews :one
INSERT INTO news (id, title, url, source_id, category, published_at, summary, image_url, is_published)
VALUES (sqlc.arg(id), sqlc.arg(title), sqlc.arg(url), sqlc.arg(source_id), sqlc.arg(category),
        sqlc.arg(published_at), sqlc.arg(summary), sqlc.narg(image_url), TRUE)
ON CONFLICT (url) DO NOTHING
RETURNING id, title, url, category, published_at, summary, image_url, is_published;

-- name: NewsByURL :one
SELECT id, title, url, category, published_at, summary, image_url, is_published
FROM news WHERE url = sqlc.arg(url);

-- name: EditNews :one
UPDATE news
SET title = sqlc.arg(title)::varchar,
    category = sqlc.arg(category)::news_category,
    summary = sqlc.arg(summary)::text,
    image_url = sqlc.narg(image_url)::varchar,
    updated_at = CASE WHEN (title, category, summary, image_url)
        IS DISTINCT FROM (sqlc.arg(title)::varchar, sqlc.arg(category)::news_category,
                          sqlc.arg(summary)::text, sqlc.narg(image_url)::varchar)
        THEN clock_timestamp() ELSE updated_at END
WHERE id = sqlc.arg(id)
RETURNING id, title, url, category, published_at, summary, image_url, is_published;

-- name: SetNewsPublished :one
UPDATE news
SET is_published = sqlc.arg(published)::boolean,
    updated_at = CASE WHEN is_published <> sqlc.arg(published)::boolean
        THEN clock_timestamp() ELSE updated_at END
WHERE id = sqlc.arg(id)
RETURNING id, title, url, category, published_at, summary, image_url, is_published;
