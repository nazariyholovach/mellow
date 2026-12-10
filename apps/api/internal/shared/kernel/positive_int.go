package kernel

import (
	"errors"
	"fmt"
)

var ErrInvalidPositiveInt = errors.New("invalid positive integer")

type PositiveInt struct {
	value int
}

func NewPositiveInt(val int) (PositiveInt, error) {
	if val <= 0 {
		return PositiveInt{}, fmt.Errorf("%w: %d", ErrInvalidPositiveInt, val)
	}

	return PositiveInt{value: val}, nil
}

func (i PositiveInt) Int() int {
	return i.value
}
