package application

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestRegister(t *testing.T) {
	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	input := RegisterInput{
		Email:    email,
		Password: "correct-horse-battery-staple",
	}

	createUserData := CreateUserData{
		Email:        email,
		PasswordHash: "hashed-password",
	}

	t.Run("should create user with hashed password", func(t *testing.T) {
		user := &domain.User{}
		repo := NewMockUserRepo(t)
		hasher := NewMockPasswordHasher(t)

		hasher.EXPECT().Hash("correct-horse-battery-staple").Return("hashed-password", nil)
		repo.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)

		output, err := NewRegister(repo, hasher).Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Same(t, user, output.User)
	})

	t.Run("should reject invalid password without hashing or creating", func(t *testing.T) {
		for _, tc := range []struct {
			password string
			err      error
		}{
			{"", domain.ErrPasswordTooShort},
			{"short", domain.ErrPasswordTooShort},
			{strings.Repeat("a", domain.MaxPasswordLength+1), domain.ErrPasswordTooLong},
			{"     hello     ", domain.ErrPasswordTooShort},
			{"пароль12345", domain.ErrPasswordInvalidCharacter},
		} {
			repo := NewMockUserRepo(t)
			hasher := NewMockPasswordHasher(t)

			output, err := NewRegister(repo, hasher).Execute(context.Background(), RegisterInput{
				Email:    email,
				Password: tc.password,
			})

			assert.ErrorIs(t, err, tc.err, tc.password)
			assert.Nil(t, output, tc.password)
		}
	})

	t.Run("should hash trimmed password", func(t *testing.T) {
		user := &domain.User{}
		repo := NewMockUserRepo(t)
		hasher := NewMockPasswordHasher(t)

		hasher.EXPECT().Hash("correct-horse-battery-staple").Return("hashed-password", nil)
		repo.EXPECT().CreateUser(mock.Anything, createUserData).Return(user, nil)

		output, err := NewRegister(repo, hasher).Execute(context.Background(), RegisterInput{
			Email:    email,
			Password: "  correct-horse-battery-staple  ",
		})

		require.NoError(t, err)
		assert.Same(t, user, output.User)
	})

	t.Run("should return hasher error without creating", func(t *testing.T) {
		hashErr := errors.New("hash failed")
		repo := NewMockUserRepo(t)
		hasher := NewMockPasswordHasher(t)

		hasher.EXPECT().Hash(mock.Anything).Return("", hashErr)

		output, err := NewRegister(repo, hasher).Execute(context.Background(), input)

		assert.ErrorIs(t, err, hashErr)
		assert.Nil(t, output)
	})

	t.Run("should return user already exists error", func(t *testing.T) {
		repo := NewMockUserRepo(t)
		hasher := NewMockPasswordHasher(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		repo.EXPECT().CreateUser(mock.Anything, createUserData).Return(nil, domain.ErrUserAlreadyExists)

		output, err := NewRegister(repo, hasher).Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrUserAlreadyExists)
		assert.Nil(t, output)
	})

	t.Run("should return repo error", func(t *testing.T) {
		repoErr := errors.New("repo failed")
		repo := NewMockUserRepo(t)
		hasher := NewMockPasswordHasher(t)

		hasher.EXPECT().Hash(mock.Anything).Return("hashed-password", nil)
		repo.EXPECT().CreateUser(mock.Anything, createUserData).Return(nil, repoErr)

		output, err := NewRegister(repo, hasher).Execute(context.Background(), input)

		assert.ErrorIs(t, err, repoErr)
		assert.Nil(t, output)
	})
}
