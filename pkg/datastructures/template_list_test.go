package datastructures

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestNew ensures the constructor creates a non-nil, empty list.
func TestNewList(t *testing.T) {
	l := NewList[int]()
	assert.NotNil(t, l)
	assert.Equal(t, 0, l.Len())
	assert.Nil(t, l.Front())
	assert.Nil(t, l.Back())
}

// TestPushAndLen tests adding elements and checking the list's length.
func TestListPushAndLen(t *testing.T) {
	l := NewList[string]()
	assert.Equal(t, 0, l.Len())

	l.PushBack("a")
	assert.Equal(t, 1, l.Len())

	l.PushFront("b")
	assert.Equal(t, 2, l.Len())

	l.PushBack("c")
	assert.Equal(t, 3, l.Len())
}

// TestFrontAndBack tests accessing the first and last elements.
func TestListFrontAndBack(t *testing.T) {
	l := NewList[int]()
	l.PushBack(10)
	l.PushBack(20)
	l.PushFront(5) // List is now: 5, 10, 20

	assert.NotNil(t, l.Front())
	assert.Equal(t, 5, l.Front().Value())

	assert.NotNil(t, l.Back())
	assert.Equal(t, 20, l.Back().Value())
}

// TestRemove tests removing elements from the list.
func TestListRemove(t *testing.T) {
	l := NewList[int]()
	e1 := l.PushBack(1)
	e2 := l.PushBack(2)
	e3 := l.PushBack(3)

	assert.Equal(t, 3, l.Len())

	// Remove middle element
	removedVal := l.Remove(e2)
	assert.Equal(t, 2, removedVal)
	assert.Equal(t, 2, l.Len())
	assert.Equal(t, 1, l.Front().Value())
	assert.Equal(t, 3, l.Back().Value())

	// Remove front element
	l.Remove(e1)
	assert.Equal(t, 1, l.Len())
	assert.Equal(t, 3, l.Front().Value())

	// Remove last element
	l.Remove(e3)
	assert.Equal(t, 0, l.Len())
	assert.Nil(t, l.Front())
}

// TestElementNavigation tests moving between elements.
func TestListElementNavigation(t *testing.T) {
	l := NewList[string]()
	e1 := l.PushBack("one")
	e2 := l.PushBack("two")
	e3 := l.PushBack("three")

	// Forward navigation
	assert.Equal(t, e2, e1.Next())
	assert.Equal(t, e3, e2.Next())
	assert.Nil(t, e3.Next())

	// Backward navigation
	assert.Equal(t, e2, e3.Prev())
	assert.Equal(t, e1, e2.Prev())
	assert.Nil(t, e1.Prev())
}

// TestToSlice verifies the conversion of the list to a slice.
func TestListToSlice(t *testing.T) {
	l := NewList[int]()
	l.PushBack(10)
	l.PushFront(5)
	l.PushBack(20) // List is: 5, 10, 20

	s := l.ToSlice()
	expected := []int{5, 10, 20}

	assert.Equal(t, expected, s)
}

// TestWithStructs ensures the list works with custom comparable types.
func TestListWithStructs(t *testing.T) {
	type User struct {
		ID   int
		Name string
	}

	l := NewList[User]()
	l.PushBack(User{ID: 1, Name: "Alice"})
	l.PushBack(User{ID: 2, Name: "Bob"})

	assert.Equal(t, 2, l.Len())
	assert.Equal(t, "Alice", l.Front().Value().Name)
	assert.Equal(t, "Bob", l.Back().Value().Name)
}

// TestIteration demonstrates a typical loop over the list.
func TestListIteration(t *testing.T) {
	l := NewList[int]()
	for i := 1; i <= 5; i++ {
		l.PushBack(i)
	}

	var result []string
	// Iterate through the list from front to back
	for e := l.Front(); e != nil; e = e.Next() {
		result = append(result, "v"+strconv.Itoa(e.Value()))
	}

	expected := []string{"v1", "v2", "v3", "v4", "v5"}
	assert.Equal(t, expected, result)
}

func TestList_Clear(t *testing.T) {
	l := NewList[int]()
	for i := 1; i <= 5; i++ {
		l.PushBack(i)
	}
	assert.Equal(t, 5, l.Len())

	l.Clear()
	assert.Equal(t, 0, l.Len())
	assert.Nil(t, l.Front())
	assert.Nil(t, l.Back())
}

func TestList_IsEmpty(t *testing.T) {
	l := NewList[int]()
	assert.True(t, l.IsEmpty())

	l.PushBack(1)
	assert.False(t, l.IsEmpty())

	l.Clear()
	assert.True(t, l.IsEmpty())
}

//func TestList_CantPopTwice(t *testing.T) {
//	l := NewList[int]()
//	e := l.PushBack(1)
//	val := l.Remove(e)
//	assert.Equal(t, 1, val)
//
//	// Trying to remove the same element again should not panic but return zero value
//	defer func() {
//		if r := recover(); r != nil {
//			t.Errorf("The code panicked when removing the same element twice: %v", r)
//		}
//	}()
//	val = l.Remove(e) // Should not panic
//	assert.Equal(t, 0, val)
//}
