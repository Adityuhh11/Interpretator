package ast

import "github.com/Adityuhh11/Interpretator/token"

// Stmt is any statement node. A statement is run for its effect and has no
// value, so it is a separate interface from Expr (ADR-014): the compiler rejects a
// statement where an expression is expected, and the other way round.
//
// The nodes carry a Stmt suffix because ast.Print is already a function and Go
// does not allow a function and a type with the same name in one package.
type Stmt interface {
	stmtNode()
}

// ExpressionStmt is an expression followed by a semicolon, for example
// "a = 1;". The value is thrown away; only the effect matters.
type ExpressionStmt struct {
	Expression Expr
}

// PrintStmt is "print expression;". It writes the value of the expression.
type PrintStmt struct {
	Expression Expr
}

// VarStmt declares a variable. Initializer is nil when the source has no
// "= value" part, as in "var a;". It must be a nil interface, never a typed nil
// pointer, so that "Initializer == nil" is the test for "no initializer".
type VarStmt struct {
	Name        token.Token
	Initializer Expr
}

// BlockStmt is zero or more statements in braces. It opens a new scope.
type BlockStmt struct {
	Statements []Stmt
}

// IfStmt runs ThenBranch when Condition is truthy, otherwise ElseBranch. The
// branches are single statements; braces make a BlockStmt when there are several.
// ElseBranch is nil when the source has no "else", and like VarStmt.Initializer it
// must be a nil interface, never a typed nil pointer.
type IfStmt struct {
	Condition  Expr
	ThenBranch Stmt
	ElseBranch Stmt
}

// WhileStmt runs Body again and again for as long as Condition is truthy. The
// condition is tested before every run, including the first, so the body may
// never run at all.
type WhileStmt struct {
	Condition Expr
	Body      Stmt
}

// FunctionStmt is "fun name(params) { body }". It is the syntax only: running it
// makes a function value and binds it to Name (eval.Function wraps this node).
// Params are the parameter names as tokens, so errors can point at them. Body is
// the plain statement list of the braces, not a BlockStmt: a call opens the
// function's scope itself, with the parameters already defined in it.
type FunctionStmt struct {
	Name   token.Token
	Params []token.Token
	Body   []Stmt
}

// ReturnStmt is "return value;" or "return;". Keyword is the "return" token, kept
// for error positions. Value is nil when the source has no value, and like
// VarStmt.Initializer it must be a nil interface, never a typed nil pointer.
type ReturnStmt struct {
	Keyword token.Token
	Value   Expr
}

// ClassStmt is "class Name { methods }" or "class Name < Superclass { methods }".
// Methods reuse FunctionStmt: inside a class body a method is written like a
// function without the "fun" keyword, and it has the same name, parameters and
// body. They are pointers, as every node is (ADR-004), so the resolver and the
// interpreter can refer to the very same node.
//
// Superclass is nil when the source has no "<" clause. There is no root class, so
// such a class simply has no superclass (ADR-036). It is a *Variable and not a bare
// token because the name is read like any variable: the resolver gives it a depth
// when the superclass is a local, and the interpreter evaluates it (ADR-036). It is
// the concrete pointer type and not Expr on purpose, so a missing superclass is a
// plain nil and cannot be a typed nil inside an interface.
type ClassStmt struct {
	Name       token.Token
	Superclass *Variable
	Methods    []*FunctionStmt
}

// InitializerName is the name of the method that sets up a new instance. A class
// call runs the method with this name, if there is one, and the resolver gives it
// its own rules for "return". The name is part of the language, so it is defined
// once here, next to the node whose methods it names, for both to use.
const InitializerName = "init"

// HasInitializerName reports whether the function is called init. It checks the
// name only: a "fun init" outside a class has the name but is not an initializer,
// so a caller that walks the methods of a class is the one that knows what the
// answer means.
func (f *FunctionStmt) HasInitializerName() bool {
	return f.Name.Lexeme == InitializerName
}

func (*ExpressionStmt) stmtNode() {}
func (*PrintStmt) stmtNode()      {}
func (*VarStmt) stmtNode()        {}
func (*BlockStmt) stmtNode()      {}
func (*IfStmt) stmtNode()         {}
func (*WhileStmt) stmtNode()      {}
func (*FunctionStmt) stmtNode()   {}
func (*ReturnStmt) stmtNode()     {}
func (*ClassStmt) stmtNode()      {}

// Compile-time checks that every node is a Stmt. There is no node for "for": the
// parser desugars it into the nodes above (ADR-020).
var (
	_ Stmt = (*ExpressionStmt)(nil)
	_ Stmt = (*PrintStmt)(nil)
	_ Stmt = (*VarStmt)(nil)
	_ Stmt = (*BlockStmt)(nil)
	_ Stmt = (*IfStmt)(nil)
	_ Stmt = (*WhileStmt)(nil)
	_ Stmt = (*FunctionStmt)(nil)
	_ Stmt = (*ReturnStmt)(nil)
	_ Stmt = (*ClassStmt)(nil)
)
