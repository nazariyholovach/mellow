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

type UserStore struct {
	queries *queries.Queries
}

func NewUserStore(queries *queries.Queries) *UserStore {
	return &UserStore{
		queries: queries,
	}
}

func (s *UserStore) CreateUser(ctx context.Context, data application.CreateUserData) (*domain.User, error) {
	row, err := s.queries.CreateUser(ctx, queries.CreateUserParams{
		Email:        data.Email.String(),
		PasswordHash: data.PasswordHash,
	})
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return domain.RehydrateUser(domain.RehydrateUserParams{
		ID:              kernel.NewUUID(row.ID),
		Email:           data.Email,
		PasswordHash:    data.PasswordHash,
		EmailVerifiedAt: optional.Map(row.EmailVerifiedAt, kernel.NewTimestamp),
		CreatedAt:       kernel.NewTimestamp(row.CreatedAt),
		UpdatedAt:       kernel.NewTimestamp(row.UpdatedAt),
	}), nil
}
