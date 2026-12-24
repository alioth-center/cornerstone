package values

import "context"

// GetStructFromContext retrieves a struct of type T from the context using the given key
func GetStructFromContext[T any](ctx context.Context, key any) (value T, exist bool) {
	// retrieve the pointer from the context
	ptr := ctx.Value(key)
	if ptr == nil {
		return Nil[T](), false
	}

	// attempt to convert the pointer to type T
	content, converted := ptr.(T)
	if !converted {
		return Nil[T](), false
	}

	return content, true
}
