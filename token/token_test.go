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

// Exercise 4.9
func TestLookupIdentifier(t *testing.T) {
	tests := []struct {
		name string
		text string
		want token.Type
	}{
		{"given 'and', returns AND", "and", token.And},
		{"given 'class', returns CLASS", "class", token.Class},
		{"given 'else', returns ELSE", "else", token.Else},
		{"given 'false', returns FALSE", "false", token.False},
		{"given 'for', returns FOR", "for", token.For},
		{"given 'fun', returns FUN", "fun", token.Fun},
		{"given 'if', returns IF", "if", token.If},
		{"given 'nil', returns NIL", "nil", token.Nil},
		{"given 'or', returns OR", "or", token.Or},
		{"given 'print', returns PRINT", "print", token.Print},
		{"given 'return', returns RETURN", "return", token.Return},
		{"given 'super', returns SUPER", "super", token.Super},
		{"given 'this', returns THIS", "this", token.This},
		{"given 'true', returns TRUE", "true", token.True},
		{"given 'var', returns VAR", "var", token.Var},
		{"given 'while', returns WHILE", "while", token.While},
		{"given a name that is not reserved, returns IDENTIFIER", "total", token.Identifier},
		{"given a keyword with a different case, returns IDENTIFIER", "Print", token.Identifier},
		{"given a name that only starts with a keyword, returns IDENTIFIER", "orchid", token.Identifier},
		{"given an empty string, returns IDENTIFIER", "", token.Identifier},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := token.LookupIdentifier(tt.text); got != tt.want {
				t.Errorf("LookupIdentifier(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}
