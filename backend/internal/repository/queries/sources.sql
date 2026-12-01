-- name: ListSources :many
SELECT * FROM sources
WHERE NOT sqlc.arg(active_only)::boolean OR is_active
ORDER BY created_at, id;

-- name: CreateSource :one
INSERT INTO sources (id, name, slug, base_url)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateSource :one
UPDATE sources SET name = $2, base_url = $3, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: SetSourceActive :one
UPDATE sources SET is_active = $2, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: ListSourceBaseURLs :many
SELECT base_url FROM sources ORDER BY created_at, id;
