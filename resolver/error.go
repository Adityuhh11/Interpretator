package resolver

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/token"
)

// Error is a mistake in the source program that only shows once the scopes are
// known, reported as a value like the scanner's and the parser's errors (ADR-031). The
// Token is the name or keyword the mistake is at.
//
// There is no "at end" case as in parser.Error: every resolution error points at a
// real token (a variable name or a "return"), never at the end of the input.
type Error struct {
	Token   token.Token
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%d:%d Error at '%s': %s", e.Token.Line, e.Token.Column, e.Token.Lexeme, e.Message)
}

// Compile-time check that *Error is an error.
var _ error = (*Error)(nil)
