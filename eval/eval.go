// Package eval walks the syntax tree and produces values.
package eval

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

// RuntimeError is a problem found while running a valid program, reported as a
// value instead of a panic.
type RuntimeError struct {
	Token   token.Token
	Message string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("%d:%d Runtime error at '%s': %s", e.Token.Line, e.Token.Column, e.Token.Lexeme, e.Message)
}

// Compile-time check that *RuntimeError is an error.
var _ error = (*RuntimeError)(nil)

// Evaluate walks expr and returns its Lox value: a float64, string, bool or nil.
// A nil value with a nil error is the Lox value nil; only the error says failure.
func Evaluate(expr ast.Expr) (any, error) {
	switch node := expr.(type) {
	case *ast.Literal:
		// The scanner already stored the Lox value in the node.
		return node.Value, nil
	case *ast.Grouping:
		// Forward both results so a runtime error from inside the parentheses
		// reaches the caller unchanged.
		return Evaluate(node.Expression)
	case *ast.Unary:
		return evaluateUnary(node)
	case *ast.Binary:
		return evaluateBinary(node)
	default:
		// Only a bug can reach this (a nil tree, or a node type without a case
		// here), never the user's program. Same rule as ast.Print, ADR-005.
		panic(fmt.Sprintf("eval.Evaluate: unknown expression %T", expr))
	}
}

// isTruthy follows Ruby (D20): only nil and false are falsey, so 0 and "" are
// truthy.
func isTruthy(value any) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case bool:
		return typed
	default:
		return true
	}
}

func evaluateUnary(node *ast.Unary) (any, error) {
	// The operand is evaluated before the operator is applied, so an error
	// inside it is reported first.
	operand, err := Evaluate(node.Right)
	if err != nil {
		return nil, err
	}

	switch node.Operator.Type {
	case token.Minus:
		number, isNumber := operand.(float64)
		if !isNumber {
			return nil, &RuntimeError{Token: node.Operator, Message: "Operand must be a number."}
		}
		return -number, nil
	case token.Bang:
		return !isTruthy(operand), nil
	default:
		// The parser only builds Unary nodes for - and !, so only a bug gets here.
		panic(fmt.Sprintf("eval.evaluateUnary: unknown operator %q", node.Operator.Lexeme))
	}
}

// numberOperands returns both values as float64, or a RuntimeError at the
// operator when either is not a number. It hands back the converted numbers so
// the caller does not repeat the type assertion.
func numberOperands(operator token.Token, left, right any) (float64, float64, error) {
	leftNumber, leftIsNumber := left.(float64)
	rightNumber, rightIsNumber := right.(float64)
	if !leftIsNumber || !rightIsNumber {
		return 0, 0, &RuntimeError{Token: operator, Message: "Operands must be numbers."}
	}
	return leftNumber, rightNumber, nil
}

func evaluateBinary(node *ast.Binary) (any, error) {
	// Both operands are evaluated, left first, before their types are checked,
	// so the order a program can observe is the order it is written in.
	left, err := Evaluate(node.Left)
	if err != nil {
		return nil, err
	}
	right, err := Evaluate(node.Right)
	if err != nil {
		return nil, err
	}

	switch node.Operator.Type {
	case token.Minus:
		leftNumber, rightNumber, err := numberOperands(node.Operator, left, right)
		if err != nil {
			return nil, err
		}
		return leftNumber - rightNumber, nil
	case token.Star:
		leftNumber, rightNumber, err := numberOperands(node.Operator, left, right)
		if err != nil {
			return nil, err
		}
		return leftNumber * rightNumber, nil
	case token.Slash:
		leftNumber, rightNumber, err := numberOperands(node.Operator, left, right)
		if err != nil {
			return nil, err
		}
		// Checked before dividing: float64 division by zero would give Inf or
		// NaN without any error, and D21 keeps both out of the language.
		if rightNumber == 0 {
			return nil, &RuntimeError{Token: node.Operator, Message: "Division by zero."}
		}
		return leftNumber / rightNumber, nil
	case token.Plus:
		// Unlike the other arithmetic operators, + also joins strings, so it
		// looks at the left type first and does not use numberOperands.
		switch leftValue := left.(type) {
		case float64:
			if rightNumber, isNumber := right.(float64); isNumber {
				return leftValue + rightNumber, nil
			}
		case string:
			if rightText, isText := right.(string); isText {
				return leftValue + rightText, nil
			}
		}
		return nil, &RuntimeError{Token: node.Operator, Message: "Operands must be two numbers or two strings."}
	case token.Greater, token.GreaterEqual, token.Less, token.LessEqual:
		leftNumber, rightNumber, err := numberOperands(node.Operator, left, right)
		if err != nil {
			return nil, err
		}
		// Four explicit cases and a panic, so a fifth operator added to the case
		// above cannot silently be treated as one of these.
		switch node.Operator.Type {
		case token.Greater:
			return leftNumber > rightNumber, nil
		case token.GreaterEqual:
			return leftNumber >= rightNumber, nil
		case token.Less:
			return leftNumber < rightNumber, nil
		case token.LessEqual:
			return leftNumber <= rightNumber, nil
		default:
			panic(fmt.Sprintf("eval.evaluateBinary: unknown comparison %q", node.Operator.Lexeme))
		}
	case token.EqualEqual:
		// == on two `any` values is Lox's rule already: equal only when the types
		// and the values match, and nil equals nil. It cannot panic because Lox
		// values are only float64, string, bool and nil, all comparable.
		return left == right, nil
	case token.BangEqual:
		return left != right, nil
	default:
		// Only a bug gets here: the parser builds Binary nodes only for operators
		// that have a case above.
		panic(fmt.Sprintf("eval.evaluateBinary: unknown operator %q", node.Operator.Lexeme))
	}
}
