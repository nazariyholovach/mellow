package persistence

import (
	"context"

	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db"
	"github.com/nazariyholovach/mellow/apps/api/internal/infra/db/queries"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
)

type OAuthAccountRepo struct {
	database *db.Database
}

func NewOAuthAccountRepo(database *db.Database) *OAuthAccountRepo {
	return &OAuthAccountRepo{
		database: database,
	}
}

func (r *OAuthAccountRepo) CreateOAuthAccount(ctx context.Context, data application.CreateOAuthAccountData) error {
	return r.database.Queries(ctx).CreateOAuthAccount(ctx, queries.CreateOAuthAccountParams{
		UserID:         data.UserID.UUID(),
		Provider:       queries.OauthProvider(data.Provider),
		ProviderUserID: data.ProviderUserID,
	})
}
