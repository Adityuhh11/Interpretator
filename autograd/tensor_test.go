package autograd_test

import (
	"errors"
	"math"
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
