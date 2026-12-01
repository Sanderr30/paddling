package sources

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
)

func TestStorageFailures(t *testing.T) {
	internal := errors.New("connection failed")

	tests := []struct {
		name string
		err  error
		want error
	}{
		{
			name: "duplicate slug",
			err:  &pgconn.PgError{Code: "23505", ConstraintName: "sources_slug_key"},
			want: entity.ErrSourceSlugUsed,
		},
		{
			name: "duplicate base URL",
			err:  &pgconn.PgError{Code: "23505", ConstraintName: "sources_base_url_key"},
			want: entity.ErrSourceURLUsed,
		},
		{name: "source not found", err: pgx.ErrNoRows, want: entity.ErrSourceNotFound},
		{name: "unexpected storage error", err: internal, want: internal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got := result(sqlc.Source{}, tt.err)
			if !errors.Is(got, tt.want) {
				t.Fatalf("error = %v, want %v", got, tt.want)
			}
		})
	}
}
