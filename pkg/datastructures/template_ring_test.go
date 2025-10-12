package datastructures

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestNew verifies the constructor for the generic ring.
func TestNewRing(t *testing.T) {
	t.Run("creates a ring with positive size", func(t *testing.T) {
		r := NewRing[int](5)
		assert.NotNil(t, r)
		assert.Equal(t, 5, r.Len())
	})

	t.Run("returns nil for zero size", func(t *testing.T) {
		r := NewRing[string](0)
		assert.Nil(t, r)
	})

	t.Run("returns nil for negative size", func(t *testing.T) {
		r := NewRing[float64](-1)
		assert.Nil(t, r)
	})
}

// TestValueAndSetValue tests getting and setting values.
func TestRingValueAndSetValue(t *testing.T) {
	r := NewRing[string](3)

	// Check initial zero value
	assert.Equal(t, "", r.Value())

	r.SetValue("a")
	assert.Equal(t, "a", r.Value())

	next := r.Next()
	next.SetValue("b")
	assert.Equal(t, "b", next.Value())
	assert.Equal(t, "a", r.Value()) // Original pointer is unchanged
}

// TestNavigation tests Prev, Next, and Move methods.
func TestRingNavigation(t *testing.T) {
	r := NewRing[int](3)
	current := r

	// Populate the ring
	for i := 0; i < r.Len(); i++ {
		current.SetValue(i + 1)
		current = current.Next()
	} // Ring is now 1, 2, 3. 'current' points to 1.

	// Test Next()
	assert.Equal(t, 1, current.Value())
	current = current.Next()
	assert.Equal(t, 2, current.Value())
	current = current.Next()
	assert.Equal(t, 3, current.Value())
	current = current.Next() // Should wrap around
	assert.Equal(t, 1, current.Value())

	// Test Prev()
	current = current.Prev()
	assert.Equal(t, 3, current.Value())

	// Test Move() forward
	moved := current.Move(4) // 3 -> 1 -> 2 -> 3 -> 1
	assert.Equal(t, 1, moved.Value())

	// Test Move() backward
	moved = current.Move(-5) // 3 -> 2 -> 1 -> 3 -> 2 -> 1
	assert.Equal(t, 1, moved.Value())
}

// TestDo tests iterating over the ring.
func TestRingDo(t *testing.T) {
	r := NewRing[string](4)
	current := r
	for i := 0; i < r.Len(); i++ {
		current.SetValue("v" + strconv.Itoa(i))
		current = current.Next()
	} // Ring: v0, v1, v2, v3. 'current' points to v0.

	var result []string
	current.Do(func(v string) {
		result = append(result, v)
	})

	expected := []string{"v0", "v1", "v2", "v3"}
	assert.Equal(t, expected, result)
}

// TestToSlice tests converting the ring to a slice.
func TestRingToSlice(t *testing.T) {
	r := NewRing[int](3)
	current := r
	current.SetValue(10)
	current = current.Next()
	current.SetValue(20)
	current = current.Next()
	current.SetValue(30) // Ring is 10, 20, 30

	// Start slice from element with value 20
	slice := current.Prev().ToSlice()
	expected := []int{20, 30, 10}
	assert.Equal(t, expected, slice)
}

// TestWithStructs ensures the ring works with custom types.
func TestRingWithStructs(t *testing.T) {
	type User struct {
		ID   int
		Name string
	}

	r := NewRing[User](2)
	r.SetValue(User{ID: 1, Name: "Alice"})
	r.Next().SetValue(User{ID: 2, Name: "Bob"})

	assert.Equal(t, "Alice", r.Value().Name)
	assert.Equal(t, "Bob", r.Next().Value().Name)
}
