package datastructures

import (
	"github.com/stretchr/testify/assert"
	"math"
	"testing"
)

func TestComplexAdd(t *testing.T) {
	a := complex(1, 2) // 1 + 2i
	b := complex(3, 4) // 3 + 4i
	result := a + b
	expected := complex(4, 6) // 4 + 6i
	assert.Equal(t, expected, result)
}

func TestComplexMultiply(t *testing.T) {
	a := complex(1, 2) // 1 + 2i
	b := complex(3, 4) // 3 + 4i
	result := a * b
	expected := complex(-5, 10) // -5 + 10i
	assert.Equal(t, expected, result)
}

func TestComplexConjugate(t *testing.T) {
	a := complex(1, 2) // 1 + 2i
	result := complex(real(a), -imag(a))
	expected := complex(1, -2) // 1 - 2i
	assert.Equal(t, expected, result)
}

func TestComplexMagnitude(t *testing.T) {
	a := complex(3, 4) // 3 + 4i
	result := abs(a)
	expected := 5.0 // sqrt(3^2 + 4^2) = 5
	assert.Equal(t, expected, result)
}

func abs(c complex128) float64 {
	return math.Sqrt(real(c)*real(c) + imag(c)*imag(c))
}

func TestComplexPhase(t *testing.T) {
	a := complex(1, 1) // 1 + 1i
	result := phase(a)
	expected := 0.7853981633974483 // π/4
	assert.Equal(t, expected, result)
}

func phase(c complex128) float64 {
	return math.Atan2(imag(c), real(c))
}

func TestComplexDivision(t *testing.T) {
	a := complex(1, 2) // 1 + 2i
	b := complex(3, 4) // 3 + 4i
	result := a / b
	expected := complex(0.44, 0.08) // (1 + 2i) / (3 + 4i) = 0.44 + 0.08i
	assert.InDelta(t, real(expected), real(result), 0.01)
	assert.InDelta(t, imag(expected), imag(result), 0.01)
}
