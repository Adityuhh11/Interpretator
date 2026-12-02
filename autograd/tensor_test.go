package autograd_test

import (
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
