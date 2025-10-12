package datastructures

import (
	"container/heap"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestPriorityHeap(t *testing.T) {
	type Task struct {
		Name     string
		Priority int
	}

	taskMinHeap := NewHeap[Task](func(a, b Task) bool {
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

	taskMaxHeap := NewHeap[Task](func(a, b Task) bool {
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

func TestHeapWithStrings(t *testing.T) {
	strHeap := NewHeap[string](func(a, b string) bool {
		return a < b // Min-heap based on lexicographical order
	})
	heap.Init(strHeap)

	strHeap.PushItem("banana")
	strHeap.PushItem("apple")
	strHeap.PushItem("cherry")

	assert.Equal(t, 3, strHeap.Size())
	assert.Equal(t, "apple", strHeap.PopItem())
	assert.Equal(t, "banana", strHeap.PopItem())
	assert.Equal(t, "cherry", strHeap.PopItem())
}

func TestHeapWithIntegers(t *testing.T) {
	intHeap := NewHeap[int](func(a, b int) bool {
		return a < b // Min-heap
	})
	heap.Init(intHeap)

	for i := 5; i > 0; i-- {
		intHeap.PushItem(i)
	}

	assert.Equal(t, 5, intHeap.Size())
	for i := 1; i <= 5; i++ {
		assert.Equal(t, i, intHeap.PopItem())
	}
}

func TestHeapWithCustomType(t *testing.T) {
	type Point struct {
		X, Y int
	}

	pointHeap := NewHeap[Point](func(a, b Point) bool {
		return a.X*a.X+a.Y*a.Y < b.X*b.X+b.Y*b.Y // Min-heap based on distance from origin
	})
	heap.Init(pointHeap)

	pointHeap.PushItem(Point{X: 3, Y: 4}) // Distance = 5
	pointHeap.PushItem(Point{X: 1, Y: 1}) // Distance = sqrt(2)
	pointHeap.PushItem(Point{X: 0, Y: 2}) // Distance = 2

	assert.Equal(t, 3, pointHeap.Size())
	assert.Equal(t, Point{X: 1, Y: 1}, pointHeap.PopItem())
	assert.Equal(t, Point{X: 0, Y: 2}, pointHeap.PopItem())
	assert.Equal(t, Point{X: 3, Y: 4}, pointHeap.PopItem())
}

func TestHeapEmptyPop(t *testing.T) {
	intHeap := NewHeap[int](func(a, b int) bool {
		return a < b
	})
	heap.Init(intHeap)

	assert.Equal(t, 0, intHeap.Size())
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic when popping from empty heap")
		}
	}()
	intHeap.PopItem() // Should panic
}

//func TestHeapPushNil(t *testing.T) {
//	type Item struct {
//		Value string
//	}
//	itemHeap := NewHeap[*Item](func(a, b *Item) bool {
//		return a.Value < b.Value
//	})
//	heap.Init(itemHeap)
//
//	itemHeap.PushItem(&Item{Value: "first"})
//	itemHeap.PushItem(nil) // Push nil item
//	itemHeap.PushItem(&Item{Value: "second"})
//
//	assert.Equal(t, 3, itemHeap.Size())
//	assert.Nil(t, itemHeap.PopItem()) // Nil should come out first in min-heap
//	assert.Equal(t, &Item{Value: "first"}, itemHeap.PopItem())
//	assert.Equal(t, &Item{Value: "second"}, itemHeap.PopItem())
//}

//func TestHeapWithFloats(t *testing.T) {
//	floatHeap := NewHeap[float64](func(a, b float64) bool {
//		return a < b // Min-heap
//	})
//	heap.Init(floatHeap)
//
//	floatHeap.PushItem(3.14)
//	floatHeap.PushItem(1.59)
//	floatHeap.PushItem(2.65)
//
//	assert.Equal(t, 3, floatHeap.Size())
//	assert.Equal(t, 1.59, floatHeap.PopItem())
//	assert.Equal(t, 2.65, floatHeap.PopItem())
//	assert.Equal(t, 3.14, floatHeap.PopItem())
//}
