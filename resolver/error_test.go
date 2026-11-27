package resolver_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/resolver"
	"github.com/Adityuhh11/Interpretator/token"
)

func TestErrorMessage(t *testing.T) {
	tests := []struct {
		name string
		err  *resolver.Error
		want string
	}{
		{
			name: "given a variable name, shows position, quoted lexeme and message",
			err: &resolver.Error{
				Token:   token.Token{Type: token.Identifier, Lexeme: "a", Line: 3, Column: 7},
				Message: "Already a variable with this name in this scope.",
			},
			want: "3:7 Error at 'a': Already a variable with this name in this scope.",
		},
		{
			name: "given a keyword token, quotes the keyword",
			err: &resolver.Error{
				Token:   token.Token{Type: token.Return, Lexeme: "return", Line: 1, Column: 1},
				Message: "Can't return from top-level code.",
			},
			want: "1:1 Error at 'return': Can't return from top-level code.",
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
