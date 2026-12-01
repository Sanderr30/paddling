package sources

import (
	"errors"
	"testing"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/repository/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestStorageFailures(t *testing.T) {
	internal := errors.New("connection failed")
	for _, tc := range []struct{ err, want error }{
		{&pgconn.PgError{Code: "23505", ConstraintName: "sources_slug_key"}, entity.ErrSourceSlugUsed},
		{&pgconn.PgError{Code: "23505", ConstraintName: "sources_base_url_key"}, entity.ErrSourceURLUsed},
		{pgx.ErrNoRows, entity.ErrSourceNotFound}, {internal, internal},
	} {
		_, got := result(sqlc.Source{}, tc.err)
		if !errors.Is(got, tc.want) {
			t.Fatalf("got %v; want %v", got, tc.want)
		}
	}
}
