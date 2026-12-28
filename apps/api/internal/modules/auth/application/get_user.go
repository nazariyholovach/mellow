package application

import (
	"context"
	"fmt"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
)

type GetUserInput struct {
	UserID kernel.UUID
}

type GetUserOutput struct {
	User domain.User
}

type GetUser struct {
	userReader UserReader
}

func NewGetUser(userReader UserReader) *GetUser {
	return &GetUser{
		userReader: userReader,
	}
}

func (g *GetUser) Execute(ctx context.Context, input GetUserInput) (*GetUserOutput, error) {
	user, err := g.userReader.GetUser(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	return &GetUserOutput{
		User: *user,
	}, nil
}
