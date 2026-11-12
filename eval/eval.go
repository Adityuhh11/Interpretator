// Package eval walks the syntax tree and produces values.
package eval

import (
	"fmt"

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
