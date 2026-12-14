package kernel

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrInvalidTimestamp = errors.New("invalid timestamp")

type Timestamp struct {
	value time.Time
}

func NewTimestamp(t time.Time) Timestamp {
	return Timestamp{value: t.UTC()}
}

func ParseTimestamp(val string) (Timestamp, error) {
	parsed, err := time.Parse(time.RFC3339, val)
	if err != nil {
		return Timestamp{}, fmt.Errorf("%w: %v", ErrInvalidTimestamp, err)
	}

	// time.Parse accepts offsets such as +24:00 and +00:60, which RFC 3339 forbids.
	if !strings.HasSuffix(val, "Z") {
		offset := val[len(val)-len("00:00"):]
		if _, err := time.Parse("15:04", offset); err != nil {
			return Timestamp{}, fmt.Errorf("%w: time zone offset out of range: %q", ErrInvalidTimestamp, offset)
		}
	}

	// RFC 3339 allows only four-digit years, and converting to UTC can push the year past that.
	utc := parsed.UTC()
	if year := utc.Year(); year < 0 || year > 9999 {
		return Timestamp{}, fmt.Errorf("%w: UTC year out of range: %d", ErrInvalidTimestamp, year)
	}

	return Timestamp{value: utc}, nil
}

func (t Timestamp) Time() time.Time {
	return t.value
}

func (t Timestamp) String() string {
	return t.value.Format("2006-01-02T15:04:05.000Z07:00")
}
