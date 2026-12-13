package kernel

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var ErrInvalidUUID = errors.New("invalid UUID")

type UUID struct {
	value uuid.UUID
}

func NewUUID(id uuid.UUID) UUID {
	return UUID{value: id}
}

func ParseUUID(val string) (UUID, error) {
	id, err := uuid.Parse(val)
	if err != nil {
		return UUID{}, fmt.Errorf("%w: %v", ErrInvalidUUID, err)
	}

	return UUID{value: id}, nil
}

func GenerateUUID() UUID {
	return UUID{value: uuid.New()}
}

func (u UUID) UUID() uuid.UUID {
	return u.value
}

func (u UUID) String() string {
	return u.value.String()
}
