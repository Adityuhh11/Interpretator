package eval

import (
	"errors"

	"github.com/Adityuhh11/Interpretator/autograd"
	"github.com/Adityuhh11/Interpretator/token"
)

func newValueNative() *NativeFunction {
	return NewNativeFunction(1, func(arguments []any) (any, error) {
		number, isNumber := arguments[0].(float64)
		if !isNumber {
			return nil, &nativeFailure{message: "Argument to value() must be a number."}
		}
		return autograd.New(number), nil
	})
}

// differentiableBinary handles + - * / when one operand is a differentiable value and
// the other is a value or a number. handled is false for anything else, so the
// ordinary rules and their error messages apply.
func differentiableBinary(operator token.Token, left, right any) (result any, handled bool, err error) {
	operation := differentiableOperation(operator.Type)
	leftValue, rightValue, isDifferentiable := differentiableOperands(left, right)
	if operation == nil || !isDifferentiable {
		return nil, false, nil
	}
	value, err := operation(leftValue, rightValue)
	if err != nil {
		return nil, true, &RuntimeError{Token: operator, Message: differentiableMessage(err)}
	}
	return value, true, nil
}

func differentiableOperation(operator token.Type) func(a, b *autograd.Value) (*autograd.Value, error) {
	switch operator {
	case token.Plus:
		return autograd.Add
	case token.Minus:
		return autograd.Sub
	case token.Star:
		return autograd.Mul
	case token.Slash:
		return autograd.Div
	default:
		return nil
	}
}

// differentiableOperands promotes a plain number to a value, but only next to a value:
// two plain numbers are not this file's business.
func differentiableOperands(left, right any) (*autograd.Value, *autograd.Value, bool) {
	leftValue, leftIsValue := promote(left)
	rightValue, rightIsValue := promote(right)
	_, leftIsDifferentiable := left.(*autograd.Value)
	_, rightIsDifferentiable := right.(*autograd.Value)
	isPair := leftIsValue && rightIsValue && (leftIsDifferentiable || rightIsDifferentiable)
	return leftValue, rightValue, isPair
}

func promote(operand any) (*autograd.Value, bool) {
	switch typed := operand.(type) {
	case *autograd.Value:
		return typed, true
	case float64:
		return autograd.New(typed), true
	default:
		return nil, false
	}
}

func differentiableMessage(err error) string {
	if errors.Is(err, autograd.ErrDivisionByZero) {
		return "Division by zero."
	}
	return "Number overflow."
}

// valueProperty is the whole surface of a value: two read-only numbers and one method.
func valueProperty(value *autograd.Value, name token.Token) (any, error) {
	switch name.Lexeme {
	case "data":
		return value.Data(), nil
	case "grad":
		return value.Grad(), nil
	case "backward":
		return NewNativeFunction(0, func([]any) (any, error) {
			if err := value.Backward(); err != nil {
				return nil, &nativeFailure{message: differentiableMessage(err)}
			}
			return nil, nil
		}), nil
	default:
		return nil, undefinedProperty(name)
	}
}

// newValueFunction is a native that applies one function to a differentiable value and
// another to a tensor (ADR-043).
func newValueFunction(name string, applyToValue func(*autograd.Value) *autograd.Value, applyToTensor func(*autograd.Tensor) *autograd.Tensor) *NativeFunction {
	return NewNativeFunction(1, func(arguments []any) (any, error) {
		switch typed := arguments[0].(type) {
		case *autograd.Value:
			return applyToValue(typed), nil
		case *autograd.Tensor:
			return applyToTensor(typed), nil
		default:
			return nil, &nativeFailure{message: "Argument to " + name + "() must be a value or a tensor."}
		}
	})
}
