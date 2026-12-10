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

func NewUUID(val string) (UUID, error) {
	id, err := uuid.Parse(val)
	if err != nil {
		return UUID{}, fmt.Errorf("%w: %v", ErrInvalidUUID, err)
	}

	return UUID{value: id}, nil
}

func GenerateUUID() UUID {
	return UUID{value: uuid.New()}
}

func (u UUID) String() string {
	return u.value.String()
}
