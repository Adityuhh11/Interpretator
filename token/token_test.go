package token_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/token"
)

func TestTokenString(t *testing.T) {
	tests := []struct {
		name  string
		token token.Token
		want  string
	}{
		{
			name:  "given a token without literal, prints position, type and quoted lexeme",
			token: token.Token{Type: token.LeftParen, Lexeme: "(", Line: 1, Column: 1},
			want:  `1:1 LEFT_PAREN "("`,
		},
		{
			name:  "given a number token, appends the literal value",
			token: token.Token{Type: token.Number, Lexeme: "12.5", Literal: 12.5, Line: 2, Column: 3},
			want:  `2:3 NUMBER "12.5" 12.5`,
		},
		{
			name:  "given a string token, appends the unquoted literal",
			token: token.Token{Type: token.String, Lexeme: `"hi"`, Literal: "hi", Line: 1, Column: 7},
			want:  `1:7 STRING "\"hi\"" hi`,
		},
		{
			name:  "given EOF with empty lexeme, prints empty quotes",
			token: token.Token{Type: token.EOF, Line: 3, Column: 1},
			want:  `3:1 EOF ""`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.token.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
