package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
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

func (r *EmailVerificationReader) GetEmailVerificationByUserID(ctx context.Context, userID kernel.UUID) (*domain.EmailVerification, error) {
	row, err := r.database.Queries(ctx).GetEmailVerificationByUserID(ctx, userID.UUID())
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrEmailVerificationNotFound
	}
	if err != nil {
		return nil, err
	}

	email, err := kernel.NewEmail(row.Email)
	if err != nil {
		return nil, fmt.Errorf("parse user email: %w", err)
	}

	return domain.RehydrateEmailVerification(domain.RehydrateEmailVerificationParams{
		UserID:      kernel.NewUUID(row.UserID),
		Email:       email,
		ResendCount: int(row.ResendCount),
		LastSentAt:  kernel.NewTimestamp(row.LastSentAt),
	}), nil
}
