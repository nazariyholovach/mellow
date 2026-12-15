package persistence

import (
	"context"

	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/optional"
)

type AuthSessionRepo struct {
	database *db.Database
}

func NewAuthSessionRepo(database *db.Database) *AuthSessionRepo {
	return &AuthSessionRepo{
		database: database,
	}
}

func (r *AuthSessionRepo) CreateAuthSession(ctx context.Context, data application.CreateAuthSessionData) (*domain.AuthSession, error) {
	row, err := r.database.Queries(ctx).CreateAuthSession(ctx, queries.CreateAuthSessionParams{
		UserID:           data.UserID.UUID(),
		RefreshTokenHash: []byte(data.RefreshTokenHash),
		ExpiresAt:        data.ExpiresAt.Time(),
	})
	if err != nil {
		return nil, err
	}

	return domain.RehydrateAuthSession(domain.RehydrateAuthSessionParams{
		ID:        kernel.NewUUID(row.ID),
		UserID:    kernel.NewUUID(row.UserID),
		ExpiresAt: kernel.NewTimestamp(row.ExpiresAt),
		RevokedAt: optional.Map(row.RevokedAt, kernel.NewTimestamp),
		CreatedAt: kernel.NewTimestamp(row.CreatedAt),
	}), nil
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
