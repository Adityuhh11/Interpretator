package eval_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/eval"
	"github.com/Adityuhh11/Interpretator/token"
)

func TestRuntimeErrorMessage(t *testing.T) {
	tests := []struct {
		name string
		err  *eval.RuntimeError
		want string
	}{
		{
			name: "given an operator token, names its position, lexeme and message",
			err: &eval.RuntimeError{
				Token:   token.Token{Type: token.Minus, Lexeme: "-", Line: 1, Column: 3},
				Message: "Operand must be a number.",
			},
			want: "1:3 Runtime error at '-': Operand must be a number.",
		},
		{
			name: "given a later line and a two-digit column, reports both unchanged",
			err: &eval.RuntimeError{
				Token:   token.Token{Type: token.Slash, Lexeme: "/", Line: 4, Column: 12},
				Message: "Division by zero.",
			},
			want: "4:12 Runtime error at '/': Division by zero.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}
