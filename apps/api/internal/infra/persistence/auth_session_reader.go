package persistence

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type AuthSessionReader struct {
	database *db.Database
}

func NewAuthSessionReader(database *db.Database) *AuthSessionReader {
	return &AuthSessionReader{
		database: database,
	}
}

func (r *AuthSessionReader) GetAuthSessionByRefreshTokenHash(ctx context.Context, hash string) (*application.AuthSessionProjection, error) {
	row, err := r.database.Queries(ctx).GetAuthSessionByRefreshTokenHash(ctx, []byte(hash))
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
