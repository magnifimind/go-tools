package datastructures

import "container/ring"

// Ring is a generic, type-safe wrapper around a container/ring.Ring.
type Ring[T any] struct {
	// r is the underlying standard library ring element.
	r *ring.Ring
}

// New creates a new ring of size n.
// If n <= 0, it returns nil.
func NewRing[T any](n int) *Ring[T] {
	if n <= 0 {
		return nil
	}
	return &Ring[T]{r: ring.New(n)}
}

// Value returns the value of the current ring element.
func (r *Ring[T]) Value() T {
	if r.r.Value == nil {
		var zero T // Return the zero value for the type if not set
		return zero
	}
	// This type assertion is safe because our wrapper ensures type T.
	return r.r.Value.(T)
}

// SetValue sets the value of the current ring element.
func (r *Ring[T]) SetValue(v T) {
	r.r.Value = v
}

// Next returns the next ring element.
func (r *Ring[T]) Next() *Ring[T] {
	return &Ring[T]{r: r.r.Next()}
}

// Prev returns the previous ring element.
func (r *Ring[T]) Prev() *Ring[T] {
	return &Ring[T]{r: r.r.Prev()}
}

// Move moves n steps around the ring. n can be positive (forward) or negative (backward).
func (r *Ring[T]) Move(n int) *Ring[T] {
	return &Ring[T]{r: r.r.Move(n)}
}

// Len returns the number of elements in the ring.
func (r *Ring[T]) Len() int {
	return r.r.Len()
}

// Do calls a function for each element of the ring, in order.
func (r *Ring[T]) Do(f func(v T)) {
	r.r.Do(func(val any) {
		if val != nil {
			f(val.(T))
		}
	})
}

// ToSlice converts the ring's values to a slice.
// The slice starts with the current element's value.
func (r *Ring[T]) ToSlice() []T {
	s := make([]T, 0, r.Len())
	r.Do(func(v T) {
		s = append(s, v)
	})
	return s
}
