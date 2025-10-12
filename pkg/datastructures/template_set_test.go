package datastructures

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSetAddRemove(t *testing.T) {
	intSet := NewSet[int]()
	intSet.Add(1)
	intSet.Add(2)
	intSet.Add(2) // Adding a duplicate has no effect

	assert.Equal(t, 2, intSet.Size())
	assert.True(t, intSet.Contains(2))
	assert.False(t, intSet.Contains(3))
	intSet.Remove(1)
	assert.Equal(t, 1, intSet.Size())
	assert.False(t, intSet.Contains(1))
}

func TestSetElements(t *testing.T) {
	strSet := NewSet[string]()
	strSet.Add("apple")
	strSet.Add("banana")
	strSet.Add("cherry")

	elements := strSet.Elements()
	assert.Len(t, elements, 3)
	assert.Contains(t, elements, "apple")
	assert.Contains(t, elements, "banana")
	assert.Contains(t, elements, "cherry")
}

func TestSetClearIsEmpty(t *testing.T) {
	set := NewSet[int]()
	assert.True(t, set.IsEmpty())
	set.Add(1)
	assert.False(t, set.IsEmpty())
	set.Clear()
	assert.True(t, set.IsEmpty())
}

func TestSetUnion(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)

	setB := NewSet[int]()
	setB.Add(2)
	setB.Add(3)

	unionSet := setA.Union(setB)
	assert.Equal(t, 3, unionSet.Size())
	assert.True(t, unionSet.Contains(1))
	assert.True(t, unionSet.Contains(2))
	assert.True(t, unionSet.Contains(3))
}

func TestSetWithCustomType(t *testing.T) {
	type Point struct {
		X, Y int
	}

	pointSet := NewSet[Point]()
	pointSet.Add(Point{X: 1, Y: 2})
	pointSet.Add(Point{X: 3, Y: 4})
	pointSet.Add(Point{X: 1, Y: 2}) // Duplicate

	assert.Equal(t, 2, pointSet.Size())
	assert.True(t, pointSet.Contains(Point{X: 1, Y: 2}))
	assert.False(t, pointSet.Contains(Point{X: 1, Y: 3}))
	assert.False(t, pointSet.Contains(Point{X: 5, Y: 6}))
}

func TestSetIntersection(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)
	setA.Add(3)

	setB := NewSet[int]()
	setB.Add(2)
	setB.Add(3)
	setB.Add(4)

	intersectionSet := setA.Intersection(setB)
	assert.Equal(t, 2, intersectionSet.Size())
	assert.True(t, intersectionSet.Contains(2))
	assert.True(t, intersectionSet.Contains(3))
	assert.False(t, intersectionSet.Contains(1))
	assert.False(t, intersectionSet.Contains(4))
}

func TestSetDifference(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)
	setA.Add(3)

	setB := NewSet[int]()
	setB.Add(2)
	setB.Add(4)

	differenceSet := setA.Difference(setB)
	assert.Equal(t, 2, differenceSet.Size())
	assert.True(t, differenceSet.Contains(1))
	assert.True(t, differenceSet.Contains(3))
	assert.False(t, differenceSet.Contains(2))
	assert.False(t, differenceSet.Contains(4))
}

func TestSetDifferenceEmpty(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)

	setB := NewSet[int]() // Empty set

	differenceSet := setA.Difference(setB)
	assert.Equal(t, 2, differenceSet.Size())
	assert.True(t, differenceSet.Contains(1))
	assert.True(t, differenceSet.Contains(2))
}

func TestSetUnionWithEmpty(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)

	setB := NewSet[int]() // Empty set

	unionSet := setA.Union(setB)
	assert.Equal(t, 2, unionSet.Size())
	assert.True(t, unionSet.Contains(1))
	assert.True(t, unionSet.Contains(2))
}

func TestSetIntersectionWithEmpty(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)

	setB := NewSet[int]() // Empty set

	intersectionSet := setA.Intersection(setB)
	assert.Equal(t, 0, intersectionSet.Size())
}

func TestSetUnionWithItself(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)

	unionSet := setA.Union(setA)
	assert.Equal(t, 2, unionSet.Size())
	assert.True(t, unionSet.Contains(1))
	assert.True(t, unionSet.Contains(2))
}

func TestSetIntersectionWithItself(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)

	intersectionSet := setA.Intersection(setA)
	assert.Equal(t, 2, intersectionSet.Size())
	assert.True(t, intersectionSet.Contains(1))
	assert.True(t, intersectionSet.Contains(2))
}

func TestSetDifferenceWithItself(t *testing.T) {
	setA := NewSet[int]()
	setA.Add(1)
	setA.Add(2)

	differenceSet := setA.Difference(setA)
	assert.Equal(t, 0, differenceSet.Size())
}

func TestSetAddRemoveCustomType(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}

	personSet := NewSet[Person]()
	alice := Person{Name: "Alice", Age: 30}
	bob := Person{Name: "Bob", Age: 25}

	personSet.Add(alice)
	personSet.Add(bob)
	personSet.Add(alice) // Duplicate

	assert.Equal(t, 2, personSet.Size())
	assert.True(t, personSet.Contains(alice))
	assert.False(t, personSet.Contains(Person{Name: "Charlie", Age: 35}))

	personSet.Remove(alice)
	assert.Equal(t, 1, personSet.Size())
	assert.False(t, personSet.Contains(alice))
}
