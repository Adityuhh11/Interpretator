// Package token defines the lexical tokens produced by the scanner.
package token

import "fmt"

// Type identifies the kind of a token. A string type keeps debug output and
// test failures readable without maintaining a separate name table.
type Type string

const (
	// Single-character tokens.
	LeftParen  Type = "LEFT_PAREN"
	RightParen Type = "RIGHT_PAREN"
	LeftBrace  Type = "LEFT_BRACE"
	RightBrace Type = "RIGHT_BRACE"
	Comma      Type = "COMMA"
	Dot        Type = "DOT"
	Minus      Type = "MINUS"
	Plus       Type = "PLUS"
	Semicolon  Type = "SEMICOLON"
	Slash      Type = "SLASH"
	Star       Type = "STAR"

	Bang         Type = "BANG"
	BangEqual    Type = "BANG_EQUAL"
	Equal        Type = "EQUAL"
	EqualEqual   Type = "EQUAL_EQUAL"
	Greater      Type = "GREATER"
	GreaterEqual Type = "GREATER_EQUAL"
	Less         Type = "LESS"
	LessEqual    Type = "LESS_EQUAL"

	// Literals.
	Identifier Type = "IDENTIFIER"
	String     Type = "STRING"
	Number     Type = "NUMBER"

	// Keywords.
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

// Token is a lexeme plus where it was found; Literal holds the parsed value
// (float64 for numbers, string for strings) and is nil for everything else.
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

// keywords is written once and only read afterwards. It is unexported so other
// packages go through LookupIdentifier and cannot add or change a keyword.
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

// LookupIdentifier returns the keyword Type for text, or Identifier when text
// is not a reserved word.
func LookupIdentifier(text string) Type {
	wordType, found := keywords[text]
	if !found {
		return Identifier
	}
	return wordType
}
