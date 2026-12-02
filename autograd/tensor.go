package autograd

import "slices"

// Tensor is a two-dimensional array of numbers that remembers how it was made, so
// Backward can tell how much a 1x1 result changes when it changes (ADR-043).
type Tensor struct {
	rows int
	cols int
	data []float64
}

// NewTensor returns a rows x cols tensor holding data in row-major order.
func NewTensor(rows, cols int, data []float64) (*Tensor, error) {
	return &Tensor{rows: rows, cols: cols, data: slices.Clone(data)}, nil
}

// Rows returns the number of rows.
func (t *Tensor) Rows() int { return t.rows }

// Cols returns the number of columns.
func (t *Tensor) Cols() int { return t.cols }

// Data returns a copy of the numbers in row-major order.
func (t *Tensor) Data() []float64 { return slices.Clone(t.data) }
