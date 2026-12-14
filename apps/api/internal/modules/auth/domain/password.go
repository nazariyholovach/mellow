package domain

import (
	"errors"
	"strings"
)

const (
	MinPasswordLength = 8
	MaxPasswordLength = 128
)

var (
	ErrPasswordTooShort         = errors.New("password too short")
	ErrPasswordTooLong          = errors.New("password too long")
	ErrPasswordInvalidCharacter = errors.New("password contains invalid character")
)

type Password struct {
	value string
}

func NormalizePassword(raw string) string {
	return strings.TrimSpace(raw)
}

func NewPassword(raw string) (Password, error) {
	normalized := NormalizePassword(raw)

	for _, char := range normalized {
		if char < ' ' || char > '~' {
			return Password{}, ErrPasswordInvalidCharacter
		}
	}

	if len(normalized) < MinPasswordLength {
		return Password{}, ErrPasswordTooShort
	}
	if len(normalized) > MaxPasswordLength {
		return Password{}, ErrPasswordTooLong
	}

	return Password{value: normalized}, nil
}

// Plaintext is the only way to read the password, so every read of the secret is explicit at the call site.
func (p Password) Plaintext() string {
	return p.value
}

// String redacts the password: without it, fmt and slog print the unexported field, e.g. "{secret}".
func (p Password) String() string {
	return "[REDACTED]"
}
