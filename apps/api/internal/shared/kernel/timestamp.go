package kernel

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvalidTimestamp = errors.New("invalid timestamp")
)

type Timestamp struct {
	value time.Time
}

func NewTimestamp(val string) (Timestamp, error) {
	parsed, err := time.Parse(time.RFC3339, val)
	if err != nil {
		return Timestamp{}, fmt.Errorf("%w: %v", ErrInvalidTimestamp, err)
	}

	return Timestamp{value: parsed.UTC()}, nil
}

func (t Timestamp) String() string {
	return t.value.Format(time.RFC3339Nano)
}
