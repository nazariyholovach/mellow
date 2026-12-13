package resolvers

import (
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/graphql/generated"
)

func toUser(user *domain.User) *generated.User {
	return &generated.User{
		ID:              user.ID(),
		Email:           user.Email(),
		EmailVerifiedAt: user.EmailVerifiedAt(),
		CreatedAt:       user.CreatedAt(),
		UpdatedAt:       user.UpdatedAt(),
		DeletedAt:       user.DeletedAt(),
	}
}
