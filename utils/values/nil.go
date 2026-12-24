package values

// Nil returns the zero value of type T
func Nil[T any]() T {
	var zero T

	return zero
}
