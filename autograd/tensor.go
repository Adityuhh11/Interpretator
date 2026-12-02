package autograd

import (
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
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

// Shape is the number of rows and columns of a tensor.
type Shape struct {
	Rows int
	Cols int
}

func (s Shape) String() string {
	return strconv.Itoa(s.Rows) + "x" + strconv.Itoa(s.Cols)
}

// ShapeError is returned when an operation's precondition on its operands' shapes does not hold.
type ShapeError struct {
	Operation string
	Left      Shape
	Right     Shape
}

func (e *ShapeError) Error() string {
	if e.Operation == "backward" {
		return "backward needs a 1x1 tensor, not " + e.Left.String()
	}
	problem := "do not match"
	if e.Operation == "matmul" {
		problem = "cannot be multiplied"
	}
	return "shapes " + e.Left.String() + " and " + e.Right.String() + " " + problem
}

// Tensor is a two-dimensional array of numbers that remembers how it was made, so
// Backward can tell how much a 1x1 result changes when it changes (ADR-043).
type Tensor struct {
	rows int
	cols int
	data []float64
	grad []float64
	// parents are the tensors this one was made from; propagate adds this tensor's
	// gradient into theirs. Both are empty for a leaf.
	parents   []*Tensor
	propagate func()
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

// GradTensor returns the gradient as a new leaf of the same shape: a copy with no history,
// so a later Backward cannot change it and Backward on a result made from it cannot reach t.
func (t *Tensor) GradTensor() *Tensor { return newLeaf(t.rows, t.cols, t.grad) }

// Detach returns a new leaf with a copy of the numbers: no history, a zero gradient.
func (t *Tensor) Detach() *Tensor { return newLeaf(t.rows, t.cols, t.data) }

func (t *Tensor) shape() Shape { return Shape{Rows: t.rows, Cols: t.cols} }

// Add returns a + b, element by element. The shapes must be the same, or one a 1x1, or
// one a 1xc row and the other rows x c; otherwise the error is a *ShapeError.
func (t *Tensor) Add(other *Tensor) (*Tensor, error) {
	return t.elementwise("add", other, func(x, y float64) float64 { return x + y },
		func(x, y float64) float64 { return 1 }, func(x, y float64) float64 { return 1 })
}

// Sub returns a - b, element by element, broadcasting as Add does.
func (t *Tensor) Sub(other *Tensor) (*Tensor, error) {
	return t.elementwise("subtract", other, func(x, y float64) float64 { return x - y },
		func(x, y float64) float64 { return 1 }, func(x, y float64) float64 { return -1 })
}

// Mul returns a * b, element by element (not the matrix product), broadcasting as Add does.
func (t *Tensor) Mul(other *Tensor) (*Tensor, error) {
	return t.elementwise("multiply", other, func(x, y float64) float64 { return x * y },
		func(x, y float64) float64 { return y }, func(x, y float64) float64 { return x })
}

// stride says where element (row, column) of a broadcast result sits in an operand: a
// whole tensor steps by its width along rows, a 1xc row stays on row 0, a 1x1 stays put.
type stride struct {
	row    int
	column int
}

func (s stride) at(row, column int) int { return row*s.row + column*s.column }

type layout struct {
	shape Shape
	left  stride
	right stride
}

func broadcast(operation string, left, right Shape) (layout, error) {
	whole := func(shape Shape) stride { return stride{row: shape.Cols, column: 1} }
	stay := stride{}
	row := stride{column: 1}
	switch {
	case left == right:
		return layout{shape: left, left: whole(left), right: whole(right)}, nil
	case right == Shape{Rows: 1, Cols: 1}:
		return layout{shape: left, left: whole(left), right: stay}, nil
	case left == Shape{Rows: 1, Cols: 1}:
		return layout{shape: right, left: stay, right: whole(right)}, nil
	case right.Rows == 1 && right.Cols == left.Cols:
		return layout{shape: left, left: whole(left), right: row}, nil
	case left.Rows == 1 && left.Cols == right.Cols:
		return layout{shape: right, left: row, right: whole(right)}, nil
	}
	return layout{}, &ShapeError{Operation: operation, Left: left, Right: right}
}

// elementwise applies apply to every pair of elements; localLeft and localRight are the
// derivatives of apply with respect to each argument, used by the backward pass.
func (t *Tensor) elementwise(operation string, other *Tensor, apply, localLeft, localRight func(x, y float64) float64) (*Tensor, error) {
	plan, err := broadcast(operation, t.shape(), other.shape())
	if err != nil {
		return nil, err
	}
	data := make([]float64, plan.shape.Rows*plan.shape.Cols)
	for row := 0; row < plan.shape.Rows; row++ {
		for column := 0; column < plan.shape.Cols; column++ {
			data[row*plan.shape.Cols+column] = apply(t.data[plan.left.at(row, column)], other.data[plan.right.at(row, column)])
		}
	}
	if slices.ContainsFunc(data, notFinite) {
		return nil, ErrOverflow
	}
	result := newLeaf(plan.shape.Rows, plan.shape.Cols, data)
	result.parents = []*Tensor{t, other}
	result.propagate = func() {
		for row := 0; row < plan.shape.Rows; row++ {
			for column := 0; column < plan.shape.Cols; column++ {
				gradient := result.grad[row*plan.shape.Cols+column]
				leftIndex, rightIndex := plan.left.at(row, column), plan.right.at(row, column)
				// += also sums the shares of an operand that was applied to many elements.
				t.grad[leftIndex] += localLeft(t.data[leftIndex], other.data[rightIndex]) * gradient
				other.grad[rightIndex] += localRight(t.data[leftIndex], other.data[rightIndex]) * gradient
			}
		}
	}
	return result, nil
}

// MatMul returns the matrix product: an m x k tensor times a k x n tensor is m x n. The
// columns of t must equal the rows of other (a *ShapeError), and the result must fit in
// MaxTensorElements (ErrTooLarge), which is checked before it is allocated.
func (t *Tensor) MatMul(other *Tensor) (*Tensor, error) {
	if t.cols != other.rows {
		return nil, &ShapeError{Operation: "matmul", Left: t.shape(), Right: other.shape()}
	}
	if err := checkShape(t.rows, other.cols); err != nil {
		return nil, err
	}
	data := make([]float64, t.rows*other.cols)
	// Row, inner, column order: the inner loop walks both operands through memory in order.
	for row := 0; row < t.rows; row++ {
		for inner := 0; inner < t.cols; inner++ {
			factor := t.data[row*t.cols+inner]
			for column := 0; column < other.cols; column++ {
				data[row*other.cols+column] += factor * other.data[inner*other.cols+column]
			}
		}
	}
	if slices.ContainsFunc(data, notFinite) {
		return nil, ErrOverflow
	}
	result := newLeaf(t.rows, other.cols, data)
	result.parents = []*Tensor{t, other}
	// The local derivative of a product is too large to store as numbers (ADR-043), so the
	// closure works it out from the finished operands: t.grad += result.grad @ other^T and
	// other.grad += t^T @ result.grad, without building the transposes.
	result.propagate = func() {
		for row := 0; row < t.rows; row++ {
			for column := 0; column < other.cols; column++ {
				gradient := result.grad[row*other.cols+column]
				for inner := 0; inner < t.cols; inner++ {
					t.grad[row*t.cols+inner] += gradient * other.data[inner*other.cols+column]
					other.grad[inner*other.cols+column] += gradient * t.data[row*t.cols+inner]
				}
			}
		}
	}
	return result, nil
}

// Tanh returns the hyperbolic tangent of every number. It cannot overflow, so it has no error.
func (t *Tensor) Tanh() *Tensor {
	return t.mapElements(math.Tanh, func(_, output float64) float64 { return 1 - output*output })
}

// ReLU returns each number if it is positive and 0 otherwise. At 0 the derivative is taken to be 0.
func (t *Tensor) ReLU() *Tensor {
	return t.mapElements(
		func(x float64) float64 { return max(x, 0) },
		func(input, _ float64) float64 {
			if input > 0 {
				return 1
			}
			return 0
		})
}

// mapElements applies apply to every number; slope is the derivative of apply, given the
// input and the output it produced.
func (t *Tensor) mapElements(apply func(float64) float64, slope func(input, output float64) float64) *Tensor {
	data := make([]float64, len(t.data))
	for index, number := range t.data {
		data[index] = apply(number)
	}
	result := newLeaf(t.rows, t.cols, data)
	result.parents = []*Tensor{t}
	result.propagate = func() {
		for index := range t.grad {
			t.grad[index] += slope(t.data[index], result.data[index]) * result.grad[index]
		}
	}
	return result
}

// Sum returns a 1x1 tensor holding the sum of every number, or ErrOverflow.
func (t *Tensor) Sum() (*Tensor, error) {
	return t.reduce(1)
}

// Mean returns a 1x1 tensor holding the average of the numbers. The sum is taken first,
// so a sum that leaves the float range is ErrOverflow even if the average would not.
func (t *Tensor) Mean() (*Tensor, error) {
	return t.reduce(float64(len(t.data)))
}

func (t *Tensor) reduce(divisor float64) (*Tensor, error) {
	var total float64
	for _, number := range t.data {
		total += number
	}
	if notFinite(total) {
		return nil, ErrOverflow
	}
	result := newLeaf(1, 1, []float64{total / divisor})
	result.parents = []*Tensor{t}
	result.propagate = func() {
		for index := range t.grad {
			t.grad[index] += result.grad[0] / divisor
		}
	}
	return result, nil
}

// Backward needs t to be 1x1 (a *ShapeError otherwise). It sets the gradient of every tensor t was made from to the derivative of t with
// respect to it. A tensor used twice receives both shares. Gradients are reset first, so
// calling it again gives the same answer. It returns ErrOverflow if any gradient is not
// finite.
func (t *Tensor) Backward() error {
	if t.shape() != (Shape{Rows: 1, Cols: 1}) {
		return &ShapeError{Operation: "backward", Left: t.shape()}
	}
	order := topologicalOrder(t, func(node *Tensor) []*Tensor { return node.parents })
	for _, node := range order {
		clear(node.grad)
	}
	t.grad[0] = 1
	for _, node := range slices.Backward(order) {
		if node.propagate != nil {
			node.propagate()
		}
	}
	for _, node := range order {
		if slices.ContainsFunc(node.grad, notFinite) {
			return ErrOverflow
		}
	}
	return nil
}

// randnStream is the second word of the generator's seed. It is fixed so that a seed alone
// decides the numbers.
const randnStream = 0x9E3779B97F4A7C15

// Randn returns a rows x cols tensor of standard normal numbers. It is a pure function of
// its arguments: the generator is PCG, whose stream the library guarantees, seeded from seed,
// and the Box-Muller formula below is written here, not taken from the library's NormFloat64,
// whose tables the library may change. The shape errors are those of NewTensor.
func Randn(rows, cols int, seed uint64) (*Tensor, error) {
	if err := checkShape(rows, cols); err != nil {
		return nil, err
	}
	generator := rand.New(rand.NewPCG(seed, randnStream))
	data := make([]float64, rows*cols)
	for index := 0; index < len(data); index += 2 {
		radius := math.Sqrt(-2 * math.Log(1-generator.Float64()))
		angle := 2 * math.Pi * generator.Float64()
		data[index] = radius * math.Cos(angle)
		if index+1 < len(data) {
			data[index+1] = radius * math.Sin(angle)
		}
	}
	return newLeaf(rows, cols, data), nil
}
