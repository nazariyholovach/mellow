package kernel

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"
)

const maxEmailLength = 254

var ErrInvalidEmail = errors.New("invalid email")

type Email struct {
	value string
}

func NewEmail(val string) (Email, error) {
	normalized := strings.ToLower(strings.TrimSpace(val))
	if len(normalized) > maxEmailLength {
		return Email{}, fmt.Errorf("%w: longer than %d characters", ErrInvalidEmail, maxEmailLength)
	}

	address, err := mail.ParseAddress(normalized)
	if err != nil {
		return Email{}, fmt.Errorf("%w: %v", ErrInvalidEmail, err)
	}

	bareAddress := mail.Address{Address: address.Address}
	if bareAddress.String() != "<"+normalized+">" {
		return Email{}, fmt.Errorf("%w: must contain only the address", ErrInvalidEmail)
	}

	return Email{value: normalized}, nil
}

func (e Email) String() string {
	return e.value
}
