-- name: GetAdminPasswordHash :one
SELECT password_hash FROM admin_users WHERE username = sqlc.arg(username);

-- name: CreateAdminIfMissing :exec
INSERT INTO admin_users (id, username, password_hash)
VALUES (sqlc.arg(id), sqlc.arg(username), sqlc.arg(password_hash))
ON CONFLICT (username) DO NOTHING;
