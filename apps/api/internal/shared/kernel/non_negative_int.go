package kernel

import (
	"errors"
	"fmt"
)

var ErrInvalidNonNegativeInt = errors.New("invalid non-negative integer")

type NonNegativeInt struct {
	value int
}

func NewNonNegativeInt(val int) (NonNegativeInt, error) {
	if val < 0 {
		return NonNegativeInt{}, fmt.Errorf("%w: %d", ErrInvalidNonNegativeInt, val)
	}

	return NonNegativeInt{value: val}, nil
}

func (i NonNegativeInt) Int() int {
	return i.value
}
