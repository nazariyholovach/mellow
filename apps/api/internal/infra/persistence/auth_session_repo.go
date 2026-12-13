package persistence

import (
	"context"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/optional"
)

type AuthSessionRepo struct {
	queries *queries.Queries
}

func NewAuthSessionRepo(queries *queries.Queries) *AuthSessionRepo {
	return &AuthSessionRepo{
		queries: queries,
	}
}

func (r *AuthSessionRepo) CreateAuthSession(ctx context.Context, data application.CreateAuthSessionData) (*domain.AuthSession, error) {
	row, err := r.queries.CreateAuthSession(ctx, queries.CreateAuthSessionParams{
		UserID:           data.UserID.UUID(),
		RefreshTokenHash: []byte(data.RefreshTokenHash),
		ExpiresAt:        data.ExpiresAt.Time(),
	})
	if err != nil {
		return nil, fmt.Errorf("create auth session: %w", err)
	}

	return domain.RehydrateAuthSession(domain.RehydrateAuthSessionParams{
		ID:               kernel.NewUUID(row.ID),
		UserID:           kernel.NewUUID(row.UserID),
		RefreshTokenHash: string(row.RefreshTokenHash),
		ExpiresAt:        kernel.NewTimestamp(row.ExpiresAt),
		RevokedAt:        optional.Map(row.RevokedAt, kernel.NewTimestamp),
		CreatedAt:        kernel.NewTimestamp(row.CreatedAt),
	}), nil
}
