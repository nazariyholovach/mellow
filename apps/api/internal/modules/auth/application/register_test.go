package application

import (
	"context"
	"errors"
	"testing"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRegister(t *testing.T) {
	input := RegisterInput{
		Email:    "user@example.com",
		Password: "correct-horse-battery-staple",
	}

	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	createUserData := CreateUserData{
		Email:        email,
		PasswordHash: "hashed-password",
	}

	t.Run("should create user with normalized email and hashed password", func(t *testing.T) {
		user := &domain.User{}
		store := NewMockUserStore(t)
		hasher := NewMockPasswordHasher(t)

		hasher.EXPECT().Hash("correct-horse-battery-staple").Return("hashed-password", nil)
		store.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)

		output, err := NewRegister(store, hasher).Execute(context.Background(), RegisterInput{
			Email:    "  User@Example.COM ",
			Password: "correct-horse-battery-staple",
		})

		require.NoError(t, err)
		assert.Same(t, user, output.User)
	})

	t.Run("should return error for invalid email without hashing or storing", func(t *testing.T) {
		store := NewMockUserStore(t)
		hasher := NewMockPasswordHasher(t)

		output, err := NewRegister(store, hasher).Execute(context.Background(), RegisterInput{
			Email:    "not-an-email",
			Password: "correct-horse-battery-staple",
		})

		assert.ErrorIs(t, err, kernel.ErrInvalidEmail)
		assert.Nil(t, output)
	})

	t.Run("should return hasher error without storing", func(t *testing.T) {
		hashErr := errors.New("hash failed")
		store := NewMockUserStore(t)
		hasher := NewMockPasswordHasher(t)

		hasher.EXPECT().Hash(mock.Anything).Return("", hashErr)

		output, err := NewRegister(store, hasher).Execute(context.Background(), input)

		assert.ErrorIs(t, err, hashErr)
		assert.Nil(t, output)
	})

	t.Run("should return store error", func(t *testing.T) {
		storeErr := errors.New("store failed")
		store := NewMockUserStore(t)
		hasher := NewMockPasswordHasher(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		store.EXPECT().CreateUser(mock.Anything, createUserData).Return(nil, storeErr)

		output, err := NewRegister(store, hasher).Execute(context.Background(), input)

		assert.ErrorIs(t, err, storeErr)
		assert.Nil(t, output)
	})
}
