package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/optional"
)

type UserRepo struct {
	database *db.Database
}

func NewUserRepo(database *db.Database) *UserRepo {
	return &UserRepo{
		database: database,
	}
}

func (r *UserRepo) CreateUser(ctx context.Context, data application.CreateUserData) (*domain.User, error) {
	row, err := r.database.Queries(ctx).CreateUser(ctx, queries.CreateUserParams{
		Email:        data.Email.String(),
		PasswordHash: data.PasswordHash,
	})

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return nil, domain.ErrUserAlreadyExists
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

func (r *UserRepo) VerifyUserEmail(ctx context.Context, id kernel.UUID) error {
	rows, err := r.database.Queries(ctx).VerifyUserEmail(ctx, id.UUID())
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}
