package kernel

import (
	"errors"
	"strings"
)

var ErrEmptyString = errors.New("empty string")

type NonEmptyString struct {
	value string
}

func NewNonEmptyString(val string) (NonEmptyString, error) {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return NonEmptyString{}, ErrEmptyString
	}

	return NonEmptyString{value: trimmed}, nil
}

func (s NonEmptyString) String() string {
	return s.value
}
