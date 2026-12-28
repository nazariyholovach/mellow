package persistence

import (
	"context"

	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type AuthSessionRepo struct {
	database *db.Database
}

func NewAuthSessionRepo(database *db.Database) *AuthSessionRepo {
	return &AuthSessionRepo{
		database: database,
	}
}

func (r *AuthSessionRepo) CreateAuthSession(ctx context.Context, data application.CreateAuthSessionData) error {
	return r.database.Queries(ctx).CreateAuthSession(ctx, queries.CreateAuthSessionParams{
		UserID:           data.UserID.UUID(),
		RefreshTokenHash: []byte(data.RefreshTokenHash),
		ExpiresAt:        data.ExpiresAt.Time(),
	})
}

func (r *AuthSessionRepo) CreateAuthSessionByPasswordHash(ctx context.Context, data application.CreateAuthSessionByPasswordHashData) error {
	rows, err := r.database.Queries(ctx).CreateAuthSessionByPasswordHash(ctx, queries.CreateAuthSessionByPasswordHashParams{
		ID:               data.UserID.UUID(),
		RefreshTokenHash: []byte(data.RefreshTokenHash),
		ExpiresAt:        data.ExpiresAt.Time(),
		PasswordHash:     &data.PasswordHash,
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}

func (r *AuthSessionRepo) UpdateAuthSessionRefreshToken(ctx context.Context, data application.UpdateAuthSessionRefreshTokenData) error {
	rows, err := r.database.Queries(ctx).UpdateAuthSessionRefreshToken(ctx, queries.UpdateAuthSessionRefreshTokenParams{
		ID:                 data.ID.UUID(),
		RefreshTokenHash:   []byte(data.RefreshTokenHash),
		ExpiresAt:          data.ExpiresAt.Time(),
		RefreshTokenHash_2: []byte(data.OldRefreshTokenHash),
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrAuthSessionNotFound
	}

	return nil
}

func (r *AuthSessionRepo) RevokeAuthSessionByRefreshTokenHash(ctx context.Context, data application.RevokeAuthSessionByRefreshTokenHashData) error {
	return r.database.Queries(ctx).RevokeAuthSessionByRefreshTokenHash(ctx, []byte(data.RefreshTokenHash))
}

func (r *AuthSessionRepo) RevokeAuthSessionsByUserID(ctx context.Context, userID kernel.UUID) error {
	return r.database.Queries(ctx).RevokeAuthSessionsByUserID(ctx, userID.UUID())
}
