package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
)

type Repository struct {
	queries *sqlc.Queries
}

func New(queries *sqlc.Queries) *Repository {
	return &Repository{queries: queries}
}

func (r *Repository) PasswordHash(ctx context.Context, username string) (string, bool, error) {
	hash, err := r.queries.GetAdminPasswordHash(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return hash, err == nil, err
}

func (r *Repository) CreateIfMissing(ctx context.Context, username, hash string) error {
	id, err := uuid.NewRandom()
	if err != nil {
		return err
	}
	return r.queries.CreateAdminIfMissing(ctx, sqlc.CreateAdminIfMissingParams{
		ID:           id,
		Username:     username,
		PasswordHash: hash,
	})
}
