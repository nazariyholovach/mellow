package persistence

import (
	"context"

	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type EmailVerificationRepo struct {
	database *db.Database
}

func NewEmailVerificationRepo(database *db.Database) *EmailVerificationRepo {
	return &EmailVerificationRepo{
		database: database,
	}
}

func (r *EmailVerificationRepo) CreateEmailVerification(ctx context.Context, data application.CreateEmailVerificationData) error {
	return r.database.Queries(ctx).CreateEmailVerification(ctx, queries.CreateEmailVerificationParams{
		UserID:    data.UserID.UUID(),
		CodeHash:  []byte(data.CodeHash),
		ExpiresAt: data.ExpiresAt.Time(),
	})
}

func (r *EmailVerificationRepo) IncrementEmailVerificationAttemptsByUserID(ctx context.Context, userID kernel.UUID) error {
	return r.database.Queries(ctx).IncrementEmailVerificationAttemptsByUserID(ctx, userID.UUID())
}

func (r *EmailVerificationRepo) DeleteEmailVerificationByUserID(ctx context.Context, userID kernel.UUID) error {
	return r.database.Queries(ctx).DeleteEmailVerificationByUserID(ctx, userID.UUID())
}
