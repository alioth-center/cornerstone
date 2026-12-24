package values

func ValueOfPtr[T any](value *T, fallback T) T {
	if value == nil {
		return fallback
	}

	return *value
}

func ValueOfAny[T any](input any, fallback T) T {
	if input == nil {
		return fallback
	}

	if convert, convertSuccess := input.(T); convertSuccess {
		return convert
	}

	return fallback
}

func ValueOfAnyMap[K comparable, T any](m map[K]any, key K, fallback T) T {
	if len(m) == 0 {
		return fallback
	}
	value, exist := m[key]
	if !exist {
		return fallback
	}

	return ValueOfAny(value, fallback)
}
