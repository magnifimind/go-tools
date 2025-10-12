package datastructures

import "container/list"

// Element is a generic wrapper around a container/list.Element.
// It provides type-safe access to the underlying value.
type Element[T any] struct {
	// e is the underlying standard library list element.
	e *list.Element
}

// Value returns the value of the list element in a type-safe way.
func (e *Element[T]) Value() T {
	// This type assertion is safe because our List wrapper ensures
	// that only values of type T are ever added.
	return e.e.Value.(T)
}

// Next returns the next list element or nil.
func (e *Element[T]) Next() *Element[T] {
	next := e.e.Next()
	if next == nil {
		return nil
	}
	return &Element[T]{e: next}
}

// Prev returns the previous list element or nil.
func (e *Element[T]) Prev() *Element[T] {
	prev := e.e.Prev()
	if prev == nil {
		return nil
	}
	return &Element[T]{e: prev}
}

// List is a generic, type-safe wrapper around a container/list.List.
type List[T any] struct {
	// l is the underlying standard library list.
	l *list.List
}

// New creates and returns a new, empty generic List.
func NewList[T any]() *List[T] {
	return &List[T]{l: list.New()}
}

// Len returns the number of elements in the list.
func (l *List[T]) Len() int {
	return l.l.Len()
}

// Front returns the first element of the list or nil if the list is empty.
func (l *List[T]) Front() *Element[T] {
	front := l.l.Front()
	if front == nil {
		return nil
	}
	return &Element[T]{e: front}
}

// Back returns the last element of the list or nil if the list is empty.
func (l *List[T]) Back() *Element[T] {
	back := l.l.Back()
	if back == nil {
		return nil
	}
	return &Element[T]{e: back}
}

// PushFront inserts a new element with value v at the front of the list.
func (l *List[T]) PushFront(v T) *Element[T] {
	return &Element[T]{e: l.l.PushFront(v)}
}

// PushBack inserts a new element with value v at the back of the list.
func (l *List[T]) PushBack(v T) *Element[T] {
	return &Element[T]{e: l.l.PushBack(v)}
}

// Remove removes an element from the list and returns its value.
func (l *List[T]) Remove(e *Element[T]) T {
	val := l.l.Remove(e.e)
	return val.(T)
}

// ToSlice converts the list to a slice of T.
// The elements are ordered from front to back.
func (l *List[T]) ToSlice() []T {
	s := make([]T, 0, l.Len())
	for e := l.Front(); e != nil; e = e.Next() {
		s = append(s, e.Value())
	}
	return s
}

func (l *List[T]) Clear() {
	l.l.Init()
}

func (l *List[T]) IsEmpty() bool {
	return l.l.Len() == 0
}
