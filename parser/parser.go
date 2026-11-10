// Package parser turns tokens into an expression tree.
package parser

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

// Error is a syntax problem in the source program, reported as a value.
type Error struct {
	Token   token.Token
	Message string
}

func (e *Error) Error() string {
	if e.Token.Type == token.EOF {
		return fmt.Sprintf("%d:%d Error at end: %s", e.Token.Line, e.Token.Column, e.Message)
	}
	return fmt.Sprintf("%d:%d Error at '%s': %s", e.Token.Line, e.Token.Column, e.Token.Lexeme, e.Message)
}

// Compile-time check that *Error is an error.
var _ error = (*Error)(nil)

// Parser walks the token slice once, left to right. It is created per Parse
// call, so there is no package-level state.
type Parser struct {
	tokens  []token.Token
	current int // index of the next token to read
}

// Parse turns the scanner's tokens into one expression tree, or returns the
// first syntax error as a *Error. tokens must end with EOF, which the scanner
// always appends.
func Parse(tokens []token.Token) (ast.Expr, error) {
	parser := &Parser{tokens: tokens}
	expr, err := parser.expression()
	if err != nil {
		return nil, err
	}
	// Without this check "1 2" would parse as "1" and silently drop the "2".
	if !parser.isAtEnd() {
		return nil, &Error{Token: parser.peek(), Message: "Expect end of expression."}
	}
	return expr, nil
}

// The grammar, one function per rule, lowest precedence first. Each rule calls
// the next-higher one, so higher precedence ends up deeper in the tree.
//
//	expression → equality
//	equality   → comparison ( ( "!=" | "==" ) comparison )*
//	comparison → term ( ( ">" | ">=" | "<" | "<=" ) term )*
//	term       → factor ( ( "-" | "+" ) factor )*
//	factor     → unary ( ( "/" | "*" ) unary )*
//	unary      → ( "!" | "-" ) unary | primary
//	primary    → NUMBER | STRING | "true" | "false" | "nil" | "(" expression ")"
//
// equality, comparison, term and factor are the same loop with different
// operators and operands; that repetition is a known smell, refactored after
// review.

func (p *Parser) expression() (ast.Expr, error) {
	return p.equality()
}

func (p *Parser) equality() (ast.Expr, error) {
	expr, err := p.comparison()
	if err != nil {
		return nil, err
	}
	for p.match(token.BangEqual, token.EqualEqual) {
		operator := p.previous()
		right, err := p.comparison()
		if err != nil {
			return nil, err
		}
		expr = &ast.Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr, nil
}

func (p *Parser) comparison() (ast.Expr, error) {
	expr, err := p.term()
	if err != nil {
		return nil, err
	}
	for p.match(token.Greater, token.GreaterEqual, token.Less, token.LessEqual) {
		operator := p.previous()
		right, err := p.term()
		if err != nil {
			return nil, err
		}
		expr = &ast.Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr, nil
}

func (p *Parser) term() (ast.Expr, error) {
	expr, err := p.factor()
	if err != nil {
		return nil, err
	}
	for p.match(token.Minus, token.Plus) {
		operator := p.previous()
		right, err := p.factor()
		if err != nil {
			return nil, err
		}
		expr = &ast.Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr, nil
}

func (p *Parser) factor() (ast.Expr, error) {
	expr, err := p.unary()
	if err != nil {
		return nil, err
	}
	for p.match(token.Slash, token.Star) {
		operator := p.previous()
		right, err := p.unary()
		if err != nil {
			return nil, err
		}
		expr = &ast.Binary{Left: expr, Operator: operator, Right: right}
	}
	return expr, nil
}

func (p *Parser) unary() (ast.Expr, error) {
	if p.match(token.Bang, token.Minus) {
		operator := p.previous()
		right, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &ast.Unary{Operator: operator, Right: right}, nil
	}
	return p.primary()
}

func (p *Parser) peek() token.Token {

	return p.tokens[p.current]
}

func (p *Parser) previous() token.Token {
	return p.tokens[p.current-1]
}

func (p *Parser) isAtEnd() bool {
	return p.peek().Type == token.EOF
}

// check never looks past EOF, so match and consume are safe at the end of the
// input.
func (p *Parser) check(tokenType token.Type) bool {
	return !p.isAtEnd() && p.peek().Type == tokenType
}

func (p *Parser) advance() token.Token {
	if p.isAtEnd() {
		return token.Token{}
	}
	p.current = p.current + 1
	return p.previous()
}

func (p *Parser) match(types ...token.Type) bool {
	for _, tokenType := range types {
		if p.check(tokenType) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) consume(tokenType token.Type, message string) (token.Token, error) {
	if !p.check(tokenType) {
		return token.Token{}, &Error{Token: p.peek(), Message: message}
	}
	return p.advance(), nil
}

func (p *Parser) primary() (ast.Expr, error) {
	// Each case calls match, which consumes the token as a side effect. Only
	// the first case that matches runs, so a token is never consumed twice.
	switch {
	case p.match(token.False):
		return &ast.Literal{Value: false}, nil
	case p.match(token.True):
		return &ast.Literal{Value: true}, nil
	case p.match(token.Nil):
		return &ast.Literal{Value: nil}, nil
	case p.match(token.Number, token.String):
		return &ast.Literal{Value: p.previous().Literal}, nil
	case p.match(token.LeftParen):
		expr, err := p.expression()
		if err != nil {
			return nil, err
		}
		if _, err := p.consume(token.RightParen, "Expect ')' after expression."); err != nil {
			return nil, err
		}
		return &ast.Grouping{Expression: expr}, nil
	}
	return nil, &Error{Token: p.peek(), Message: "Expect expression."}
}
