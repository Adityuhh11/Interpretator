// Package parser turns tokens into a list of statements.
package parser

import (
	"errors"
	"fmt"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

// maxCallArguments is the most arguments a call may have. The limit comes from
// the book, so that the bytecode interpreter later in it can keep an argument
// count in one byte.
const maxCallArguments = 255

// maxParameters is the most parameters a function may declare. It equals
// maxCallArguments because a call must be able to pass one argument for each.
const maxParameters = maxCallArguments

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
	tokens       []token.Token
	current      int     // index of the next token to read
	syntaxErrors []error // every *Error found so far, see declaration
}

// Parse turns the scanner's tokens into the program's statements. If the source
// has syntax errors it returns no statements and ALL the errors joined with
// errors.Join, each a *Error, like scanner.Scan does. An empty program is valid
// and gives no statements. tokens must end with EOF, which the scanner always
// appends.
func Parse(tokens []token.Token) ([]ast.Stmt, error) {
	p := &Parser{tokens: tokens}
	var statements []ast.Stmt
	// The loop only stops at EOF, so no token can be silently left over (ADR-008).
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

// The grammar, one function per rule, lowest precedence first. Each rule calls
// the next-higher one, so higher precedence ends up deeper in the tree.
//
//	program     → declaration* EOF
//	declaration → funDecl | varDecl | statement
//	funDecl     → "fun" IDENTIFIER "(" parameters? ")" block
//	parameters  → IDENTIFIER ( "," IDENTIFIER )*
//	varDecl     → "var" IDENTIFIER ( "=" expression )? ";"
//	statement   → exprStmt | forStmt | ifStmt | printStmt | returnStmt | whileStmt
//	              | block
//	forStmt     → "for" "(" ( varDecl | exprStmt | ";" )
//	              expression? ";" expression? ")" statement
//	ifStmt      → "if" "(" expression ")" statement ( "else" statement )?
//	whileStmt   → "while" "(" expression ")" statement
//	block       → "{" declaration* "}"
//	exprStmt    → expression ";"
//	printStmt   → "print" expression ";"
//	returnStmt  → "return" expression? ";"
//	expression  → assignment
//	assignment  → IDENTIFIER "=" assignment | logic_or
//	logic_or    → logic_and ( "or" logic_and )*
//	logic_and   → equality ( "and" equality )*
//	equality    → comparison ( ( "!=" | "==" ) comparison )*
//	comparison  → term ( ( ">" | ">=" | "<" | "<=" ) term )*
//	term        → factor ( ( "-" | "+" ) factor )*
//	factor      → unary ( ( "/" | "*" ) unary )*
//	unary       → ( "!" | "-" ) unary | call
//	call        → primary ( "(" arguments? ")" )*
//	arguments   → expression ( "," expression )*
//	primary     → NUMBER | STRING | "true" | "false" | "nil" | IDENTIFIER
//	              | "(" expression ")"
//
// equality, comparison, term, factor, logic_or and logic_and differ only in
// their operators, operand rule and the node they build, so they share
// leftAssociative.

// declaration is where the parser recovers from a syntax error (panic mode). The
// rule functions below return the first error up the call stack; here it is
// recorded instead, the parser skips ahead to a likely statement boundary, and
// parsing goes on, so one run reports every independent mistake. The ok result
// is false when the declaration was dropped because of an error.
func (p *Parser) declaration() (statement ast.Stmt, ok bool) {
	var err error
	if p.match(token.Class) {
		statement, err = p.classDeclaration()
	} else if p.match(token.Fun) {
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

// synchronize throws tokens away until the start of what is probably the next
// statement: just after a semicolon, or before a keyword that begins a
// statement. It always consumes at least one token (unless at EOF), so the
// parse loop cannot get stuck on the token that caused the error. Without it,
// one mistake would be followed by a chain of confusing follow-up errors.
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

// classDeclaration parses the rest of a class after its "class" token: the name,
// an optional "< Superclass" and the methods in braces. Each method goes through
// function, so it is a function without the "fun" keyword. The loop stops at the
// "}" and also at the end of the tokens: without the second test a missing "}"
// would be reported as "Expect method name." at the end, which hides the real
// mistake, instead of reaching the "Expect '}' after class body." error below.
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

// superclass parses the optional "< Name" after a class name. Without the "<" it
// returns nil, which is how the tree says "no superclass". The name is a single
// identifier, not an expression: a dot or a second "<" after it is left for the
// "Expect '{' before class body." error. It is stored as a variable so the
// resolver and the interpreter can read it like one (ADR-036).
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

// functionDeclaration parses a function after its "fun" token. A function is a
// declaration and not a statement, so "if (a) fun f() {}" is a syntax error, like
// the same position for var. The work is in function, which returns the concrete
// *ast.FunctionStmt; this wrapper turns a failure into a plain nil Stmt, because
// a nil *ast.FunctionStmt put into the Stmt interface would not compare equal to
// nil.
func (p *Parser) functionDeclaration() (ast.Stmt, error) {
	function, err := p.function("function")
	if err != nil {
		return nil, err
	}
	return function, nil
}

// function parses name, parameters and body, the part that a function declaration
// and a method have in common. kind is "function" or "method" and only goes into
// the error messages, so each one names what the user was writing. The body goes
// through block, which also reads the closing "}"; the "{" is consumed here first
// so a missing one gets its own message instead of "Expect expression.".
func (p *Parser) function(kind string) (*ast.FunctionStmt, error) {
	name, err := p.consume(token.Identifier, "Expect "+kind+" name.")
	if err != nil {
		return nil, err
	}
	if _, err := p.consume(token.LeftParen, "Expect '(' after "+kind+" name."); err != nil {
		return nil, err
	}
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

// reportIfAtLimit records an error when count items have already been parsed and
// another one starts at the next token, which is the one over the limit. noun
// names the items in the message ("arguments", "parameters"). The error is
// recorded, not returned: the parser is not confused, only the program is over
// the limit, so parsing goes on and finds later mistakes too (ADR-027).
func (p *Parser) reportIfAtLimit(count, limit int, noun string) {
	if count < limit {
		return
	}
	p.syntaxErrors = append(p.syntaxErrors, &Error{
		Token:   p.peek(),
		Message: fmt.Sprintf("Can't have more than %d %s.", limit, noun),
	})
}

// parameters parses the comma-separated names between the parentheses of a
// function, up to but not including the ")". An empty list returns nil. The
// loop has the same shape as the one in finishCall.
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
	// Stays the nil interface when there is no "= ...": VarStmt relies on it.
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

// ifStatement parses the rest of an if statement after its "if" token. The
// branches are statements, not declarations, so "if (a) var b = 1;" is a syntax
// error: a variable that lives only in one branch would make no sense.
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
	// Stays the nil interface when there is no else: PrintStatement and the
	// interpreter rely on that.
	var elseBranch ast.Stmt
	// Looking for the else right here, before returning, is what binds a dangling
	// else to the nearest if: the innermost call claims it first (ADR-021).
	if p.match(token.Else) {
		elseBranch, err = p.statement()
		if err != nil {
			return nil, err
		}
	}
	return &ast.IfStmt{Condition: condition, ThenBranch: thenBranch, ElseBranch: elseBranch}, nil
}

// forStatement parses the rest of a for statement after its "for" token. There
// is no for node: the loop is rewritten into blocks and a while loop as soon as
// its parts are known (ADR-020), so the interpreter never sees a "for". Every
// clause between the parentheses may be left out.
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

// forInitializer parses the first clause of a for: nothing, a variable
// declaration, or an expression. All three end with their own ";", which is why
// the clause is parsed with the statement rules. It returns a nil Stmt when the
// clause is empty, and always a Stmt otherwise, so an expression is wrapped in
// an ExpressionStmt.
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

// optionalExpression parses an expression unless the next token is terminator,
// which means the clause was left out. It returns a nil Expr in that case. It
// does not consume the terminator.
func (p *Parser) optionalExpression(terminator token.Type) (ast.Expr, error) {
	if p.check(terminator) {
		return nil, nil
	}
	return p.expression()
}

// desugarFor builds the statements that mean the same as the for loop:
//
//	for (init; cond; inc) body   →   { init; while (cond) { body; inc; } }
//
// The nil arguments are the omitted clauses. A missing condition becomes true,
// so the loop runs forever. The outer block exists so a variable declared in the
// initializer is visible only inside the loop. The result uses only nodes the
// interpreter already runs.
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

// whileStatement parses the rest of a while statement after its "while" token.
// Like the branches of an if, the body is a statement, not a declaration.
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

// block parses the statements after an already consumed "{" up to the matching
// "}". It returns the plain slice, not a BlockStmt, so function bodies can reuse
// it later. Checking isAtEnd as well stops an unclosed "{" from looping forever.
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

// returnStatement parses the rest of a return after its "return" token. A ";"
// right after the keyword means there is no value: ";" cannot start an
// expression, so the check is unambiguous. The keyword token is kept so a
// runtime error about the return can point at it.
func (p *Parser) returnStatement() (ast.Stmt, error) {
	keyword := p.previous()
	// Stays the nil interface for a bare "return;": ReturnStmt relies on it.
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

// expressionThenSemicolon parses the expression and the ";" that ends a print or
// expression statement. missing is the error message when the ";" is absent, so
// each statement can name what it was expecting the semicolon after.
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

// assignment parses the left side as an ordinary expression first and only then
// looks for "=". One token of lookahead cannot tell "a = 1" from "a + 1" at the
// start, but every valid target is also a valid expression, so the parser reads
// the target as an expression and turns it into an Assign afterwards, or into a
// Set when the target is a property access.
func (p *Parser) assignment() (ast.Expr, error) {
	target, err := p.or()
	if err != nil {
		return nil, err
	}
	if !p.match(token.Equal) {
		return target, nil
	}
	equals := p.previous()
	// Recursing (instead of looping) makes it right-associative: a = b = 1 is
	// a = (b = 1).
	value, err := p.assignment()
	if err != nil {
		return nil, err
	}
	// Only a plain variable or a property can be assigned to. "(a) = 1" is
	// rejected because the parentheses stay in the tree as a Grouping.
	switch node := target.(type) {
	case *ast.Variable:
		return &ast.Assign{Name: node.Name, Value: value}, nil
	case *ast.Get:
		return &ast.Set{Object: node.Object, Name: node.Name, Value: value}, nil
	}
	return nil, &Error{Token: equals, Message: "Invalid assignment target."}
}

// or calls and, so and binds tighter. Both build *ast.Logical: it is its own node
// because it must not always evaluate its right side (ADR-019).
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
	return p.leftAssociative(binary, p.unary, token.Slash, token.Star)
}

// nodeBuilder makes the tree node for one "left operator right" step.
type nodeBuilder func(left ast.Expr, operator token.Token, right ast.Expr) ast.Expr

func binary(left ast.Expr, operator token.Token, right ast.Expr) ast.Expr {
	return &ast.Binary{Left: left, Operator: operator, Right: right}
}

func logical(left ast.Expr, operator token.Token, right ast.Expr) ast.Expr {
	return &ast.Logical{Left: left, Operator: operator, Right: right}
}

// leftAssociative parses "operand (operator operand)*" and nests the result to
// the left, so 1 - 2 - 3 becomes (1 - 2) - 3. A loop is needed because the
// grammar rule is left-recursive, which a recursive call cannot express. build
// decides which node each step makes, the only thing the binary and the logical
// rules do differently.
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

// call parses a primary followed by any number of suffixes, each either "(...)"
// or ".name". The callee is any expression, so each suffix wraps everything
// parsed so far: f(1)(2) is a call whose callee is the call f(1), and a.b.c is a
// get whose object is the get a.b. The loop (not recursion) nests to the left,
// like the binary operators, and a call and a dot may follow each other in any
// order, as in a.b(1).c. Binding tighter than unary comes from unary calling
// call instead of primary.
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
		default:
			return expr, nil
		}
	}
}

// finishCall parses the arguments after an already consumed "(" up to the
// closing ")". The ")" is kept on the node: it is where runtime errors about the
// call are reported. Go has no do-while, so the loop runs the body first and
// stops when no "," follows.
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

// check never looks past EOF, so match and consume are safe at the end of the
// input.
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
	case p.match(token.This):
		return &ast.This{Keyword: p.previous()}, nil
	case p.match(token.Super):
		return p.superExpression()
	case p.match(token.Identifier):
		return &ast.Variable{Name: p.previous()}, nil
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

// superExpression parses the rest of "super.name" after its "super" token. The
// word is only legal in this shape, so a bare "super" is a syntax error here; it
// is never a value on its own, which is also why it cannot be assigned to. The
// argument list of super.name() is not read here: the call loop above primary
// treats the result like any other callee.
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
