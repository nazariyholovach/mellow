package optional

func Map[T, R any](value *T, convert func(T) R) *R {
	if value == nil {
		return nil
	}

	result := convert(*value)
	return &result
}
