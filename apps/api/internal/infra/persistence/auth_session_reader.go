package persistence

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type AuthSessionReader struct {
	queries *queries.Queries
}

func NewAuthSessionReader(queries *queries.Queries) *AuthSessionReader {
	return &AuthSessionReader{
		queries: queries,
	}
}

func (r *AuthSessionReader) GetAuthSessionByRefreshTokenHash(ctx context.Context, hash string) (*application.AuthSessionProjection, error) {
	row, err := r.queries.GetAuthSessionByRefreshTokenHash(ctx, []byte(hash))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrAuthSessionNotFound
	}
	if err != nil {
		return nil, err
	}

	return &application.AuthSessionProjection{
		ID:     kernel.NewUUID(row.ID),
		UserID: kernel.NewUUID(row.UserID),
	}, nil
}
