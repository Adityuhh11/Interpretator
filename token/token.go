// Package token defines the token types and keywords that the scanner produces
// and the parser consumes.
package token

import "fmt"

type Type string

const (
	LeftParen    Type = "LEFT_PAREN"
	RightParen   Type = "RIGHT_PAREN"
	LeftBrace    Type = "LEFT_BRACE"
	RightBrace   Type = "RIGHT_BRACE"
	LeftBracket  Type = "LEFT_BRACKET"
	RightBracket Type = "RIGHT_BRACKET"
	Comma        Type = "COMMA"
	Dot          Type = "DOT"
	Minus        Type = "MINUS"
	Plus         Type = "PLUS"
	Semicolon    Type = "SEMICOLON"
	Slash        Type = "SLASH"
	Star         Type = "STAR"
	Percent      Type = "PERCENT"
	At           Type = "AT"

	Bang         Type = "BANG"
	BangEqual    Type = "BANG_EQUAL"
	Equal        Type = "EQUAL"
	EqualEqual   Type = "EQUAL_EQUAL"
	Greater      Type = "GREATER"
	GreaterEqual Type = "GREATER_EQUAL"
	Less         Type = "LESS"
	LessEqual    Type = "LESS_EQUAL"

	Identifier Type = "IDENTIFIER"
	String     Type = "STRING"
	Number     Type = "NUMBER"

	And    Type = "AND"
	Class  Type = "CLASS"
	Else   Type = "ELSE"
	False  Type = "FALSE"
	Fun    Type = "FUN"
	For    Type = "FOR"
	If     Type = "IF"
	Nil    Type = "NIL"
	Or     Type = "OR"
	Print  Type = "PRINT"
	Return Type = "RETURN"
	Super  Type = "SUPER"
	This   Type = "THIS"
	True   Type = "TRUE"
	Var    Type = "VAR"
	While  Type = "WHILE"

	EOF Type = "EOF"
)

type Token struct {
	Type    Type
	Lexeme  string
	Literal any
	Line    int
	Column  int
}

func (t Token) String() string {
	formatted := fmt.Sprintf("%d:%d %s %q", t.Line, t.Column, t.Type, t.Lexeme)
	if t.Literal != nil {
		formatted += fmt.Sprintf(" %v", t.Literal)
	}
	return formatted
}

var keywords = map[string]Type{
	"and":    And,
	"class":  Class,
	"else":   Else,
	"false":  False,
	"fun":    Fun,
	"for":    For,
	"if":     If,
	"nil":    Nil,
	"or":     Or,
	"print":  Print,
	"return": Return,
	"super":  Super,
	"this":   This,
	"true":   True,
	"var":    Var,
	"while":  While,
}

func LookupIdentifier(text string) Type {
	wordType, found := keywords[text]
	if !found {
		return Identifier
	}
	return wordType
}
