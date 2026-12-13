package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/optional"
)

type UserRepo struct {
	queries *queries.Queries
}

func NewUserRepo(queries *queries.Queries) *UserRepo {
	return &UserRepo{
		queries: queries,
	}
}

func (r *UserRepo) CreateUser(ctx context.Context, data application.CreateUserData) (*domain.User, error) {
	row, err := r.queries.CreateUser(ctx, queries.CreateUserParams{
		Email:        data.Email.String(),
		PasswordHash: data.PasswordHash,
	})

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return nil, domain.ErrUserAlreadyExists
	}

	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	email, err := kernel.NewEmail(row.Email)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return domain.RehydrateUser(domain.RehydrateUserParams{
		ID:              kernel.NewUUID(row.ID),
		Email:           email,
		PasswordHash:    row.PasswordHash,
		EmailVerifiedAt: optional.Map(row.EmailVerifiedAt, kernel.NewTimestamp),
		CreatedAt:       kernel.NewTimestamp(row.CreatedAt),
		UpdatedAt:       kernel.NewTimestamp(row.UpdatedAt),
	}), nil
}
