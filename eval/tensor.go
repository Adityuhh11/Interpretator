package eval

import (
	"errors"
	"fmt"
	"math"

	"github.com/Adityuhh11/Interpretator/autograd"
	"github.com/Adityuhh11/Interpretator/token"
)

// maxPrintedTensorNumbers is how many numbers print shows before it shows only the shape.
const maxPrintedTensorNumbers = 64

func newTensorNative() *NativeFunction {
	return NewNativeFunction(1, func(arguments []any) (any, error) {
		const wrongArgument = "Argument to tensor() must be a list of lists of numbers."
		rows, isList := arguments[0].(*List)
		if !isList {
			return nil, &nativeFailure{message: wrongArgument}
		}
		var data []float64
		columns := -1
		for _, element := range rows.elements {
			row, isRow := element.(*List)
			if !isRow {
				return nil, &nativeFailure{message: wrongArgument}
			}
			numbers, areNumbers := numbersOf(row)
			if !areNumbers {
				return nil, &nativeFailure{message: wrongArgument}
			}
			if columns >= 0 && len(numbers) != columns {
				return nil, &nativeFailure{message: "Rows of a tensor must all have the same length."}
			}
			columns = len(numbers)
			data = append(data, numbers...)
		}
		return makeTensor(len(rows.elements), max(columns, 0), data)
	})
}

func newColumnNative() *NativeFunction {
	return NewNativeFunction(1, func(arguments []any) (any, error) {
		list, isList := arguments[0].(*List)
		if !isList {
			return nil, &nativeFailure{message: "Argument to column() must be a list of numbers."}
		}
		numbers, areNumbers := numbersOf(list)
		if !areNumbers {
			return nil, &nativeFailure{message: "Argument to column() must be a list of numbers."}
		}
		return makeTensor(len(numbers), 1, numbers)
	})
}

func numbersOf(list *List) ([]float64, bool) {
	numbers := make([]float64, len(list.elements))
	for position, element := range list.elements {
		number, isNumber := element.(float64)
		if !isNumber {
			return nil, false
		}
		numbers[position] = number
	}
	return numbers, true
}

func makeTensor(rows, columns int, data []float64) (any, error) {
	tensor, err := autograd.NewTensor(rows, columns, data)
	if err != nil {
		return nil, &nativeFailure{message: tensorMessage(err)}
	}
	return tensor, nil
}

func tensorMessage(err error) string {
	switch {
	case errors.Is(err, autograd.ErrInvalidShape):
		return "A tensor needs at least one row and one column."
	case errors.Is(err, autograd.ErrTooLarge):
		return fmt.Sprintf("A tensor can hold at most %d numbers.", autograd.MaxTensorElements)
	default:
		return "Number overflow."
	}
}

// tensorProperty is the whole surface of a tensor.
func tensorProperty(tensor *autograd.Tensor, name token.Token) (any, error) {
	switch name.Lexeme {
	case "rows":
		return float64(tensor.Rows()), nil
	case "cols":
		return float64(tensor.Cols()), nil
	case "get":
		return NewNativeFunction(2, func(arguments []any) (any, error) { return tensorElement(tensor, arguments[0], arguments[1]) }), nil
	case "toList":
		return NewNativeFunction(0, func([]any) (any, error) { return tensorRows(tensor), nil }), nil
	default:
		return nil, undefinedProperty(name)
	}
}

func tensorElement(tensor *autograd.Tensor, rowArgument, columnArgument any) (any, error) {
	row, rowIsNumber := rowArgument.(float64)
	column, columnIsNumber := columnArgument.(float64)
	if !rowIsNumber || !columnIsNumber || row != math.Trunc(row) || column != math.Trunc(column) {
		return nil, &nativeFailure{message: "Row and column must be whole numbers."}
	}
	if row < 0 || row >= float64(tensor.Rows()) {
		return nil, &nativeFailure{message: fmt.Sprintf("Row %s is out of range for a tensor with %d rows.", Stringify(row), tensor.Rows())}
	}
	if column < 0 || column >= float64(tensor.Cols()) {
		return nil, &nativeFailure{message: fmt.Sprintf("Column %s is out of range for a tensor with %d columns.", Stringify(column), tensor.Cols())}
	}
	return tensor.Data()[int(row)*tensor.Cols()+int(column)], nil
}

func tensorRows(tensor *autograd.Tensor) *List {
	data := tensor.Data()
	rows := make([]any, tensor.Rows())
	for row := range rows {
		numbers := make([]any, tensor.Cols())
		for column := range numbers {
			numbers[column] = data[row*tensor.Cols()+column]
		}
		rows[row] = newList(numbers)
	}
	return newList(rows)
}

// stringifyTensor prints the shape and, for a small tensor, the numbers.
func stringifyTensor(tensor *autograd.Tensor) string {
	heading := fmt.Sprintf("tensor(%dx%d)", tensor.Rows(), tensor.Cols())
	if len(tensor.Data()) > maxPrintedTensorNumbers {
		return heading
	}
	return heading + " " + tensorRows(tensor).String()
}
