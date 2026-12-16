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

type EmailVerificationReader struct {
	database *db.Database
}

func NewEmailVerificationReader(database *db.Database) *EmailVerificationReader {
	return &EmailVerificationReader{
		database: database,
	}
}

func (r *EmailVerificationReader) GetEmailVerificationProgressByUserID(ctx context.Context, userID kernel.UUID) (*application.EmailVerificationProgressProjection, error) {
	row, err := r.database.Queries(ctx).GetEmailVerificationProgressByUserID(ctx, userID.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrEmailVerificationNotFound
	}
	if err != nil {
		return nil, err
	}

	return &application.EmailVerificationProgressProjection{
		Attempts:    int(row.Attempts),
		ResendCount: int(row.ResendCount),
		LastSentAt:  kernel.NewTimestamp(row.LastSentAt),
	}, nil
}
