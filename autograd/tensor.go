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
	grad []float64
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
	return newLeaf(rows, cols, data), nil
}

func newLeaf(rows, cols int, data []float64) *Tensor {
	return &Tensor{rows: rows, cols: cols, data: slices.Clone(data), grad: make([]float64, len(data))}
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

// Grad returns a copy of the gradient: the derivative of the result Backward last ran
// on with respect to each number; zeros until then.
func (t *Tensor) Grad() []float64 { return slices.Clone(t.grad) }

// Detach returns a new leaf with a copy of the numbers: no history, a zero gradient.
func (t *Tensor) Detach() *Tensor { return newLeaf(t.rows, t.cols, t.data) }

// Add returns a + b, element by element.
func (t *Tensor) Add(other *Tensor) (*Tensor, error) {
	return t.elementwise(other, func(x, y float64) float64 { return x + y })
}

// Sub returns a - b, element by element.
func (t *Tensor) Sub(other *Tensor) (*Tensor, error) {
	return t.elementwise(other, func(x, y float64) float64 { return x - y })
}

// Mul returns a * b, element by element (not the matrix product).
func (t *Tensor) Mul(other *Tensor) (*Tensor, error) {
	return t.elementwise(other, func(x, y float64) float64 { return x * y })
}

func (t *Tensor) elementwise(other *Tensor, apply func(x, y float64) float64) (*Tensor, error) {
	data := make([]float64, len(t.data))
	for index := range data {
		data[index] = apply(t.data[index], other.data[index])
	}
	return newLeaf(t.rows, t.cols, data), nil
}
