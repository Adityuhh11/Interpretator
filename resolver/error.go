package resolver

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/token"
)

type Error struct {
	Token   token.Token
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%d:%d Error at '%s': %s", e.Token.Line, e.Token.Column, e.Token.Lexeme, e.Message)
}

var _ error = (*Error)(nil)
