package kernel

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var ErrInvalidURL = errors.New("invalid URL")

type URL struct {
	value string
}

func NewURL(val string) (URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(val))
	if err != nil {
		return URL{}, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}

	isWebScheme := parsed.Scheme == "http" || parsed.Scheme == "https"
	if !isWebScheme {
		return URL{}, fmt.Errorf("%w: scheme must be http or https", ErrInvalidURL)
	}

	if parsed.Hostname() == "" {
		return URL{}, fmt.Errorf("%w: host is missing", ErrInvalidURL)
	}

	return URL{value: parsed.String()}, nil
}

func (u URL) String() string {
	return u.value
}
