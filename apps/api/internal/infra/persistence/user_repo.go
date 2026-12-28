package persistence

import (
	"context"
	"errors"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type UserRepo struct {
	database *db.Database
}

func NewUserRepo(database *db.Database) *UserRepo {
	return &UserRepo{
		database: database,
	}
}

func (r *UserRepo) CreateUser(ctx context.Context, data application.CreateUserData) (kernel.UUID, error) {
	id, err := r.database.Queries(ctx).CreateUser(ctx, queries.CreateUserParams{
		Email:        data.Email.String(),
		PasswordHash: &data.PasswordHash,
	})

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return kernel.UUID{}, domain.ErrUserAlreadyExists
	}

	if err != nil {
		return kernel.UUID{}, err
	}

	return kernel.NewUUID(id), nil
}

func (r *UserRepo) CreateVerifiedUser(ctx context.Context, email kernel.Email) (kernel.UUID, error) {
	id, err := r.database.Queries(ctx).CreateVerifiedUser(ctx, email.String())

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return kernel.UUID{}, domain.ErrUserAlreadyExists
	}

	if err != nil {
		return kernel.UUID{}, err
	}

	return kernel.NewUUID(id), nil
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

func (r *UserRepo) VerifyUserEmailAndClearPassword(ctx context.Context, id kernel.UUID) error {
	rows, err := r.database.Queries(ctx).VerifyUserEmailAndClearPassword(ctx, id.UUID())
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}
