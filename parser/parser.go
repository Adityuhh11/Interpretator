// Package parser is the second stage: it turns tokens into a syntax tree by
// recursive descent.
package parser

import (
	"errors"
	"fmt"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

const maxCallArguments = 255

const maxParameters = maxCallArguments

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

var _ error = (*Error)(nil)

type Parser struct {
	tokens       []token.Token
	current      int
	syntaxErrors []error
}

// Parse reads tokens that end with EOF and returns the program's statements.
// It recovers after a syntax error to find the later ones too; if there is any,
// it returns no statements and the *Error values joined.
func Parse(tokens []token.Token) ([]ast.Stmt, error) {
	p := &Parser{tokens: tokens}
	var statements []ast.Stmt
	for !p.isAtEnd() {
		if statement, ok := p.declaration(); ok {
			statements = append(statements, statement)
		}
	}
	if len(p.syntaxErrors) > 0 {
		return nil, errors.Join(p.syntaxErrors...)
	}
	return statements, nil
}

func (p *Parser) declaration() (statement ast.Stmt, ok bool) {
	var err error
	if p.match(token.Class) {
		statement, err = p.classDeclaration()
	} else if !p.checkNext(token.Fun, token.LeftParen) && p.match(token.Fun) {
		statement, err = p.functionDeclaration()
	} else if p.match(token.Var) {
		statement, err = p.varDeclaration()
	} else {
		statement, err = p.statement()
	}
	if err != nil {
		p.syntaxErrors = append(p.syntaxErrors, err)
		p.synchronize()
		return nil, false
	}
	return statement, true
}

func (p *Parser) synchronize() {
	p.advance()
	for !p.isAtEnd() {
		if p.previous().Type == token.Semicolon {
			return
		}
		switch p.peek().Type {
		case token.Class, token.Fun, token.Var, token.For, token.If, token.While, token.Print, token.Return:
			return
		}
		p.advance()
	}
}

func (p *Parser) classDeclaration() (ast.Stmt, error) {
	name, err := p.consume(token.Identifier, "Expect class name.")
	if err != nil {
		return nil, err
	}
	superclass, err := p.superclass()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.LeftBrace, "Expect '{' before class body."); err != nil {
		return nil, err
	}
	var methods []*ast.FunctionStmt
	for !p.check(token.RightBrace) && !p.isAtEnd() {
		method, err := p.function("method")
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	if _, err := p.consume(token.RightBrace, "Expect '}' after class body."); err != nil {
		return nil, err
	}
	return &ast.ClassStmt{Name: name, Superclass: superclass, Methods: methods}, nil
}

func (p *Parser) superclass() (*ast.Variable, error) {
	if !p.match(token.Less) {
		return nil, nil
	}
	name, err := p.consume(token.Identifier, "Expect superclass name.")
	if err != nil {
		return nil, err
	}
	return &ast.Variable{Name: name}, nil
}

func (p *Parser) functionDeclaration() (ast.Stmt, error) {
	function, err := p.function("function")
	if err != nil {
		return nil, err
	}
	return function, nil
}

func (p *Parser) function(kind string) (*ast.FunctionStmt, error) {
	name, err := p.consume(token.Identifier, "Expect "+kind+" name.")
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.LeftParen, "Expect '(' after "+kind+" name."); err != nil {
		return nil, err
	}
	return p.functionRest(name, kind)
}

func (p *Parser) lambda() (ast.Expr, error) {
	keyword := p.advance()
	p.advance()
	function, err := p.functionRest(token.Token{}, "function")
	if err != nil {
		return nil, err
	}
	return &ast.Lambda{Keyword: keyword, Function: function}, nil
}

// functionRest parses what follows the opening parenthesis of a function or lambda.
func (p *Parser) functionRest(name token.Token, kind string) (*ast.FunctionStmt, error) {
	params, err := p.parameters()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.RightParen, "Expect ')' after parameters."); err != nil {
		return nil, err
	}
	if _, err := p.consume(token.LeftBrace, "Expect '{' before "+kind+" body."); err != nil {
		return nil, err
	}
	body, err := p.block()
	if err != nil {
		return nil, err
	}
	return &ast.FunctionStmt{Name: name, Params: params, Body: body}, nil
}

func (p *Parser) reportIfAtLimit(count, limit int, noun string) {
	if count < limit {
		return
	}
	p.syntaxErrors = append(p.syntaxErrors, &Error{
		Token:   p.peek(),
		Message: fmt.Sprintf("Can't have more than %d %s.", limit, noun),
	})
}

func (p *Parser) parameters() ([]token.Token, error) {
	var params []token.Token
	if p.check(token.RightParen) {
		return nil, nil
	}
	for {
		p.reportIfAtLimit(len(params), maxParameters, "parameters")
		param, err := p.consume(token.Identifier, "Expect parameter name.")
		if err != nil {
			return nil, err
		}
		params = append(params, param)
		if !p.match(token.Comma) {
			break
		}
	}
	return params, nil
}

func (p *Parser) varDeclaration() (ast.Stmt, error) {
	name, err := p.consume(token.Identifier, "Expect variable name.")
	if err != nil {
		return nil, err
	}
	var initializer ast.Expr
	if p.match(token.Equal) {
		initializer, err = p.expression()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.consume(token.Semicolon, "Expect ';' after variable declaration."); err != nil {
		return nil, err
	}
	return &ast.VarStmt{Name: name, Initializer: initializer}, nil
}

func (p *Parser) statement() (ast.Stmt, error) {
	if p.match(token.For) {
		return p.forStatement()
	}
	if p.match(token.If) {
		return p.ifStatement()
	}
	if p.match(token.Print) {
		return p.printStatement()
	}
	if p.match(token.Return) {
		return p.returnStatement()
	}
	if p.match(token.While) {
		return p.whileStatement()
	}
	if p.match(token.LeftBrace) {
		statements, err := p.block()
		if err != nil {
			return nil, err
		}
		return &ast.BlockStmt{Statements: statements}, nil
	}
	return p.expressionStatement()
}

func (p *Parser) ifStatement() (ast.Stmt, error) {
	if _, err := p.consume(token.LeftParen, "Expect '(' after 'if'."); err != nil {
		return nil, err
	}
	condition, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.RightParen, "Expect ')' after if condition."); err != nil {
		return nil, err
	}
	thenBranch, err := p.statement()
	if err != nil {
		return nil, err
	}
	var elseBranch ast.Stmt
	if p.match(token.Else) {
		elseBranch, err = p.statement()
		if err != nil {
			return nil, err
		}
	}
	return &ast.IfStmt{Condition: condition, ThenBranch: thenBranch, ElseBranch: elseBranch}, nil
}

func (p *Parser) forStatement() (ast.Stmt, error) {
	if _, err := p.consume(token.LeftParen, "Expect '(' after 'for'."); err != nil {
		return nil, err
	}
	initializer, err := p.forInitializer()
	if err != nil {
		return nil, err
	}
	condition, err := p.optionalExpression(token.Semicolon)
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.Semicolon, "Expect ';' after loop condition."); err != nil {
		return nil, err
	}
	increment, err := p.optionalExpression(token.RightParen)
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.RightParen, "Expect ')' after for clauses."); err != nil {
		return nil, err
	}
	body, err := p.statement()
	if err != nil {
		return nil, err
	}
	return desugarFor(initializer, condition, increment, body), nil
}

func (p *Parser) forInitializer() (ast.Stmt, error) {
	switch {
	case p.match(token.Semicolon):
		return nil, nil
	case p.match(token.Var):
		return p.varDeclaration()
	default:
		return p.expressionStatement()
	}
}

func (p *Parser) optionalExpression(terminator token.Type) (ast.Expr, error) {
	if p.check(terminator) {
		return nil, nil
	}
	return p.expression()
}

func desugarFor(initializer ast.Stmt, condition ast.Expr, increment ast.Expr, body ast.Stmt) ast.Stmt {
	if increment != nil {
		body = &ast.BlockStmt{Statements: []ast.Stmt{body, &ast.ExpressionStmt{Expression: increment}}}
	}
	if condition == nil {
		condition = &ast.Literal{Value: true}
	}
	loop := &ast.WhileStmt{Condition: condition, Body: body}
	if initializer == nil {
		return loop
	}
	return &ast.BlockStmt{Statements: []ast.Stmt{initializer, loop}}
}

func (p *Parser) whileStatement() (ast.Stmt, error) {
	if _, err := p.consume(token.LeftParen, "Expect '(' after 'while'."); err != nil {
		return nil, err
	}
	condition, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.RightParen, "Expect ')' after while condition."); err != nil {
		return nil, err
	}
	body, err := p.statement()
	if err != nil {
		return nil, err
	}
	return &ast.WhileStmt{Condition: condition, Body: body}, nil
}

func (p *Parser) block() ([]ast.Stmt, error) {
	var statements []ast.Stmt
	for !p.check(token.RightBrace) && !p.isAtEnd() {
		if statement, ok := p.declaration(); ok {
			statements = append(statements, statement)
		}
	}
	if _, err := p.consume(token.RightBrace, "Expect '}' after block."); err != nil {
		return nil, err
	}
	return statements, nil
}

func (p *Parser) printStatement() (ast.Stmt, error) {
	value, err := p.expressionThenSemicolon("Expect ';' after value.")
	if err != nil {
		return nil, err
	}
	return &ast.PrintStmt{Expression: value}, nil
}

func (p *Parser) returnStatement() (ast.Stmt, error) {
	keyword := p.previous()
	var value ast.Expr
	if !p.check(token.Semicolon) {
		var err error
		value, err = p.expression()
		if err != nil {
			return nil, err
		}
	}
	if _, err := p.consume(token.Semicolon, "Expect ';' after return value."); err != nil {
		return nil, err
	}
	return &ast.ReturnStmt{Keyword: keyword, Value: value}, nil
}

func (p *Parser) expressionStatement() (ast.Stmt, error) {
	expr, err := p.expressionThenSemicolon("Expect ';' after expression.")
	if err != nil {
		return nil, err
	}
	return &ast.ExpressionStmt{Expression: expr}, nil
}

func (p *Parser) expressionThenSemicolon(missing string) (ast.Expr, error) {
	expr, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.Semicolon, missing); err != nil {
		return nil, err
	}
	return expr, nil
}

func (p *Parser) expression() (ast.Expr, error) {
	return p.assignment()
}

func (p *Parser) assignment() (ast.Expr, error) {
	target, err := p.or()
	if err != nil {
		return nil, err
	}
	if !p.match(token.Equal) {
		return target, nil
	}
	equals := p.previous()
	value, err := p.assignment()
	if err != nil {
		return nil, err
	}
	switch node := target.(type) {
	case *ast.Variable:
		return &ast.Assign{Name: node.Name, Value: value}, nil
	case *ast.Get:
		return &ast.Set{Object: node.Object, Name: node.Name, Value: value}, nil
	case *ast.Index:
		return nil, &Error{Token: equals, Message: "Lists are immutable."}
	}
	return nil, &Error{Token: equals, Message: "Invalid assignment target."}
}

func (p *Parser) or() (ast.Expr, error) {
	return p.leftAssociative(logical, p.and, token.Or)
}

func (p *Parser) and() (ast.Expr, error) {
	return p.leftAssociative(logical, p.equality, token.And)
}

func (p *Parser) equality() (ast.Expr, error) {
	return p.leftAssociative(binary, p.comparison, token.BangEqual, token.EqualEqual)
}

func (p *Parser) comparison() (ast.Expr, error) {
	return p.leftAssociative(binary, p.term, token.Greater, token.GreaterEqual, token.Less, token.LessEqual)
}

func (p *Parser) term() (ast.Expr, error) {
	return p.leftAssociative(binary, p.factor, token.Minus, token.Plus)
}

func (p *Parser) factor() (ast.Expr, error) {
	return p.leftAssociative(binary, p.unary, token.Slash, token.Star, token.Percent, token.At)
}

type nodeBuilder func(left ast.Expr, operator token.Token, right ast.Expr) ast.Expr

func binary(left ast.Expr, operator token.Token, right ast.Expr) ast.Expr {
	return &ast.Binary{Left: left, Operator: operator, Right: right}
}

func logical(left ast.Expr, operator token.Token, right ast.Expr) ast.Expr {
	return &ast.Logical{Left: left, Operator: operator, Right: right}
}

func (p *Parser) leftAssociative(build nodeBuilder, operand func() (ast.Expr, error), operators ...token.Type) (ast.Expr, error) {
	expr, err := operand()
	if err != nil {
		return nil, err
	}
	for p.match(operators...) {
		operator := p.previous()
		right, err := operand()
		if err != nil {
			return nil, err
		}
		expr = build(expr, operator, right)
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
	return p.call()
}

func (p *Parser) call() (ast.Expr, error) {
	expr, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		switch {
		case p.match(token.LeftParen):
			expr, err = p.finishCall(expr)
			if err != nil {
				return nil, err
			}
		case p.match(token.Dot):
			name, err := p.consume(token.Identifier, "Expect property name after '.'.")
			if err != nil {
				return nil, err
			}
			expr = &ast.Get{Object: expr, Name: name}
		case p.match(token.LeftBracket):
			expr, err = p.finishIndex(expr)
			if err != nil {
				return nil, err
			}
		default:
			return expr, nil
		}
	}
}

func (p *Parser) finishIndex(object ast.Expr) (ast.Expr, error) {
	bracket := p.previous()
	index, err := p.expression()
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.RightBracket, "Expect ']' after index."); err != nil {
		return nil, err
	}
	return &ast.Index{Object: object, Bracket: bracket, Index: index}, nil
}

func (p *Parser) listLiteral() (ast.Expr, error) {
	bracket := p.previous()
	var elements []ast.Expr
	if !p.check(token.RightBracket) {
		for {
			element, err := p.expression()
			if err != nil {
				return nil, err
			}
			elements = append(elements, element)
			if !p.match(token.Comma) {
				break
			}
		}
	}
	if _, err := p.consume(token.RightBracket, "Expect ']' after list elements."); err != nil {
		return nil, err
	}
	return &ast.ListLiteral{Bracket: bracket, Elements: elements}, nil
}

func (p *Parser) finishCall(callee ast.Expr) (ast.Expr, error) {
	var arguments []ast.Expr
	if !p.check(token.RightParen) {
		for {
			p.reportIfAtLimit(len(arguments), maxCallArguments, "arguments")
			argument, err := p.expression()
			if err != nil {
				return nil, err
			}
			arguments = append(arguments, argument)
			if !p.match(token.Comma) {
				break
			}
		}
	}
	paren, err := p.consume(token.RightParen, "Expect ')' after arguments.")
	if err != nil {
		return nil, err
	}
	return &ast.Call{Callee: callee, Paren: paren, Arguments: arguments}, nil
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

// checkNext reports whether the next two tokens have these types, without consuming them.
// check(first) is false at EOF, so the token after the first always exists.
func (p *Parser) checkNext(first, second token.Type) bool {
	return p.check(first) && p.tokens[p.current+1].Type == second
}

func (p *Parser) check(tokenType token.Type) bool {
	return !p.isAtEnd() && p.peek().Type == tokenType
}

func (p *Parser) advance() token.Token {
	if p.isAtEnd() {
		return token.Token{}
	}
	p.current++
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
	switch {
	case p.match(token.False):
		return &ast.Literal{Value: false}, nil
	case p.match(token.True):
		return &ast.Literal{Value: true}, nil
	case p.match(token.Nil):
		return &ast.Literal{Value: nil}, nil
	case p.match(token.Number, token.String):
		return &ast.Literal{Value: p.previous().Literal}, nil
	case p.match(token.This):
		return &ast.This{Keyword: p.previous()}, nil
	case p.match(token.Super):
		return p.superExpression()
	case p.match(token.Identifier):
		return &ast.Variable{Name: p.previous()}, nil
	case p.checkNext(token.Fun, token.LeftParen):
		return p.lambda()
	case p.match(token.LeftBracket):
		return p.listLiteral()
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

func (p *Parser) superExpression() (ast.Expr, error) {
	keyword := p.previous()
	if _, err := p.consume(token.Dot, "Expect '.' after 'super'."); err != nil {
		return nil, err
	}
	method, err := p.consume(token.Identifier, "Expect superclass method name.")
	if err != nil {
		return nil, err
	}
	return &ast.Super{Keyword: keyword, Method: method}, nil
}
