package autograd_test

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/Adityuhh11/Interpretator/autograd"
)

func TestNewTensorKeepsItsShapeAndNumbers(t *testing.T) {
	tests := []struct {
		name     string
		rows     int
		cols     int
		data     []float64
		wantRows int
		wantCols int
	}{
		{name: "given one number, then it is a 1x1 tensor", rows: 1, cols: 1, data: []float64{7}, wantRows: 1, wantCols: 1},
		{name: "given a row, then it has one row", rows: 1, cols: 3, data: []float64{1, 2, 3}, wantRows: 1, wantCols: 3},
		{name: "given a column, then it has one column", rows: 3, cols: 1, data: []float64{1, 2, 3}, wantRows: 3, wantCols: 1},
		{name: "given a matrix, then the numbers stay in row-major order", rows: 2, cols: 3, data: []float64{1, 2, 3, 4, 5, 6}, wantRows: 2, wantCols: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tensor, err := autograd.NewTensor(tt.rows, tt.cols, tt.data)

			if err != nil {
				t.Fatalf("NewTensor() error: %v", err)
			}
			if tensor.Rows() != tt.wantRows || tensor.Cols() != tt.wantCols {
				t.Errorf("shape = %dx%d, want %dx%d", tensor.Rows(), tensor.Cols(), tt.wantRows, tt.wantCols)
			}
			if got := tensor.Data(); !slices.Equal(got, tt.data) {
				t.Errorf("Data() = %v, want %v", got, tt.data)
			}
		})
	}
}

func TestTensorNumbersCannotBeChangedFromOutside(t *testing.T) {
	t.Run("given the slice that built it is changed afterwards, then the tensor keeps the numbers it was given", func(t *testing.T) {
		data := []float64{1, 2}
		tensor, _ := autograd.NewTensor(1, 2, data)

		data[0] = 99

		if got := tensor.Data(); !slices.Equal(got, []float64{1, 2}) {
			t.Errorf("Data() = %v, want [1 2]", got)
		}
	})

	t.Run("given the slice from Data is changed, then the tensor is unchanged", func(t *testing.T) {
		tensor, _ := autograd.NewTensor(1, 2, []float64{1, 2})

		tensor.Data()[0] = 99

		if got := tensor.Data(); !slices.Equal(got, []float64{1, 2}) {
			t.Errorf("Data() = %v, want [1 2]", got)
		}
	})
}

func TestNewTensorRejectsWhatCannotBeATensor(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
		data []float64
		want error
	}{
		{name: "given zero rows, then the shape is invalid", rows: 0, cols: 1, data: nil, want: autograd.ErrInvalidShape},
		{name: "given zero columns, then the shape is invalid", rows: 1, cols: 0, data: nil, want: autograd.ErrInvalidShape},
		{name: "given a negative number of rows, then the shape is invalid", rows: -1, cols: 2, data: []float64{1, 2}, want: autograd.ErrInvalidShape},
		{name: "given too few numbers for the shape, then the shape is invalid", rows: 2, cols: 2, data: []float64{1, 2, 3}, want: autograd.ErrInvalidShape},
		{name: "given too many numbers for the shape, then the shape is invalid", rows: 1, cols: 2, data: []float64{1, 2, 3}, want: autograd.ErrInvalidShape},
		{name: "given one more number than the ceiling, then it is too large", rows: autograd.MaxTensorElements + 1, cols: 1, data: make([]float64, autograd.MaxTensorElements+1), want: autograd.ErrTooLarge},
		{name: "given a shape whose product overflows int, then it is too large and nothing is allocated", rows: 1 << 40, cols: 1 << 40, data: nil, want: autograd.ErrTooLarge},
		{name: "given NaN, then it overflows", rows: 1, cols: 2, data: []float64{1, math.NaN()}, want: autograd.ErrOverflow},
		{name: "given positive infinity, then it overflows", rows: 1, cols: 1, data: []float64{math.Inf(1)}, want: autograd.ErrOverflow},
		{name: "given negative infinity, then it overflows", rows: 1, cols: 1, data: []float64{math.Inf(-1)}, want: autograd.ErrOverflow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tensor, err := autograd.NewTensor(tt.rows, tt.cols, tt.data)

			if !errors.Is(err, tt.want) {
				t.Errorf("NewTensor() error = %v, want %v", err, tt.want)
			}
			if tensor != nil {
				t.Errorf("NewTensor() = %v, want nil with the error", tensor)
			}
		})
	}
}

func TestNewTensorAcceptsTheCeiling(t *testing.T) {
	tensor, err := autograd.NewTensor(autograd.MaxTensorElements, 1, make([]float64, autograd.MaxTensorElements))

	if err != nil || tensor.Rows() != autograd.MaxTensorElements {
		t.Errorf("NewTensor(ceiling, 1) = %v, %v, want a tensor", tensor, err)
	}
}

func TestNewTensorStartsWithAZeroGradient(t *testing.T) {
	tensor, _ := autograd.NewTensor(2, 2, []float64{1, 2, 3, 4})

	if got := tensor.Grad(); !slices.Equal(got, []float64{0, 0, 0, 0}) {
		t.Errorf("Grad() = %v, want four zeros", got)
	}
}

func TestGradIsACopy(t *testing.T) {
	tensor, _ := autograd.NewTensor(1, 2, []float64{1, 2})

	tensor.Grad()[0] = 99

	if got := tensor.Grad(); !slices.Equal(got, []float64{0, 0}) {
		t.Errorf("Grad() = %v, want [0 0]: the slice from Grad must not reach the tensor", got)
	}
}

func TestDetachGivesAFreshLeafWithTheSameNumbers(t *testing.T) {
	tensor, _ := autograd.NewTensor(2, 2, []float64{1, 2, 3, 4})

	detached := tensor.Detach()

	if detached == tensor {
		t.Error("Detach() returned the same tensor, want a new one")
	}
	if detached.Rows() != 2 || detached.Cols() != 2 || !slices.Equal(detached.Data(), []float64{1, 2, 3, 4}) {
		t.Errorf("Detach() = %dx%d %v, want 2x2 [1 2 3 4]", detached.Rows(), detached.Cols(), detached.Data())
	}
	if got := detached.Grad(); !slices.Equal(got, []float64{0, 0, 0, 0}) {
		t.Errorf("Detach().Grad() = %v, want four zeros", got)
	}
}

func tensorOf(t *testing.T, rows, cols int, data ...float64) *autograd.Tensor {
	t.Helper()
	tensor, err := autograd.NewTensor(rows, cols, data)
	if err != nil {
		t.Fatalf("NewTensor(%d, %d, %v) error: %v", rows, cols, data, err)
	}
	return tensor
}

type elementwiseOperation struct {
	name  string
	apply func(a, b *autograd.Tensor) (*autograd.Tensor, error)
}

var elementwiseOperations = map[string]elementwiseOperation{
	"+": {name: "Add", apply: (*autograd.Tensor).Add},
	"-": {name: "Sub", apply: (*autograd.Tensor).Sub},
	"*": {name: "Mul", apply: (*autograd.Tensor).Mul},
}

func TestElementwiseOperationsOnTheSameShape(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		left      *autograd.Tensor
		right     *autograd.Tensor
		want      []float64
	}{
		{name: "given two rows, then Add adds element by element", operation: "+", left: tensorOf(t, 1, 3, 1, 2, 3), right: tensorOf(t, 1, 3, 10, 20, 30), want: []float64{11, 22, 33}},
		{name: "given two matrices, then Sub subtracts element by element", operation: "-", left: tensorOf(t, 2, 2, 5, 6, 7, 8), right: tensorOf(t, 2, 2, 1, 2, 3, 4), want: []float64{4, 4, 4, 4}},
		{name: "given two columns, then Mul multiplies element by element, not as a matrix product", operation: "*", left: tensorOf(t, 3, 1, 1, 2, 3), right: tensorOf(t, 3, 1, 4, 5, 6), want: []float64{4, 10, 18}},
		{name: "given two scalars, then Add adds them", operation: "+", left: tensorOf(t, 1, 1, 2), right: tensorOf(t, 1, 1, 3), want: []float64{5}},
		{name: "given the operands in the other order, then Sub keeps left minus right", operation: "-", left: tensorOf(t, 1, 2, 1, 1), right: tensorOf(t, 1, 2, 5, 0), want: []float64{-4, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := elementwiseOperations[tt.operation].apply(tt.left, tt.right)

			if err != nil {
				t.Fatalf("%s() error: %v", elementwiseOperations[tt.operation].name, err)
			}
			if result.Rows() != tt.left.Rows() || result.Cols() != tt.left.Cols() {
				t.Errorf("shape = %dx%d, want %dx%d", result.Rows(), result.Cols(), tt.left.Rows(), tt.left.Cols())
			}
			if got := result.Data(); !slices.Equal(got, tt.want) {
				t.Errorf("Data() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestElementwiseOperationsLeaveTheirOperandsAlone(t *testing.T) {
	left := tensorOf(t, 1, 2, 1, 2)
	right := tensorOf(t, 1, 2, 3, 4)

	if _, err := left.Mul(right); err != nil {
		t.Fatalf("Mul() error: %v", err)
	}

	if !slices.Equal(left.Data(), []float64{1, 2}) || !slices.Equal(right.Data(), []float64{3, 4}) {
		t.Errorf("operands changed to %v and %v, want [1 2] and [3 4]", left.Data(), right.Data())
	}
}

func TestElementwiseOperationsBroadcast(t *testing.T) {
	matrix := tensorOf(t, 2, 3, 1, 2, 3, 4, 5, 6)
	tests := []struct {
		name      string
		operation string
		left      *autograd.Tensor
		right     *autograd.Tensor
		wantShape autograd.Shape
		want      []float64
	}{
		{name: "given a 1x1 on the right, then it is applied to every element", operation: "+", left: matrix, right: tensorOf(t, 1, 1, 10), wantShape: autograd.Shape{Rows: 2, Cols: 3}, want: []float64{11, 12, 13, 14, 15, 16}},
		{name: "given a 1x1 on the left, then Sub keeps it as the left operand", operation: "-", left: tensorOf(t, 1, 1, 10), right: matrix, wantShape: autograd.Shape{Rows: 2, Cols: 3}, want: []float64{9, 8, 7, 6, 5, 4}},
		{name: "given a 1x1 and a row, then the result is a row", operation: "*", left: tensorOf(t, 1, 1, 2), right: tensorOf(t, 1, 3, 1, 2, 3), wantShape: autograd.Shape{Rows: 1, Cols: 3}, want: []float64{2, 4, 6}},
		{name: "given a 1xc row on the right, then it is applied to every row", operation: "+", left: matrix, right: tensorOf(t, 1, 3, 10, 20, 30), wantShape: autograd.Shape{Rows: 2, Cols: 3}, want: []float64{11, 22, 33, 14, 25, 36}},
		{name: "given a 1xc row on the left, then Sub keeps it as the left operand", operation: "-", left: tensorOf(t, 1, 3, 10, 20, 30), right: matrix, wantShape: autograd.Shape{Rows: 2, Cols: 3}, want: []float64{9, 18, 27, 6, 15, 24}},
		{name: "given a 1xc row on the right, then Mul scales each column", operation: "*", left: matrix, right: tensorOf(t, 1, 3, 1, 10, 100), wantShape: autograd.Shape{Rows: 2, Cols: 3}, want: []float64{1, 20, 300, 4, 50, 600}},
		{name: "given a column and a 1x1, then the result is a column", operation: "+", left: tensorOf(t, 3, 1, 1, 2, 3), right: tensorOf(t, 1, 1, 1), wantShape: autograd.Shape{Rows: 3, Cols: 1}, want: []float64{2, 3, 4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := elementwiseOperations[tt.operation].apply(tt.left, tt.right)

			if err != nil {
				t.Fatalf("%s() error: %v", elementwiseOperations[tt.operation].name, err)
			}
			if got := (autograd.Shape{Rows: result.Rows(), Cols: result.Cols()}); got != tt.wantShape {
				t.Errorf("shape = %v, want %v", got, tt.wantShape)
			}
			if got := result.Data(); !slices.Equal(got, tt.want) {
				t.Errorf("Data() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestElementwiseOperationsRejectShapesThatDoNotMatch(t *testing.T) {
	tests := []struct {
		name          string
		operation     string
		left          *autograd.Tensor
		right         *autograd.Tensor
		wantOperation string
		wantMessage   string
	}{
		{name: "given 3x2 and 2x3, then Add reports both shapes", operation: "+", left: tensorOf(t, 3, 2, 1, 2, 3, 4, 5, 6), right: tensorOf(t, 2, 3, 1, 2, 3, 4, 5, 6), wantOperation: "add", wantMessage: "shapes 3x2 and 2x3 do not match"},
		{name: "given a column against a matrix, then Sub rejects it because only rows broadcast", operation: "-", left: tensorOf(t, 3, 1, 1, 2, 3), right: tensorOf(t, 3, 2, 1, 2, 3, 4, 5, 6), wantOperation: "subtract", wantMessage: "shapes 3x1 and 3x2 do not match"},
		{name: "given a row with the wrong number of columns, then Mul rejects it", operation: "*", left: tensorOf(t, 2, 2, 1, 2, 3, 4), right: tensorOf(t, 1, 3, 1, 2, 3), wantOperation: "multiply", wantMessage: "shapes 2x2 and 1x3 do not match"},
		{name: "given two rows of different lengths, then Add rejects them", operation: "+", left: tensorOf(t, 1, 2, 1, 2), right: tensorOf(t, 1, 3, 1, 2, 3), wantOperation: "add", wantMessage: "shapes 1x2 and 1x3 do not match"},
		{name: "given a row on the left and a column on the right, then Add rejects them", operation: "+", left: tensorOf(t, 1, 3, 1, 2, 3), right: tensorOf(t, 3, 1, 1, 2, 3), wantOperation: "add", wantMessage: "shapes 1x3 and 3x1 do not match"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := elementwiseOperations[tt.operation].apply(tt.left, tt.right)

			var shapeError *autograd.ShapeError
			if !errors.As(err, &shapeError) {
				t.Fatalf("error = %v, want a *ShapeError", err)
			}
			if shapeError.Operation != tt.wantOperation {
				t.Errorf("Operation = %q, want %q", shapeError.Operation, tt.wantOperation)
			}
			if shapeError.Error() != tt.wantMessage {
				t.Errorf("Error() = %q, want %q", shapeError.Error(), tt.wantMessage)
			}
			if result != nil {
				t.Errorf("result = %v, want nil with the error", result)
			}
		})
	}
}

func TestShapeString(t *testing.T) {
	if got := (autograd.Shape{Rows: 3, Cols: 2}).String(); got != "3x2" {
		t.Errorf("Shape{3, 2}.String() = %q, want 3x2", got)
	}
}

func TestElementwiseOperationsReportOverflow(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		left      *autograd.Tensor
		right     *autograd.Tensor
	}{
		{name: "given two huge numbers, then Mul overflows", operation: "*", left: tensorOf(t, 1, 2, 1, 1e200), right: tensorOf(t, 1, 2, 1, 1e200)},
		{name: "given two largest floats, then Add overflows", operation: "+", left: tensorOf(t, 1, 1, math.MaxFloat64), right: tensorOf(t, 1, 1, math.MaxFloat64)},
		{name: "given the most negative float minus a positive one, then Sub overflows", operation: "-", left: tensorOf(t, 1, 1, -math.MaxFloat64), right: tensorOf(t, 1, 1, math.MaxFloat64)},
		{name: "given one overflowing element among fine ones, then the whole result is an error", operation: "*", left: tensorOf(t, 2, 2, 1, 2, 3, 1e200), right: tensorOf(t, 1, 1, 1e200)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := elementwiseOperations[tt.operation].apply(tt.left, tt.right)

			if !errors.Is(err, autograd.ErrOverflow) {
				t.Errorf("error = %v, want ErrOverflow", err)
			}
			if result != nil {
				t.Errorf("result = %v, want nil with the error", result)
			}
		})
	}
}

func TestMatMulMultipliesMatrices(t *testing.T) {
	tests := []struct {
		name      string
		left      *autograd.Tensor
		right     *autograd.Tensor
		wantShape autograd.Shape
		want      []float64
	}{
		{name: "given 2x3 and 3x2, then the result is 2x2", left: tensorOf(t, 2, 3, 1, 2, 3, 4, 5, 6), right: tensorOf(t, 3, 2, 7, 8, 9, 10, 11, 12), wantShape: autograd.Shape{Rows: 2, Cols: 2}, want: []float64{58, 64, 139, 154}},
		{name: "given a row and a column, then the result is a 1x1 dot product", left: tensorOf(t, 1, 3, 1, 2, 3), right: tensorOf(t, 3, 1, 4, 5, 6), wantShape: autograd.Shape{Rows: 1, Cols: 1}, want: []float64{32}},
		{name: "given a column and a row, then the result is their 3x3 outer product", left: tensorOf(t, 3, 1, 1, 2, 3), right: tensorOf(t, 1, 3, 4, 5, 6), wantShape: autograd.Shape{Rows: 3, Cols: 3}, want: []float64{4, 5, 6, 8, 10, 12, 12, 15, 18}},
		{name: "given the identity on the right, then the left comes back", left: tensorOf(t, 2, 2, 1, 2, 3, 4), right: tensorOf(t, 2, 2, 1, 0, 0, 1), wantShape: autograd.Shape{Rows: 2, Cols: 2}, want: []float64{1, 2, 3, 4}},
		{name: "given 3x1 and 1x1, then the 1x1 scales the column because the inner dimension is 1", left: tensorOf(t, 3, 1, 1, 2, 3), right: tensorOf(t, 1, 1, 2), wantShape: autograd.Shape{Rows: 3, Cols: 1}, want: []float64{2, 4, 6}},
		{name: "given a 4x1 batch and a 1x2 weight row, then every row of the batch meets the weights", left: tensorOf(t, 4, 1, 1, 2, 3, 4), right: tensorOf(t, 1, 2, 10, -1), wantShape: autograd.Shape{Rows: 4, Cols: 2}, want: []float64{10, -1, 20, -2, 30, -3, 40, -4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.left.MatMul(tt.right)

			if err != nil {
				t.Fatalf("MatMul() error: %v", err)
			}
			if got := (autograd.Shape{Rows: result.Rows(), Cols: result.Cols()}); got != tt.wantShape {
				t.Errorf("shape = %v, want %v", got, tt.wantShape)
			}
			if got := result.Data(); !slices.Equal(got, tt.want) {
				t.Errorf("Data() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMatMulRejectsWhatCannotBeMultiplied(t *testing.T) {
	tests := []struct {
		name        string
		left        *autograd.Tensor
		right       *autograd.Tensor
		wantMessage string
	}{
		{name: "given 2x3 and 2x3, then the inner dimensions differ", left: tensorOf(t, 2, 3, 1, 2, 3, 4, 5, 6), right: tensorOf(t, 2, 3, 1, 2, 3, 4, 5, 6), wantMessage: "shapes 2x3 and 2x3 cannot be multiplied"},
		{name: "given a column and a column, then the inner dimensions differ", left: tensorOf(t, 3, 1, 1, 2, 3), right: tensorOf(t, 3, 1, 1, 2, 3), wantMessage: "shapes 3x1 and 3x1 cannot be multiplied"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.left.MatMul(tt.right)

			var shapeError *autograd.ShapeError
			if !errors.As(err, &shapeError) {
				t.Fatalf("error = %v, want a *ShapeError", err)
			}
			if shapeError.Operation != "matmul" {
				t.Errorf("Operation = %q, want matmul", shapeError.Operation)
			}
			if shapeError.Error() != tt.wantMessage {
				t.Errorf("Error() = %q, want %q", shapeError.Error(), tt.wantMessage)
			}
			if result != nil {
				t.Errorf("result = %v, want nil with the error", result)
			}
		})
	}
}

func TestMatMulChecksTheSizeOfTheResultBeforeAllocatingIt(t *testing.T) {
	column := tensorOf(t, 1000, 1, make([]float64, 1000)...)
	row := tensorOf(t, 1, 1001, make([]float64, 1001)...)

	result, err := column.MatMul(row)

	if !errors.Is(err, autograd.ErrTooLarge) {
		t.Errorf("MatMul() error = %v, want ErrTooLarge for a 1000x1001 result", err)
	}
	if result != nil {
		t.Errorf("result = %v, want nil with the error", result)
	}
}

func TestMatMulReportsOverflow(t *testing.T) {
	left := tensorOf(t, 1, 2, 1e200, 1e200)
	right := tensorOf(t, 2, 1, 1e200, 1e200)

	result, err := left.MatMul(right)

	if !errors.Is(err, autograd.ErrOverflow) {
		t.Errorf("MatMul() error = %v, want ErrOverflow", err)
	}
	if result != nil {
		t.Errorf("result = %v, want nil with the error", result)
	}
}

func TestTanhAndReLUApplyToEveryElement(t *testing.T) {
	input := tensorOf(t, 2, 3, -2, -0.5, 0, 0.5, 2, 1000)
	tests := []struct {
		name  string
		apply func(*autograd.Tensor) *autograd.Tensor
		want  []float64
	}{
		{name: "given a matrix, then Tanh applies the hyperbolic tangent to each number", apply: (*autograd.Tensor).Tanh, want: []float64{math.Tanh(-2), math.Tanh(-0.5), 0, math.Tanh(0.5), math.Tanh(2), 1}},
		{name: "given a matrix, then ReLU keeps positive numbers and turns the rest into 0", apply: (*autograd.Tensor).ReLU, want: []float64{0, 0, 0, 0.5, 2, 1000}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.apply(input)

			if result.Rows() != 2 || result.Cols() != 3 {
				t.Errorf("shape = %dx%d, want 2x3", result.Rows(), result.Cols())
			}
			if got := result.Data(); !slices.Equal(got, tt.want) {
				t.Errorf("Data() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSumAndMeanReduceToA1x1Tensor(t *testing.T) {
	tests := []struct {
		name   string
		apply  func(*autograd.Tensor) (*autograd.Tensor, error)
		tensor *autograd.Tensor
		want   float64
	}{
		{name: "given a matrix, then Sum adds every number", apply: (*autograd.Tensor).Sum, tensor: tensorOf(t, 2, 2, 1, 2, 3, 4), want: 10},
		{name: "given a column, then Sum adds it", apply: (*autograd.Tensor).Sum, tensor: tensorOf(t, 3, 1, 1, -2, 3), want: 2},
		{name: "given a 1x1, then Sum is that number", apply: (*autograd.Tensor).Sum, tensor: tensorOf(t, 1, 1, 7), want: 7},
		{name: "given a matrix, then Mean divides the sum by the number of elements", apply: (*autograd.Tensor).Mean, tensor: tensorOf(t, 2, 2, 1, 2, 3, 4), want: 2.5},
		{name: "given a row, then Mean is the average", apply: (*autograd.Tensor).Mean, tensor: tensorOf(t, 1, 4, 2, 4, 6, 8), want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.apply(tt.tensor)

			if err != nil {
				t.Fatalf("error: %v", err)
			}
			if result.Rows() != 1 || result.Cols() != 1 {
				t.Errorf("shape = %dx%d, want 1x1", result.Rows(), result.Cols())
			}
			if got := result.Data(); !slices.Equal(got, []float64{tt.want}) {
				t.Errorf("Data() = %v, want [%v]", got, tt.want)
			}
		})
	}
}

func TestSumAndMeanReportOverflow(t *testing.T) {
	huge := tensorOf(t, 1, 2, math.MaxFloat64, math.MaxFloat64)
	tests := []struct {
		name  string
		apply func(*autograd.Tensor) (*autograd.Tensor, error)
	}{
		{name: "given numbers whose sum leaves the float range, then Sum overflows", apply: (*autograd.Tensor).Sum},
		{name: "given numbers whose sum leaves the float range, then Mean overflows too because it adds first", apply: (*autograd.Tensor).Mean},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := tt.apply(huge)

			if !errors.Is(err, autograd.ErrOverflow) {
				t.Errorf("error = %v, want ErrOverflow", err)
			}
			if result != nil {
				t.Errorf("result = %v, want nil with the error", result)
			}
		})
	}
}

// tensorBuild builds the same graph from the leaves it is given, whatever shape comes out.
type tensorBuild func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor

// gradientCase says how to draw the shapes of the inputs for one trial, and what to build from them.
type gradientCase struct {
	name   string
	shapes func(draw *rand.Rand) []autograd.Shape
	build  tensorBuild
}

const gradientTrials = 20

func mustTensor(t *testing.T) func(*autograd.Tensor, error) *autograd.Tensor {
	return func(tensor *autograd.Tensor, err error) *autograd.Tensor {
		t.Helper()
		if err != nil {
			t.Fatalf("building the expression failed: %v", err)
		}
		return tensor
	}
}

// awayFromZero draws a number in [-1.3, -0.3] or [0.3, 1.3], so relu's kink at 0 is never
// within the finite-difference step.
func awayFromZero(draw *rand.Rand) float64 {
	number := 0.3 + draw.Float64()
	if draw.IntN(2) == 0 {
		return -number
	}
	return number
}

func drawData(draw *rand.Rand, count int) []float64 {
	data := make([]float64, count)
	for index := range data {
		data[index] = awayFromZero(draw)
	}
	return data
}

func leafTensors(t *testing.T, shapes []autograd.Shape, data [][]float64) []*autograd.Tensor {
	t.Helper()
	inputs := make([]*autograd.Tensor, len(shapes))
	for index, shape := range shapes {
		inputs[index] = tensorOf(t, shape.Rows, shape.Cols, data[index]...)
	}
	return inputs
}

// weightedLoss reduces a result of any shape to the 1x1 number sum(result * weights). The
// weights differ per element, so a gradient that is right in total but wrong in place (a
// transposed matrix product, a bias summed over the wrong axis) cannot hide.
func weightedLoss(t *testing.T, result *autograd.Tensor, weights []float64) *autograd.Tensor {
	t.Helper()
	weighted := mustTensor(t)(result.Mul(tensorOf(t, result.Rows(), result.Cols(), weights...)))
	return mustTensor(t)(weighted.Sum())
}

// checkGradients compares every analytic gradient with a central finite difference of the
// loss. The finite difference needs only forward values, so it shares no code with Backward.
func checkGradients(t *testing.T, tests []gradientCase) {
	t.Helper()
	for _, tt := range tests {
		for trial := 0; trial < gradientTrials; trial++ {
			t.Run(fmt.Sprintf("%s, trial %d", tt.name, trial), func(t *testing.T) {
				draw := rand.New(rand.NewPCG(uint64(trial), 2024))
				shapes := tt.shapes(draw)
				data := make([][]float64, len(shapes))
				for index, shape := range shapes {
					data[index] = drawData(draw, shape.Rows*shape.Cols)
				}
				resultShape := tt.build(t, leafTensors(t, shapes, data))
				weights := drawData(draw, resultShape.Rows()*resultShape.Cols())

				inputs := leafTensors(t, shapes, data)
				if err := weightedLoss(t, tt.build(t, inputs), weights).Backward(); err != nil {
					t.Fatalf("Backward() error: %v", err)
				}

				loss := func(point [][]float64) float64 {
					return weightedLoss(t, tt.build(t, leafTensors(t, shapes, point)), weights).Data()[0]
				}
				for index := range inputs {
					for element := range data[index] {
						above, below := cloneData(data), cloneData(data)
						above[index][element] += finiteDifferenceStep
						below[index][element] -= finiteDifferenceStep
						want := (loss(above) - loss(below)) / (2 * finiteDifferenceStep)
						if got := inputs[index].Grad()[element]; !closeTo(got, want) {
							t.Errorf("shapes %v: Grad() of input %d element %d = %v, finite difference says %v", shapes, index, element, got, want)
						}
					}
				}
			})
		}
	}
}

func cloneData(data [][]float64) [][]float64 {
	copied := make([][]float64, len(data))
	for index := range data {
		copied[index] = slices.Clone(data[index])
	}
	return copied
}

func sameShapeTwice(draw *rand.Rand) []autograd.Shape {
	shape := autograd.Shape{Rows: 1 + draw.IntN(5), Cols: 1 + draw.IntN(5)}
	return []autograd.Shape{shape, shape}
}

func apply(operation string) tensorBuild {
	return func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
		return mustTensor(t)(elementwiseOperations[operation].apply(inputs[0], inputs[1]))
	}
}

func TestBackwardSeedsTheResultWithOne(t *testing.T) {
	x := tensorOf(t, 1, 1, 3)
	square := mustTensor(t)(x.Mul(x))

	if err := square.Backward(); err != nil {
		t.Fatalf("Backward() error: %v", err)
	}

	if got := square.Grad(); !slices.Equal(got, []float64{1}) {
		t.Errorf("result Grad() = %v, want [1]", got)
	}
	if got := x.Grad(); !slices.Equal(got, []float64{6}) {
		t.Errorf("x.Grad() = %v, want [6] for d(x*x)/dx at 3", got)
	}
}

func TestBackwardOfElementwiseOperationsMatchesFiniteDifferences(t *testing.T) {
	checkGradients(t, []gradientCase{
		{name: "given a + b on the same shape", shapes: sameShapeTwice, build: apply("+")},
		{name: "given a - b on the same shape", shapes: sameShapeTwice, build: apply("-")},
		{name: "given a * b on the same shape", shapes: sameShapeTwice, build: apply("*")},
		{
			name:   "given a * a + a, which uses a three times",
			shapes: sameShapeTwice,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				square := mustTensor(t)(inputs[0].Mul(inputs[0]))
				return mustTensor(t)(square.Add(inputs[0]))
			},
		},
		{
			name:   "given (a - b) * (a + b), which shares both operands",
			shapes: sameShapeTwice,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				difference := mustTensor(t)(inputs[0].Sub(inputs[1]))
				sum := mustTensor(t)(inputs[0].Add(inputs[1]))
				return mustTensor(t)(difference.Mul(sum))
			},
		},
	})
}

func TestBackwardNeedsA1x1Result(t *testing.T) {
	tests := []struct {
		name        string
		tensor      *autograd.Tensor
		wantMessage string
	}{
		{name: "given a 3x2 tensor, then Backward reports its shape", tensor: tensorOf(t, 3, 2, 1, 2, 3, 4, 5, 6), wantMessage: "backward needs a 1x1 tensor, not 3x2"},
		{name: "given a row, then Backward rejects it", tensor: tensorOf(t, 1, 3, 1, 2, 3), wantMessage: "backward needs a 1x1 tensor, not 1x3"},
		{name: "given a column, then Backward rejects it", tensor: tensorOf(t, 3, 1, 1, 2, 3), wantMessage: "backward needs a 1x1 tensor, not 3x1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tensor.Backward()

			var shapeError *autograd.ShapeError
			if !errors.As(err, &shapeError) {
				t.Fatalf("Backward() error = %v, want a *ShapeError", err)
			}
			if shapeError.Operation != "backward" {
				t.Errorf("Operation = %q, want backward", shapeError.Operation)
			}
			if shapeError.Error() != tt.wantMessage {
				t.Errorf("Error() = %q, want %q", shapeError.Error(), tt.wantMessage)
			}
			if got := tt.tensor.Grad(); slices.ContainsFunc(got, func(number float64) bool { return number != 0 }) {
				t.Errorf("Grad() = %v after a refused Backward, want all zeros", got)
			}
		})
	}
}

func matrixShape(draw *rand.Rand) autograd.Shape {
	return autograd.Shape{Rows: 1 + draw.IntN(5), Cols: 1 + draw.IntN(5)}
}

func matrixAndScalar(draw *rand.Rand) []autograd.Shape {
	return []autograd.Shape{matrixShape(draw), {Rows: 1, Cols: 1}}
}

func scalarAndMatrix(draw *rand.Rand) []autograd.Shape {
	return []autograd.Shape{{Rows: 1, Cols: 1}, matrixShape(draw)}
}

func matrixAndRow(draw *rand.Rand) []autograd.Shape {
	shape := matrixShape(draw)
	return []autograd.Shape{shape, {Rows: 1, Cols: shape.Cols}}
}

func rowAndMatrix(draw *rand.Rand) []autograd.Shape {
	shape := matrixShape(draw)
	return []autograd.Shape{{Rows: 1, Cols: shape.Cols}, shape}
}

func scalarAndRow(draw *rand.Rand) []autograd.Shape {
	return []autograd.Shape{{Rows: 1, Cols: 1}, {Rows: 1, Cols: 1 + draw.IntN(5)}}
}

func TestBackwardThroughBroadcastingMatchesFiniteDifferences(t *testing.T) {
	var cases []gradientCase
	for _, operation := range []string{"+", "-", "*"} {
		cases = append(cases,
			gradientCase{name: "given a matrix " + operation + " a 1x1", shapes: matrixAndScalar, build: apply(operation)},
			gradientCase{name: "given a 1x1 " + operation + " a matrix", shapes: scalarAndMatrix, build: apply(operation)},
			gradientCase{name: "given a matrix " + operation + " a 1xc row", shapes: matrixAndRow, build: apply(operation)},
			gradientCase{name: "given a 1xc row " + operation + " a matrix", shapes: rowAndMatrix, build: apply(operation)},
			gradientCase{name: "given a 1x1 " + operation + " a row", shapes: scalarAndRow, build: apply(operation)},
		)
	}
	cases = append(cases, gradientCase{
		name:   "given a bias row used twice, once on each side of a product",
		shapes: matrixAndRow,
		build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
			shifted := mustTensor(t)(inputs[0].Add(inputs[1]))
			return mustTensor(t)(shifted.Mul(inputs[1]))
		},
	})

	checkGradients(t, cases)
}

func product(draw *rand.Rand) []autograd.Shape {
	rows, inner, columns := 1+draw.IntN(6), 1+draw.IntN(6), 1+draw.IntN(6)
	return []autograd.Shape{{Rows: rows, Cols: inner}, {Rows: inner, Cols: columns}}
}

func rowTimesColumn(draw *rand.Rand) []autograd.Shape {
	inner := 1 + draw.IntN(6)
	return []autograd.Shape{{Rows: 1, Cols: inner}, {Rows: inner, Cols: 1}}
}

func columnTimesRow(draw *rand.Rand) []autograd.Shape {
	return []autograd.Shape{{Rows: 1 + draw.IntN(6), Cols: 1}, {Rows: 1, Cols: 1 + draw.IntN(6)}}
}

func chainOfThree(draw *rand.Rand) []autograd.Shape {
	a, b, c, d := 1+draw.IntN(5), 1+draw.IntN(5), 1+draw.IntN(5), 1+draw.IntN(5)
	return []autograd.Shape{{Rows: a, Cols: b}, {Rows: b, Cols: c}, {Rows: c, Cols: d}}
}

func denseLayer(draw *rand.Rand) []autograd.Shape {
	batch, in, out := 1+draw.IntN(6), 1+draw.IntN(6), 1+draw.IntN(6)
	return []autograd.Shape{{Rows: batch, Cols: in}, {Rows: in, Cols: out}, {Rows: 1, Cols: out}}
}

func TestBackwardThroughMatMulMatchesFiniteDifferences(t *testing.T) {
	checkGradients(t, []gradientCase{
		{
			name:   "given an mxk times a kxn of random sizes, which are rarely square",
			shapes: product,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				return mustTensor(t)(inputs[0].MatMul(inputs[1]))
			},
		},
		{
			name:   "given a row times a column, whose result is a 1x1 dot product",
			shapes: rowTimesColumn,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				return mustTensor(t)(inputs[0].MatMul(inputs[1]))
			},
		},
		{
			name:   "given a column times a row, whose result is an outer product",
			shapes: columnTimesRow,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				return mustTensor(t)(inputs[0].MatMul(inputs[1]))
			},
		},
		{
			name:   "given a @ b @ c, which is read left to right",
			shapes: chainOfThree,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				ab := mustTensor(t)(inputs[0].MatMul(inputs[1]))
				return mustTensor(t)(ab.MatMul(inputs[2]))
			},
		},
		{
			name: "given a @ a for a square matrix, which uses the operand on both sides",
			shapes: func(draw *rand.Rand) []autograd.Shape {
				size := 1 + draw.IntN(5)
				return []autograd.Shape{{Rows: size, Cols: size}}
			},
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				return mustTensor(t)(inputs[0].MatMul(inputs[0]))
			},
		},
		{
			name:   "given x @ w + b, a dense layer with a bias row",
			shapes: denseLayer,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				product := mustTensor(t)(inputs[0].MatMul(inputs[1]))
				return mustTensor(t)(product.Add(inputs[2]))
			},
		},
	})
}

func twoLayers(draw *rand.Rand) []autograd.Shape {
	shapes := denseLayer(draw)
	return append(shapes, autograd.Shape{Rows: shapes[1].Cols, Cols: 1 + draw.IntN(4)})
}

func oneMatrix(draw *rand.Rand) []autograd.Shape {
	return []autograd.Shape{matrixShape(draw)}
}

func TestBackwardOfActivationsAndReductionsMatchesFiniteDifferences(t *testing.T) {
	checkGradients(t, []gradientCase{
		{
			name:   "given tanh(a)",
			shapes: oneMatrix,
			build:  func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor { return inputs[0].Tanh() },
		},
		{
			name:   "given relu(a) on numbers on both sides of zero",
			shapes: oneMatrix,
			build:  func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor { return inputs[0].ReLU() },
		},
		{
			name:   "given mean(a), which divides the gradient by the number of elements",
			shapes: oneMatrix,
			build:  func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor { return mustTensor(t)(inputs[0].Mean()) },
		},
		{
			name:   "given sum(a * a), a reduction of a product that uses a twice",
			shapes: oneMatrix,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				return mustTensor(t)(mustTensor(t)(inputs[0].Mul(inputs[0])).Sum())
			},
		},
		{
			name:   "given mean((a - b) * (a - b)), a mean squared error",
			shapes: sameShapeTwice,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				difference := mustTensor(t)(inputs[0].Sub(inputs[1]))
				return mustTensor(t)(mustTensor(t)(difference.Mul(difference)).Mean())
			},
		},
		{
			name:   "given tanh(x @ w + b), a dense layer with a bias row and an activation",
			shapes: denseLayer,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				product := mustTensor(t)(inputs[0].MatMul(inputs[1]))
				return mustTensor(t)(product.Add(inputs[2])).Tanh()
			},
		},
		{
			name:   "given relu(x @ w + b) @ v, two layers with a ReLU between them",
			shapes: twoLayers,
			build: func(t *testing.T, inputs []*autograd.Tensor) *autograd.Tensor {
				hidden := mustTensor(t)(mustTensor(t)(inputs[0].MatMul(inputs[1])).Add(inputs[2])).ReLU()
				return mustTensor(t)(hidden.MatMul(inputs[3]))
			},
		},
	})
}

func TestBackwardOfReLUAtZeroIsZero(t *testing.T) {
	input := tensorOf(t, 1, 3, -1, 0, 1)
	loss := mustTensor(t)(input.ReLU().Sum())

	if err := loss.Backward(); err != nil {
		t.Fatalf("Backward() error: %v", err)
	}

	if got := input.Grad(); !slices.Equal(got, []float64{0, 0, 1}) {
		t.Errorf("Grad() = %v, want [0 0 1]: the derivative of relu at 0 is taken to be 0", got)
	}
}

func TestTensorBackwardIsRepeatable(t *testing.T) {
	x := tensorOf(t, 1, 1, 3)
	square := mustTensor(t)(x.Mul(x))

	for call := 1; call <= 2; call++ {
		if err := square.Backward(); err != nil {
			t.Fatalf("Backward() call %d failed: %v", call, err)
		}
		if got := x.Grad(); !slices.Equal(got, []float64{6}) {
			t.Errorf("Grad() after call %d = %v, want [6] both times", call, got)
		}
	}
}

func TestTensorBackwardDoesNotAccumulateAcrossGraphs(t *testing.T) {
	x := tensorOf(t, 1, 1, 3)
	first := mustTensor(t)(x.Mul(x))
	second := mustTensor(t)(x.Mul(tensorOf(t, 1, 1, 5)))

	for _, result := range []*autograd.Tensor{first, second} {
		if err := result.Backward(); err != nil {
			t.Fatalf("Backward() failed: %v", err)
		}
	}

	if got := x.Grad(); !slices.Equal(got, []float64{5}) {
		t.Errorf("Grad() = %v, want [5], the gradient of the second result alone", got)
	}
}

func TestDetachCutsTheGradient(t *testing.T) {
	w := tensorOf(t, 1, 1, 3)
	doubled := mustTensor(t)(w.Mul(tensorOf(t, 1, 1, 2)))
	loss := mustTensor(t)(doubled.Detach().Mul(w))

	if err := loss.Backward(); err != nil {
		t.Fatalf("Backward() failed: %v", err)
	}

	if got := w.Grad(); !slices.Equal(got, []float64{6}) {
		t.Errorf("Grad() = %v, want [6]: only the direct path through w counts, not the one through the detached copy", got)
	}
}

func TestTensorBackwardHandlesALongChain(t *testing.T) {
	const length = 200_000
	x := tensorOf(t, 1, 1, 1)
	chain := x
	zero := tensorOf(t, 1, 1, 0)
	for range length {
		chain = mustTensor(t)(chain.Add(zero))
	}

	if err := chain.Backward(); err != nil {
		t.Fatalf("Backward() failed: %v", err)
	}

	if got := x.Grad(); !slices.Equal(got, []float64{1}) {
		t.Errorf("Grad() = %v, want [1]", got)
	}
}

func TestTensorBackwardReportsAGradientThatIsNotFinite(t *testing.T) {
	// The numbers along the way are finite (1e-200 * 1e200 is 1, then 1e200), but the
	// product of the two local derivatives, 1e200 * 1e200, is not.
	x := tensorOf(t, 1, 1, 1e-200)
	first := mustTensor(t)(x.Mul(tensorOf(t, 1, 1, 1e200)))
	second := mustTensor(t)(first.Mul(tensorOf(t, 1, 1, 1e200)))

	err := second.Backward()

	if !errors.Is(err, autograd.ErrOverflow) {
		t.Errorf("Backward() error = %v, want ErrOverflow", err)
	}
}

func TestRandnIsAFunctionOfItsArguments(t *testing.T) {
	first, err := autograd.Randn(3, 4, 7)
	if err != nil {
		t.Fatalf("Randn() error: %v", err)
	}
	again, _ := autograd.Randn(3, 4, 7)
	other, _ := autograd.Randn(3, 4, 8)

	if first.Rows() != 3 || first.Cols() != 4 || len(first.Data()) != 12 {
		t.Errorf("shape = %dx%d with %d numbers, want 3x4 with 12", first.Rows(), first.Cols(), len(first.Data()))
	}
	if !slices.Equal(first.Data(), again.Data()) {
		t.Errorf("the same seed gave %v and then %v, want identical numbers", first.Data(), again.Data())
	}
	if slices.Equal(first.Data(), other.Data()) {
		t.Errorf("seeds 7 and 8 gave the same numbers %v", first.Data())
	}
}

func TestRandnFillsAnOddNumberOfElements(t *testing.T) {
	tensor, err := autograd.Randn(3, 3, 1)

	if err != nil {
		t.Fatalf("Randn() error: %v", err)
	}
	for index, number := range tensor.Data() {
		if math.IsNaN(number) || math.IsInf(number, 0) || number == 0 {
			t.Errorf("element %d = %v, want a finite non-zero number", index, number)
		}
	}
}

func TestRandnIsStandardNormal(t *testing.T) {
	tensor, err := autograd.Randn(100, 100, 1)
	if err != nil {
		t.Fatalf("Randn() error: %v", err)
	}
	data := tensor.Data()
	var sum, squares float64
	for _, number := range data {
		sum += number
		squares += number * number
	}
	count := float64(len(data))
	mean := sum / count
	deviation := math.Sqrt(squares/count - mean*mean)

	// With 10,000 numbers the standard error of the mean is 0.01 and of the deviation about 0.007.
	if math.Abs(mean) > 0.05 {
		t.Errorf("mean = %v, want within 0.05 of 0", mean)
	}
	if math.Abs(deviation-1) > 0.05 {
		t.Errorf("standard deviation = %v, want within 0.05 of 1", deviation)
	}
}

func TestRandnRejectsWhatCannotBeATensor(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
		want error
	}{
		{name: "given zero rows, then the shape is invalid", rows: 0, cols: 3, want: autograd.ErrInvalidShape},
		{name: "given zero columns, then the shape is invalid", rows: 3, cols: 0, want: autograd.ErrInvalidShape},
		{name: "given more numbers than the ceiling, then it is too large", rows: 1001, cols: 1000, want: autograd.ErrTooLarge},
		{name: "given a shape whose product overflows int, then it is too large and nothing is allocated", rows: 1 << 40, cols: 1 << 40, want: autograd.ErrTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tensor, err := autograd.Randn(tt.rows, tt.cols, 1)

			if !errors.Is(err, tt.want) {
				t.Errorf("Randn() error = %v, want %v", err, tt.want)
			}
			if tensor != nil {
				t.Errorf("Randn() = %v, want nil with the error", tensor)
			}
		})
	}
}

// This pins the promise of ADR-043 that a seed gives the same numbers on every machine and
// every run. The expected numbers were recorded from this implementation, so the test
// detects a change; it does not prove the numbers are right.
func TestRandnPinsItsFirstNumbersForASeed(t *testing.T) {
	want := []float64{1.6407940891549908, -0.65639620740672411, 0.86337353133593442, -0.28489524113170894, 0.60323612090737455}

	tensor, err := autograd.Randn(1, 5, 42)

	if err != nil {
		t.Fatalf("Randn() error: %v", err)
	}
	for index, number := range tensor.Data() {
		if !closeTo(number, want[index]) {
			t.Errorf("element %d = %v, want %v", index, number, want[index])
		}
	}
}

// FuzzTensorBackward reads a byte string as a program that builds a graph from three
// small leaves: each triple of bytes is an operation and the two earlier tensors it uses.
// Whatever it builds, no operation panics, an operation fails only with a documented
// error, and Backward returns ErrOverflow or leaves every gradient finite.
func FuzzTensorBackward(f *testing.F) {
	f.Add(1.0, 0.5, []byte{0, 0, 1, 2, 3, 0, 5, 4, 4})
	f.Add(1e200, 1e200, []byte{2, 0, 1, 2, 3, 3, 6, 4, 4})
	f.Add(0.5, -0.25, []byte{3, 0, 1, 4, 3, 3, 7, 4, 4, 6, 5, 5})
	f.Add(1e-200, 1e200, []byte{2, 0, 1, 2, 3, 2})
	f.Add(2.0, 3.0, []byte{})

	f.Fuzz(func(t *testing.T, first, second float64, program []byte) {
		if math.IsNaN(first) || math.IsInf(first, 0) || math.IsNaN(second) || math.IsInf(second, 0) {
			t.Skip("autograd.NewTensor takes finite numbers; eval guarantees that")
		}
		nodes := []*autograd.Tensor{
			fuzzLeaf(t, 2, 3, first, second), fuzzLeaf(t, 3, 2, second, first), fuzzLeaf(t, 1, 3, first, first),
		}
		for step := 0; step+2 < len(program); step += 3 {
			left := nodes[int(program[step+1])%len(nodes)]
			right := nodes[int(program[step+2])%len(nodes)]
			next, err := fuzzOperation(program[step]%8, left, right)
			if err != nil {
				requireDocumentedError(t, err)
				continue
			}
			nodes = append(nodes, next)
		}

		loss, err := nodes[len(nodes)-1].Sum()
		if err != nil {
			requireDocumentedError(t, err)
			return
		}
		if err := loss.Backward(); err != nil {
			if !errors.Is(err, autograd.ErrOverflow) {
				t.Fatalf("Backward() = %v, want nil or ErrOverflow", err)
			}
			return
		}
		for index, node := range nodes {
			if slices.ContainsFunc(node.Grad(), func(number float64) bool { return math.IsNaN(number) || math.IsInf(number, 0) }) {
				t.Fatalf("node %d has gradient %v after a successful Backward", index, node.Grad())
			}
		}
	})
}

func fuzzLeaf(t *testing.T, rows, cols int, base, step float64) *autograd.Tensor {
	t.Helper()
	data := make([]float64, rows*cols)
	for index := range data {
		data[index] = base + float64(index)*step
	}
	tensor, err := autograd.NewTensor(rows, cols, data)
	if err != nil {
		t.Skip("the leaf numbers overflowed")
	}
	return tensor
}

func fuzzOperation(operation byte, left, right *autograd.Tensor) (*autograd.Tensor, error) {
	switch operation {
	case 0:
		return left.Add(right)
	case 1:
		return left.Sub(right)
	case 2:
		return left.Mul(right)
	case 3:
		return left.MatMul(right)
	case 4:
		return left.Tanh(), nil
	case 5:
		return left.ReLU(), nil
	case 6:
		return left.Sum()
	default:
		return left.Mean()
	}
}

func requireDocumentedError(t *testing.T, err error) {
	t.Helper()
	var shapeError *autograd.ShapeError
	if !errors.As(err, &shapeError) && !errors.Is(err, autograd.ErrOverflow) && !errors.Is(err, autograd.ErrTooLarge) {
		t.Fatalf("operation failed with %v, want a *ShapeError, ErrOverflow or ErrTooLarge", err)
	}
}

func TestGradTensorIsANewLeafHoldingTheGradient(t *testing.T) {
	x := tensorOf(t, 1, 2, 1, 2)
	loss := mustTensor(t)(mustTensor(t)(x.Mul(x)).Sum())
	if err := loss.Backward(); err != nil {
		t.Fatalf("Backward() failed: %v", err)
	}

	gradient := x.GradTensor()

	if gradient.Rows() != 1 || gradient.Cols() != 2 || !slices.Equal(gradient.Data(), []float64{2, 4}) {
		t.Errorf("GradTensor() = %dx%d %v, want 1x2 [2 4]", gradient.Rows(), gradient.Cols(), gradient.Data())
	}
	if gradient == x {
		t.Error("GradTensor() returned the tensor itself, want a new one")
	}
	if got := gradient.Grad(); !slices.Equal(got, []float64{0, 0}) {
		t.Errorf("the gradient tensor's own Grad() = %v, want zeros: it has no history", got)
	}
}

func TestGradTensorIsACopy(t *testing.T) {
	x := tensorOf(t, 1, 1, 3)
	square := mustTensor(t)(x.Mul(x))
	if err := square.Backward(); err != nil {
		t.Fatalf("Backward() failed: %v", err)
	}
	before := x.GradTensor()

	if err := mustTensor(t)(x.Mul(tensorOf(t, 1, 1, 5))).Backward(); err != nil {
		t.Fatalf("Backward() failed: %v", err)
	}

	if got := before.Data(); !slices.Equal(got, []float64{6}) {
		t.Errorf("an earlier GradTensor() changed to %v after another Backward, want [6]", got)
	}
}
