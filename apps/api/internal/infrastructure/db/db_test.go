package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Run("should return connection failed error when database is unreachable", func(t *testing.T) {
		db, err := New(context.Background(), Config{URL: "postgres://127.0.0.1:1/mellow"})

		require.ErrorIs(t, err, ErrConnectionFailed)
		require.Nil(t, db)
	})
}
