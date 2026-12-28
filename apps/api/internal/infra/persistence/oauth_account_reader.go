package persistence

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type OAuthAccountReader struct {
	database *db.Database
}

func NewOAuthAccountReader(database *db.Database) *OAuthAccountReader {
	return &OAuthAccountReader{
		database: database,
	}
}

func (r *OAuthAccountReader) GetUserIDByOAuthAccount(ctx context.Context, provider domain.OAuthProviderName, providerUserID string) (kernel.UUID, error) {
	userID, err := r.database.Queries(ctx).GetUserIDByOAuthAccount(ctx, queries.GetUserIDByOAuthAccountParams{
		Provider:       queries.OauthProvider(provider),
		ProviderUserID: providerUserID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return kernel.UUID{}, domain.ErrOAuthAccountNotFound
	}
	if err != nil {
		return kernel.UUID{}, err
	}

	return kernel.NewUUID(userID), nil
}
