package eval

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/Adityuhh11/Interpretator/ast"
)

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
