package application

import (
	"context"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type RegisterInput struct {
	Email    string
	Password string
}

type RegisterOutput struct {
	User *domain.User
}

type Register struct {
	store    UserStore
	password PasswordHasher
}

func NewRegister(store UserStore, password PasswordHasher) *Register {
	return &Register{
		store:    store,
		password: password,
	}
}

func (r *Register) Execute(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	email, err := kernel.NewEmail(input.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email: %w", err)
	}

	passwordHash, err := r.password.Hash(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := r.store.CreateUser(ctx, CreateUserData{
		Email:        email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return nil, fmt.Errorf("register user: %w", err)
	}

	return &RegisterOutput{
		User: user,
	}, nil
}
