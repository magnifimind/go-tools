package datastructures

import (
	"github.com/stretchr/testify/assert"
	"gonum.org/v1/gonum/mat"
	"testing"
)

// gonum.org/v1/gonum/mat only deals with float64 matrices.
func TestMatrixFloat64(t *testing.T) {
	a := mat.NewDense(2, 3, []float64{
		1, 2, 3,
		4, 5, 6,
	})

	b := mat.NewDense(3, 2, []float64{
		7, 8,
		9, 10,
		11, 12,
	})

	var c mat.Dense
	c.Mul(a, b)

	assert.Equal(t, 2, c.RawMatrix().Rows)
	assert.Equal(t, 2, c.RawMatrix().Cols)
	assert.Equal(t, []float64{58, 64, 139, 154}, c.RawMatrix().Data)
}
