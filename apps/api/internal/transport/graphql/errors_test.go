package graphql

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func TestPresentError(t *testing.T) {
	ctx := context.Background()

	t.Run("should present each wrapped client error with its message and code", func(t *testing.T) {
		for _, clientErr := range clientErrors {
			err := fmt.Errorf("wrapped: %w", clientErr.err)

			presented := PresentError(ctx, err)

			assert.Equal(t, clientErr.msg, presented.Message, clientErr.code)
			assert.Equal(t, map[string]any{"code": clientErr.code}, presented.Extensions, clientErr.code)
		}
	})

	t.Run("should pass gqlgen error through unchanged", func(t *testing.T) {
		gqlErr := gqlerror.Errorf("invalid email: mail: no angle-addr")

		presented := PresentError(ctx, gqlErr)

		assert.Same(t, gqlErr, presented)
	})

	t.Run("should hide unknown error behind internal error", func(t *testing.T) {
		err := fmt.Errorf("create user: %w", errors.New(`ERROR: duplicate key value violates unique constraint "users_email_key" (SQLSTATE 23505)`))

		presented := PresentError(ctx, err)

		assert.Equal(t, "internal server error", presented.Message)
		assert.Equal(t, map[string]any{"code": codeInternal}, presented.Extensions)
		assert.NotContains(t, presented.Error(), "SQLSTATE")
	})
}
