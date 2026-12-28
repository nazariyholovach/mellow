package graphql

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/99designs/gqlgen/graphql"
	authapp "github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/application"
	authdomain "github.com/nazariyholovach/mellow/apps/api/internal/modules/auth/domain"
	"github.com/nazariyholovach/mellow/apps/api/internal/shared/kernel"
	"github.com/nazariyholovach/mellow/apps/api/internal/transport/graphql/directives"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

const (
	codeInternal                  = "INTERNAL"
	codeUnauthenticated           = "UNAUTHENTICATED"
	codeInvalidEmail              = "INVALID_EMAIL"
	codeInvalidCredentials        = "INVALID_CREDENTIALS"
	codeInvalidRefreshToken       = "INVALID_REFRESH_TOKEN"
	codeUserNotFound              = "USER_NOT_FOUND"
	codeEmailTaken                = "EMAIL_TAKEN"
	codePasswordTooShort          = "PASSWORD_TOO_SHORT"
	codePasswordTooLong           = "PASSWORD_TOO_LONG"
	codePasswordInvalidCharacter  = "PASSWORD_INVALID_CHARACTER"
	codeInvalidVerificationCode   = "INVALID_VERIFICATION_CODE"
	codeEmailVerificationNotFound = "EMAIL_VERIFICATION_NOT_FOUND"
	codeEmailAlreadyVerified      = "EMAIL_ALREADY_VERIFIED"
	codeResendCooldownActive      = "RESEND_COOLDOWN_ACTIVE"
	codeUnknownOAuthProvider      = "UNKNOWN_OAUTH_PROVIDER"
	codeOAuthEmailNotVerified     = "OAUTH_EMAIL_NOT_VERIFIED"
	codeInvalidOAuthState         = "INVALID_OAUTH_STATE"
)

var clientErrors = []struct {
	err  error
	msg  string
	code string
}{
	// shared
	{kernel.ErrInvalidEmail, "email is invalid", codeInvalidEmail},

	// auth
	{directives.ErrUnauthenticated, "authentication required", codeUnauthenticated},
	{authapp.ErrInvalidCredentials, "invalid email or password", codeInvalidCredentials},
	{authapp.ErrInvalidRefreshToken, "refresh token is invalid or expired", codeInvalidRefreshToken},
	{authdomain.ErrUserNotFound, "user not found", codeUserNotFound},
	{authdomain.ErrUserAlreadyExists, "email is already taken", codeEmailTaken},
	{authdomain.ErrPasswordTooShort, fmt.Sprintf("password must be at least %d characters", authdomain.MinPasswordLength), codePasswordTooShort},
	{authdomain.ErrPasswordTooLong, fmt.Sprintf("password must be at most %d characters", authdomain.MaxPasswordLength), codePasswordTooLong},
	{authdomain.ErrPasswordInvalidCharacter, "password may contain only latin letters, digits, symbols and spaces", codePasswordInvalidCharacter},
	{authapp.ErrInvalidVerificationCode, "verification code is invalid", codeInvalidVerificationCode},
	{authdomain.ErrEmailVerificationNotFound, "no pending email verification", codeEmailVerificationNotFound},
	{authdomain.ErrEmailAlreadyVerified, "email is already verified", codeEmailAlreadyVerified},
	{authdomain.ErrEmailVerificationResendCooldownActive, "verification email was sent recently, try again later", codeResendCooldownActive},
	{authapp.ErrUnknownOAuthProvider, "oauth provider is not supported", codeUnknownOAuthProvider},
	{authapp.ErrOAuthEmailNotVerified, "email is not verified by the oauth provider", codeOAuthEmailNotVerified},
	{authapp.ErrInvalidOAuthState, "oauth login is invalid or expired", codeInvalidOAuthState},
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
