package autograd

import (
	"errors"
	"slices"
)

// MaxTensorElements is the most numbers a tensor may hold: a program must not be able to
// allocate more than the interpreter can survive.
const MaxTensorElements = 1_000_000

var (
	// ErrInvalidShape is returned for a shape with a dimension below 1 or numbers that do not fit it.
	ErrInvalidShape = errors.New("invalid tensor shape")
	// ErrTooLarge is returned for a tensor that would hold more than MaxTensorElements numbers.
	ErrTooLarge = errors.New("tensor too large")
)

// Tensor is a two-dimensional array of numbers that remembers how it was made, so
// Backward can tell how much a 1x1 result changes when it changes (ADR-043).
type Tensor struct {
	rows int
	cols int
	data []float64
}

// NewTensor returns a rows x cols tensor holding a copy of data in row-major order.
// It returns ErrInvalidShape, ErrTooLarge or, for a number that is not finite, ErrOverflow.
func NewTensor(rows, cols int, data []float64) (*Tensor, error) {
	if err := checkShape(rows, cols); err != nil {
		return nil, err
	}
	if len(data) != rows*cols {
		return nil, ErrInvalidShape
	}
	if slices.ContainsFunc(data, notFinite) {
		return nil, ErrOverflow
	}
	return &Tensor{rows: rows, cols: cols, data: slices.Clone(data)}, nil
}

func checkShape(rows, cols int) error {
	if rows < 1 || cols < 1 {
		return ErrInvalidShape
	}
	if rows > MaxTensorElements/cols {
		return ErrTooLarge
	}
	return nil
}

// Rows returns the number of rows.
func (t *Tensor) Rows() int { return t.rows }

// Cols returns the number of columns.
func (t *Tensor) Cols() int { return t.cols }

// Data returns a copy of the numbers in row-major order.
func (t *Tensor) Data() []float64 { return slices.Clone(t.data) }
