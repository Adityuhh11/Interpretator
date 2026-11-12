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
	default:
		// Only a bug can reach this (a nil tree, or a node type without a case
		// here), never the user's program. Same rule as ast.Print, ADR-005.
		panic(fmt.Sprintf("eval.Evaluate: unknown expression %T", expr))
	}
}
