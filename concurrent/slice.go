package concurrent

import "sync"

var _ Slice[int] = &rwSlice[int]{}

type rwSlice[T any] struct {
	raw   []T
	mutex sync.RWMutex
}

func (s *rwSlice[T]) Get(i int) (value T, exist bool) {
	s.mutex.RLock()
	if i >= 0 && i < len(s.raw) {
		value, exist = s.raw[i], true
	}
	s.mutex.RUnlock()

	return
}

func (s *rwSlice[T]) Set(i int, value T) bool {
	s.mutex.Lock()
	if i >= 0 && i < len(s.raw) {
		s.raw[i] = value
		s.mutex.Unlock()

		return true
	}
	s.mutex.Unlock()

	return false
}

func (s *rwSlice[T]) Last() (value T, exist bool) {
	s.mutex.RLock()
	if length := len(s.raw); length > 0 {
		value, exist = s.raw[length-1], true
	}
	s.mutex.RUnlock()

	return
}

func (s *rwSlice[T]) Append(values ...T) {
	s.mutex.Lock()
	s.raw = append(s.raw, values...)
	s.mutex.Unlock()
}

func (s *rwSlice[T]) Delete(i int) (value T, exist bool) {
	s.mutex.Lock()
	if i >= 0 && i < len(s.raw) {
		value, exist = s.raw[i], true
		s.raw = append(s.raw[:i], s.raw[i+1:]...)
	}
	s.mutex.Unlock()

	return
}

func (s *rwSlice[T]) Len() int {
	s.mutex.RLock()
	length := len(s.raw)
	s.mutex.RUnlock()

	return length
}

func (s *rwSlice[T]) Clear() {
	s.mutex.Lock()
	s.raw = []T{}
	s.mutex.Unlock()
}

func (s *rwSlice[T]) Range(f func(int, T) bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	for i, value := range s.raw {
		if !f(i, value) {
			break
		}
	}
}

func (s *rwSlice[T]) Each(f func(int, T)) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	for i, value := range s.raw {
		f(i, value)
	}
}

func (s *rwSlice[T]) Clone() []T {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	clone := make([]T, len(s.raw))
	copy(clone, s.raw)

	return clone
}

func NewRwSlice[T any]() Slice[T] {
	return &rwSlice[T]{raw: []T{}}
}
