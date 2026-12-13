package graphql

import (
	"context"
	"errors"
	"log/slog"

	"github.com/99designs/gqlgen/graphql"
	authapp "github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	authdomain "github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

const (
	codeInvalidCredentials = "INVALID_CREDENTIALS"
	codeEmailTaken         = "EMAIL_TAKEN"
	codeInternal           = "INTERNAL"
)

var clientErrors = []struct {
	err  error
	msg  string
	code string
}{
	// auth
	{authapp.ErrInvalidCredentials, "invalid email or password", codeInvalidCredentials},
	{authdomain.ErrUserAlreadyExists, "email is already taken", codeEmailTaken},
}

func PresentError(ctx context.Context, err error) *gqlerror.Error {
	for _, clientErr := range clientErrors {
		if errors.Is(err, clientErr.err) {
			return newError(ctx, clientErr.msg, clientErr.code)
		}
	}

	var gqlErr *gqlerror.Error
	if errors.As(err, &gqlErr) {
		return gqlErr
	}

	slog.ErrorContext(ctx, "graphql request failed", "error", err)
	return newError(ctx, "internal server error", codeInternal)
}

func newError(ctx context.Context, msg, code string) *gqlerror.Error {
	return &gqlerror.Error{
		Message:    msg,
		Path:       graphql.GetPath(ctx),
		Extensions: map[string]any{"code": code},
	}
}
