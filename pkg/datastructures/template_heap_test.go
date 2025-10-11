package main

import (
	"container/heap"
	"github.com/stretchr/testify/assert"
	"testing"
)

// Task is our custom data structure.
type Task struct {
	Name     string
	Priority int
}

func TestPriorityHeap(t *testing.T) {
	taskMinHeap := New[Task](func(a, b Task) bool {
		return a.Priority < b.Priority
	})
	heap.Init(taskMinHeap) // Initialize the heap

	taskMinHeap.PushItem(Task{Name: "Write documentation", Priority: 4})
	taskMinHeap.PushItem(Task{Name: "Fix critical bug", Priority: 1})
	taskMinHeap.PushItem(Task{Name: "Deploy to production", Priority: 2})

	assert.Equal(t, 3, taskMinHeap.Size())
	assert.Equal(t, Task{Name: "Fix critical bug", Priority: 1}, taskMinHeap.PopItem())
	assert.Equal(t, Task{Name: "Deploy to production", Priority: 2}, taskMinHeap.PopItem())
	assert.Equal(t, Task{Name: "Write documentation", Priority: 4}, taskMinHeap.PopItem())

	taskMaxHeap := New[Task](func(a, b Task) bool {
		return a.Priority > b.Priority
	})
	heap.Init(taskMaxHeap)

	// Add the same tasks
	taskMaxHeap.PushItem(Task{Name: "Write documentation", Priority: 4})
	taskMaxHeap.PushItem(Task{Name: "Fix critical bug", Priority: 1})
	taskMaxHeap.PushItem(Task{Name: "Deploy to production", Priority: 2})

	assert.Equal(t, 3, taskMaxHeap.Size())
	assert.Equal(t, Task{Name: "Write documentation", Priority: 4}, taskMaxHeap.PopItem())
	assert.Equal(t, Task{Name: "Deploy to production", Priority: 2}, taskMaxHeap.PopItem())
	assert.Equal(t, Task{Name: "Fix critical bug", Priority: 1}, taskMaxHeap.PopItem())
}
