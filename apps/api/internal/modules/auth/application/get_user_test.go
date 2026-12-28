package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetUser(t *testing.T) {
	email, err := kernel.NewEmail("user@example.com")
	require.NoError(t, err)

	input := GetUserInput{
		UserID: kernel.NewUUID(uuid.New()),
	}

	user := domain.RehydrateUser(domain.RehydrateUserParams{
		ID:        input.UserID,
		Email:     email,
		CreatedAt: kernel.NewTimestamp(time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)),
		UpdatedAt: kernel.NewTimestamp(time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)),
	})

	t.Run("should return user by id", func(t *testing.T) {
		userReader := NewMockUserReader(t)

		userReader.EXPECT().GetUser(mock.Anything, input.UserID).Return(user, nil)

		output, err := NewGetUser(userReader).Execute(context.Background(), input)

		require.NoError(t, err)
		assert.Equal(t, &GetUserOutput{
			User: *user,
		}, output)
	})

	t.Run("should return user not found", func(t *testing.T) {
		userReader := NewMockUserReader(t)

		userReader.EXPECT().GetUser(mock.Anything, input.UserID).Return(nil, domain.ErrUserNotFound)

		output, err := NewGetUser(userReader).Execute(context.Background(), input)

		assert.ErrorIs(t, err, domain.ErrUserNotFound)
		assert.Nil(t, output)
	})

	t.Run("should return user reader error", func(t *testing.T) {
		readerErr := errors.New("reader failed")
		userReader := NewMockUserReader(t)

		userReader.EXPECT().GetUser(mock.Anything, input.UserID).Return(nil, readerErr)

		output, err := NewGetUser(userReader).Execute(context.Background(), input)

		assert.ErrorIs(t, err, readerErr)
		assert.Nil(t, output)
	})
}
