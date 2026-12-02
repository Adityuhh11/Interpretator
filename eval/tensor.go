package eval

import (
	"errors"
	"fmt"
	"math"

	"github.com/Adityuhh11/Interpretator/autograd"
	"github.com/Adityuhh11/Interpretator/token"
)

// maxSeed is 2^53, the largest whole number a float64 holds exactly, so that every
// seed a program can write is the seed the generator gets.
const maxSeed = 1 << 53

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
	case "grad":
		return tensor.GradTensor(), nil
	case "detach":
		return NewNativeFunction(0, func([]any) (any, error) { return tensor.Detach(), nil }), nil
	case "backward":
		return NewNativeFunction(0, func([]any) (any, error) { return nil, backward(tensor) }), nil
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

var (
	errMixedWithValue    = errors.New("tensors and values cannot be mixed")
	errNotTensorOrNumber = errors.New("operands must be tensors or numbers")
	errNotTensors        = errors.New("operands must be tensors")
)

// tensorBinary handles + - * when one operand is a tensor, and @ always. handled is false
// for anything else, so the ordinary rules and their error messages apply.
func tensorBinary(operator token.Token, left, right any) (result any, handled bool, err error) {
	operation := tensorOperation(operator.Type)
	_, leftIsTensor := left.(*autograd.Tensor)
	_, rightIsTensor := right.(*autograd.Tensor)
	if operation == nil || (operator.Type != token.At && !leftIsTensor && !rightIsTensor) {
		return nil, false, nil
	}
	tensor, err := operation(left, right)
	if err != nil {
		return nil, true, &RuntimeError{Token: operator, Message: tensorOperationMessage(err)}
	}
	return tensor, true, nil
}

func tensorOperation(operator token.Type) func(left, right any) (*autograd.Tensor, error) {
	switch operator {
	case token.Plus:
		return elementwiseOperation((*autograd.Tensor).Add)
	case token.Minus:
		return elementwiseOperation((*autograd.Tensor).Sub)
	case token.Star:
		return elementwiseOperation((*autograd.Tensor).Mul)
	case token.At:
		return matrixProduct
	default:
		return nil
	}
}

func elementwiseOperation(apply func(left, right *autograd.Tensor) (*autograd.Tensor, error)) func(left, right any) (*autograd.Tensor, error) {
	return func(left, right any) (*autograd.Tensor, error) {
		_, leftIsValue := left.(*autograd.Value)
		_, rightIsValue := right.(*autograd.Value)
		if leftIsValue || rightIsValue {
			return nil, errMixedWithValue
		}
		leftTensor, err := tensorOperand(left)
		if err != nil {
			return nil, err
		}
		rightTensor, err := tensorOperand(right)
		if err != nil {
			return nil, err
		}
		return apply(leftTensor, rightTensor)
	}
}

// tensorOperand turns a plain number into a 1x1 constant, next to a tensor.
func tensorOperand(operand any) (*autograd.Tensor, error) {
	switch typed := operand.(type) {
	case *autograd.Tensor:
		return typed, nil
	case float64:
		return autograd.NewTensor(1, 1, []float64{typed})
	default:
		return nil, errNotTensorOrNumber
	}
}

func matrixProduct(left, right any) (*autograd.Tensor, error) {
	leftTensor, leftIsTensor := left.(*autograd.Tensor)
	rightTensor, rightIsTensor := right.(*autograd.Tensor)
	if !leftIsTensor || !rightIsTensor {
		return nil, errNotTensors
	}
	return leftTensor.MatMul(rightTensor)
}

func tensorOperationMessage(err error) string {
	if shapeError, isShapeError := errors.AsType[*autograd.ShapeError](err); isShapeError {
		if shapeError.Operation == "matmul" {
			return fmt.Sprintf("Shapes %s and %s can't be multiplied.", shapeError.Left, shapeError.Right)
		}
		return fmt.Sprintf("Shapes %s and %s do not match.", shapeError.Left, shapeError.Right)
	}
	switch {
	case errors.Is(err, errMixedWithValue):
		return "Tensors and values can't be mixed."
	case errors.Is(err, errNotTensorOrNumber):
		return "Operands must be tensors or numbers."
	case errors.Is(err, errNotTensors):
		return "Operands must be tensors."
	default:
		return tensorMessage(err)
	}
}

func newTensorReduction(name string, reduce func(*autograd.Tensor) (*autograd.Tensor, error)) *NativeFunction {
	return NewNativeFunction(1, func(arguments []any) (any, error) {
		tensor, isTensor := arguments[0].(*autograd.Tensor)
		if !isTensor {
			return nil, &nativeFailure{message: "Argument to " + name + "() must be a tensor."}
		}
		reduced, err := reduce(tensor)
		if err != nil {
			return nil, &nativeFailure{message: tensorMessage(err)}
		}
		return reduced, nil
	})
}

func backward(tensor *autograd.Tensor) error {
	err := tensor.Backward()
	if shapeError, isShapeError := errors.AsType[*autograd.ShapeError](err); isShapeError {
		return &nativeFailure{message: fmt.Sprintf("backward() needs a 1x1 tensor, not %s.", shapeError.Left)}
	}
	if err != nil {
		return &nativeFailure{message: tensorMessage(err)}
	}
	return nil
}

func newLinspaceNative() *NativeFunction {
	return NewNativeFunction(3, func(arguments []any) (any, error) {
		low, lowIsNumber := arguments[0].(float64)
		high, highIsNumber := arguments[1].(float64)
		if !lowIsNumber || !highIsNumber {
			return nil, &nativeFailure{message: "The bounds of linspace() must be numbers."}
		}
		countNumber, isWhole := wholeNumber(arguments[2], 0, maxRangeLength)
		if !isWhole {
			return nil, &nativeFailure{message: fmt.Sprintf("The count of linspace() must be a whole number from 0 to %d.", maxRangeLength)}
		}
		count := int(countNumber)
		elements := make([]any, count)
		for position := range elements {
			// low*(1-f) + high*f is exactly low at f=0 and exactly high at f=1, which
			// low + (high-low)*f is not for bounds like 0.1 and 0.3.
			fraction := float64(position) / float64(max(count-1, 1))
			elements[position] = low*(1-fraction) + high*fraction
		}
		return newList(elements), nil
	})
}

func newRandnNative() *NativeFunction {
	return NewNativeFunction(3, func(arguments []any) (any, error) {
		rows, rowsAreWhole := wholeNumber(arguments[0], 1, math.MaxFloat64)
		columns, columnsAreWhole := wholeNumber(arguments[1], 1, math.MaxFloat64)
		if !rowsAreWhole || !columnsAreWhole {
			return nil, &nativeFailure{message: "The shape of randn() must be whole numbers of at least 1."}
		}
		seed, seedIsWhole := wholeNumber(arguments[2], 0, maxSeed)
		if !seedIsWhole {
			return nil, &nativeFailure{message: fmt.Sprintf("The seed of randn() must be a whole number from 0 to %d.", maxSeed)}
		}
		if rows > autograd.MaxTensorElements || columns > autograd.MaxTensorElements {
			// Checked before the conversion to int, which a huge float64 would overflow.
			return nil, &nativeFailure{message: tensorMessage(autograd.ErrTooLarge)}
		}
		tensor, err := autograd.Randn(int(rows), int(columns), uint64(seed))
		if err != nil {
			return nil, &nativeFailure{message: tensorMessage(err)}
		}
		return tensor, nil
	})
}

// wholeNumber reads a Lox number that must be a whole number from lowest to highest.
func wholeNumber(value any, lowest, highest float64) (float64, bool) {
	number, isNumber := value.(float64)
	return number, isNumber && number == math.Trunc(number) && number >= lowest && number <= highest
}
