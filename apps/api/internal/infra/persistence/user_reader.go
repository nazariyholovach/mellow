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

type UserReader struct {
	database *db.Database
}

func NewUserReader(database *db.Database) *UserReader {
	return &UserReader{
		database: database,
	}
}

func (r *UserReader) GetUserCredentialsByEmail(ctx context.Context, email kernel.Email) (*application.UserCredentialsProjection, error) {
	row, err := r.database.Queries(ctx).GetUserCredentialsByEmail(ctx, email.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return &application.UserCredentialsProjection{
		UserID:       kernel.NewUUID(row.ID),
		PasswordHash: row.PasswordHash,
	}, nil
}
