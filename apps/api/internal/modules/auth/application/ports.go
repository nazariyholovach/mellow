package application

import (
	"context"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type UserStore interface {
	CreateUser(ctx context.Context, data CreateUserData) (*domain.User, error)
}

type CreateUserData struct {
	Email        kernel.Email
	PasswordHash string
}

type PasswordHasher interface {
	Hash(password string) (string, error)
}
