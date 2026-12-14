package application

import (
	"context"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type RegisterInput struct {
	Email    kernel.Email
	Password string
}

type RegisterOutput struct {
	User *domain.User
}

type Register struct {
	userRepo UserRepo
	hasher   PasswordHasher
}

func NewRegister(userRepo UserRepo, hasher PasswordHasher) *Register {
	return &Register{
		userRepo: userRepo,
		hasher:   hasher,
	}
}

func (r *Register) Execute(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	password, err := domain.NewPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("validate password: %w", err)
	}

	passwordHash, err := r.hasher.Hash(password.Plaintext())
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := r.userRepo.CreateUser(ctx, CreateUserData{
		Email:        input.Email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return nil, fmt.Errorf("register user: %w", err)
	}

	return &RegisterOutput{
		User: user,
	}, nil
}
