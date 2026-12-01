package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresUsers struct{ pool *pgxpool.Pool }

func (p postgresUsers) passwordHash(ctx context.Context, username string) (string, bool, error) {
	var hash string
	err := p.pool.QueryRow(ctx, "SELECT password_hash FROM admin_users WHERE username=$1", username).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return hash, err == nil, err
}

func (p postgresUsers) createIfMissing(ctx context.Context, username, hash string) error {
	id, err := uuid.NewRandom()
	if err != nil {
		return err
	}
	_, err = p.pool.Exec(ctx, "INSERT INTO admin_users (id,username,password_hash) VALUES ($1,$2,$3) ON CONFLICT (username) DO NOTHING", id, username, hash)
	return err
}
