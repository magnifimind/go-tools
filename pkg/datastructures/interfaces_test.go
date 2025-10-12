package datastructures

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

type geometry interface {
	area() float64
	perimeter() float64
}

type rectangle struct {
	width, height float64
}

type circle struct {
	radius float64
}

// The Most Important Rule: Consistency
// If any method on a type has a pointer receiver, all methods on that type should have a pointer receiver.
// In our case, rectangle is both immutable and a small struct, so we can use value receivers without performance concerns.
func (r rectangle) area() float64 {
	return r.width * r.height
}

func (r rectangle) perimeter() float64 {
	return 2 * (r.width + r.height)
}

func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c circle) perimeter() float64 {
	return 2 * math.Pi * c.radius
}

func TestPolymorphism(t *testing.T) {
	shapes := []geometry{
		rectangle{width: 3, height: 4},
		circle{radius: 5},
	}
	assert.Equal(t, shapes[0], rectangle{width: 3, height: 4})
	assert.Equal(t, shapes[1], circle{radius: 5})
	assert.Equal(t, shapes[0].area(), 12.0)
	assert.Equal(t, shapes[0].perimeter(), 14.0)
	assert.InDelta(t, shapes[1].area(), 78.5398, 0.0001)
	assert.InDelta(t, shapes[1].perimeter(), 31.4159, 0.0001)
}
