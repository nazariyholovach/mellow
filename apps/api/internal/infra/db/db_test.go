package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewDatabase(t *testing.T) {
	t.Run("should return connection failed error when database is unreachable", func(t *testing.T) {
		database, err := NewDatabase(context.Background(), Config{URL: "postgres://127.0.0.1:1/mellow"})

		require.ErrorIs(t, err, ErrConnectionFailed)
		require.Nil(t, database)
	})
}
