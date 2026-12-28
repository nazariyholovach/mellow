package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/optional"
)

type UserReader struct {
	database *db.Database
}

func NewUserReader(database *db.Database) *UserReader {
	return &UserReader{
		database: database,
	}
}

func (r *UserReader) GetUser(ctx context.Context, id kernel.UUID) (*domain.User, error) {
	row, err := r.database.Queries(ctx).GetUser(ctx, id.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	email, err := kernel.NewEmail(row.Email)
	if err != nil {
		return nil, fmt.Errorf("parse stored email: %w", err)
	}

	return domain.RehydrateUser(domain.RehydrateUserParams{
		ID:              kernel.NewUUID(row.ID),
		Email:           email,
		EmailVerifiedAt: optional.Map(row.EmailVerifiedAt, kernel.NewTimestamp),
		CreatedAt:       kernel.NewTimestamp(row.CreatedAt),
		UpdatedAt:       kernel.NewTimestamp(row.UpdatedAt),
	}), nil
}

func (r *UserReader) GetUserByEmail(ctx context.Context, email kernel.Email) (*domain.User, error) {
	row, err := r.database.Queries(ctx).GetUserByEmail(ctx, email.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}

	return domain.RehydrateUser(domain.RehydrateUserParams{
		ID:              kernel.NewUUID(row.ID),
		Email:           email,
		EmailVerifiedAt: optional.Map(row.EmailVerifiedAt, kernel.NewTimestamp),
		CreatedAt:       kernel.NewTimestamp(row.CreatedAt),
		UpdatedAt:       kernel.NewTimestamp(row.UpdatedAt),
	}), nil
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
