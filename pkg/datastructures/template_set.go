package datastructures

type Set[T comparable] struct {
	items map[T]struct{}
}

// New creates and returns a new Set.
func NewSet[T comparable]() *Set[T] {
	return &Set[T]{
		items: make(map[T]struct{}),
	}
}

// Add inserts an element into the set.
// The value is an empty struct because it uses zero memory.
func (s *Set[T]) Add(element T) {
	s.items[element] = struct{}{}
}

// Remove deletes an element from the set.
func (s *Set[T]) Remove(element T) {
	delete(s.items, element)
}

// Contains checks if an element exists in the set.
func (s *Set[T]) Contains(element T) bool {
	_, exists := s.items[element]
	return exists
}

// Size returns the number of elements in the set.
func (s *Set[T]) Size() int {
	return len(s.items)
}

// Elements returns a slice containing all elements of the set.
// Note: The order of elements is not guaranteed.
func (s *Set[T]) Elements() []T {
	elements := make([]T, 0, len(s.items))
	for item := range s.items {
		elements = append(elements, item)
	}
	return elements
}

func (s *Set[T]) Clear() {
	s.items = make(map[T]struct{})
}

func (s *Set[T]) IsEmpty() bool {
	return len(s.items) == 0
}

func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	for item := range s.items {
		result.Add(item)
	}
	for item := range other.items {
		result.Add(item)
	}
	return result
}

func (s *Set[T]) Intersection(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	for item := range s.items {
		if other.Contains(item) {
			result.Add(item)
		}
	}
	return result
}

func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	for item := range s.items {
		if !other.Contains(item) {
			result.Add(item)
		}
	}
	return result
}
