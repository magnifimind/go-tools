package datastructures

import (
	"container/heap"
)

// The generic Heap implementation from before
// T is the type of the items in the heap.
type Heap[T any] struct {
	items []T
	less  func(a, b T) bool
}

func NewHeap[T any](less func(a, b T) bool) *Heap[T] {
	return &Heap[T]{
		less: less,
	}
}
func (h *Heap[T]) Len() int           { return len(h.items) }
func (h *Heap[T]) Less(i, j int) bool { return h.less(h.items[i], h.items[j]) }
func (h *Heap[T]) Swap(i, j int)      { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h *Heap[T]) Push(x any)         { h.items = append(h.items, x.(T)) }
func (h *Heap[T]) Pop() any {
	old := h.items
	n := len(old)
	x := old[n-1]
	h.items = old[0 : n-1]
	return x
}
func (h *Heap[T]) PushItem(item T) { heap.Push(h, item) }
func (h *Heap[T]) PopItem() T      { return heap.Pop(h).(T) }
func (h *Heap[T]) Size() int       { return len(h.items) }
func (h *Heap[T]) IsEmpty() bool   { return len(h.items) == 0 }
