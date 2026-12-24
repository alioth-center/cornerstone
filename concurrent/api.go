package concurrent

import "cmp"

// Map is a generic concurrent-safe map interface
type Map[K comparable, V any] interface {
	// Get retrieves the value associated with the key k.
	// Returns the value and true if the key exists, otherwise returns the zero value and false.
	Get(k K) (value V, exist bool)

	// Set stores the key-value pair in the map.
	Set(k K, v V)

	// Delete removes the key k from the map.
	Delete(k K)

	// Len returns the number of entries in the map.
	Len() int

	// Clear removes all entries from the map.
	Clear()

	// Range iterates over the map, calling f for each key-value pair.
	// If f returns false, iteration stops.
	Range(f func(K, V) bool)

	// Each iterates over the map, calling f for each key-value pair.
	Each(f func(K, V))

	// Keys returns all keys in the map as a slice.
	Keys() []K

	// Values returns all values in the map as a slice.
	Values() []V

	// Clone returns a shallow copy of the underlying map.
	Clone() map[K]V

	// Replace replaces inner map to given map.
	// The input is copied, so later changes to it do not affect the map,
	// and a nil input is treated as an empty map.
	Replace(input map[K]V)
}

// OrderedMap is a generic concurrent-safe map with a secondary ordered index.
type OrderedMap[K comparable, T cmp.Ordered, V any] interface {
	// Get retrieves the value associated with the key k.
	// Returns the value and true if the key exists, otherwise returns the zero value and false.
	Get(k K) (value V, exist bool)

	// Set stores or replaces the key-value pair in the map.
	// Returns an error if the provided key does not match the key extracted from value.
	Set(k K, v V) error

	// Delete removes the key k from the map.
	Delete(k K)

	// Len returns the number of entries in the map.
	Len() int

	// Clear removes all entries from the map.
	Clear()

	// Before returns up to limit values whose ordered field is strictly less than t.
	// Returned values are always sorted in ascending order.
	Before(t T, limit int) []V

	// After returns up to limit values whose ordered field is strictly greater than t.
	// Returned values are always sorted in ascending order.
	After(t T, limit int) []V

	// RangeByOrder iterates over values in ascending order.
	// If f returns false, iteration stops.
	RangeByOrder(f func(V) bool)
}

// Slice is a generic concurrent-safe slice interface.
type Slice[T any] interface {
	// Get retrieves the value at index i.
	// Returns the value and true if the index exists, otherwise returns the zero value and false.
	Get(i int) (value T, exist bool)

	// Set updates the value at index i.
	// Returns true if the index exists and is updated, otherwise returns false.
	Set(i int, value T) bool

	// Last retrieves the last value in the slice.
	// Returns the value and true if the slice is not empty, otherwise returns the zero value and false.
	Last() (value T, exist bool)

	// Append adds values to the end of the slice.
	Append(values ...T)

	// Delete removes the element at index i.
	// Returns the removed value and true if the index exists, otherwise returns the zero value and false.
	Delete(i int) (value T, exist bool)

	// Len returns the number of elements in the slice.
	Len() int

	// Clear removes all elements from the slice.
	Clear()

	// Range iterates over the slice, calling f for each index-value pair.
	// If f returns false, iteration stops.
	Range(f func(int, T) bool)

	// Each iterates over the slice, calling f for each index-value pair.
	Each(f func(int, T))

	// Clone returns a shallow copy of the underlying slice.
	Clone() []T
}
