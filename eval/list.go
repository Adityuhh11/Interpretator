package eval

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

// maxRangeLength exists because range(n) allocates n elements before the program can react.
const maxRangeLength = 1_000_000

// List is an immutable Lox list: nothing writes to elements after newList returns,
// so two names for one list can never disagree and == can compare by elements (ADR-042).
type List struct {
	elements []any
}

func newList(elements []any) *List {
	return &List{elements: elements}
}

func (l *List) String() string {
	parts := make([]string, 0, len(l.elements))
	for _, element := range l.elements {
		parts = append(parts, Stringify(element))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// valuesEqual is == for Lox values: lists by their elements, everything else by Go's ==
// (numbers, strings, booleans and nil by value; functions and instances by identity).
// A list cannot hold itself, because it cannot change after it is made, so this ends.
func valuesEqual(left, right any) bool {
	leftList, leftIsList := left.(*List)
	rightList, rightIsList := right.(*List)
	if leftIsList || rightIsList {
		return leftIsList && rightIsList && slices.EqualFunc(leftList.elements, rightList.elements, valuesEqual)
	}
	return left == right
}

func (i *Interpreter) evaluateListLiteral(node *ast.ListLiteral) (any, error) {
	elements, err := i.evaluateExpressions(node.Elements)
	if err != nil {
		return nil, err
	}
	return newList(elements), nil
}

func (i *Interpreter) evaluateIndex(node *ast.Index) (any, error) {
	object, err := i.Evaluate(node.Object)
	if err != nil {
		return nil, err
	}
	subscript, err := i.Evaluate(node.Index)
	if err != nil {
		return nil, err
	}
	list, isList := object.(*List)
	if !isList {
		return nil, &RuntimeError{Token: node.Bracket, Message: "Only lists can be indexed."}
	}
	position, isNumber := subscript.(float64)
	if !isNumber || position != math.Trunc(position) {
		return nil, &RuntimeError{Token: node.Bracket, Message: "Index must be an integer."}
	}
	if position < 0 || position >= float64(len(list.elements)) {
		return nil, &RuntimeError{
			Token:   node.Bracket,
			Message: fmt.Sprintf("Index %s is out of range for a list of length %d.", Stringify(position), len(list.elements)),
		}
	}
	return list.elements[int(position)], nil
}

func newLenNative() *NativeFunction {
	return NewNativeFunction(1, func(arguments []any) (any, error) {
		list, isList := arguments[0].(*List)
		if !isList {
			return nil, &nativeFailure{message: "Argument to len() must be a list."}
		}
		return float64(len(list.elements)), nil
	})
}

func newRangeNative() *NativeFunction {
	return NewNativeFunction(1, func(arguments []any) (any, error) {
		count, isNumber := arguments[0].(float64)
		if !isNumber || count < 0 || count != math.Trunc(count) {
			return nil, &nativeFailure{message: "Argument to range() must be a non-negative integer."}
		}
		if count > maxRangeLength {
			return nil, &nativeFailure{message: fmt.Sprintf("Argument to range() must be at most %d.", maxRangeLength)}
		}
		elements := make([]any, int(count))
		for position := range elements {
			elements[position] = float64(position)
		}
		return newList(elements), nil
	})
}

// listProperty is the whole surface of a list. Every method gives back a new list.
func listProperty(list *List, name token.Token) (any, error) {
	switch name.Lexeme {
	case "append":
		return NewNativeFunction(1, func(arguments []any) (any, error) {
			return newList(append(slices.Clone(list.elements), arguments[0])), nil
		}), nil
	case "concat":
		return NewNativeFunction(1, func(arguments []any) (any, error) {
			other, isList := arguments[0].(*List)
			if !isList {
				return nil, &nativeFailure{message: "Argument to concat() must be a list."}
			}
			return newList(slices.Concat(list.elements, other.elements)), nil
		}), nil
	default:
		return nil, undefinedProperty(name)
	}
}
