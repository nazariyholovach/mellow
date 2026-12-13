package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type UserReader struct {
	queries *queries.Queries
}

func NewUserReader(queries *queries.Queries) *UserReader {
	return &UserReader{
		queries: queries,
	}
}

func (r *UserReader) GetUserCredentialsByEmail(ctx context.Context, email kernel.Email) (*application.UserCredentialsProjection, error) {
	row, err := r.queries.GetUserCredentialsByEmail(ctx, email.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user credentials by email: %w", err)
	}

	return &application.UserCredentialsProjection{
		ID:           kernel.NewUUID(row.ID),
		PasswordHash: row.PasswordHash,
	}, nil
}
