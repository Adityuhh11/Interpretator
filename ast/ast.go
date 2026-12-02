// Package ast defines the syntax tree that the parser builds and the resolver and
// interpreter read. Nodes are plain data; no stage changes them.
package ast

import "github.com/Adityuhh11/Interpretator/token"

type Expr interface {
	exprNode()
}

type Binary struct {
	Left     Expr
	Operator token.Token
	Right    Expr
}

type Grouping struct {
	Expression Expr
}

type Literal struct {
	Value any
}

type Unary struct {
	Operator token.Token
	Right    Expr
}

type Variable struct {
	Name token.Token
}

type Assign struct {
	Name  token.Token
	Value Expr
}

type Logical struct {
	Left     Expr
	Operator token.Token
	Right    Expr
}

type Call struct {
	Callee    Expr
	Paren     token.Token
	Arguments []Expr
}

// Lambda is "fun (params) { body }" used as an expression. Function.Name is empty.
type Lambda struct {
	Keyword  token.Token
	Function *FunctionStmt
}

// ListLiteral is "[a, b]"; Bracket is the opening bracket.
type ListLiteral struct {
	Bracket  token.Token
	Elements []Expr
}

// Index is "object[index]"; Bracket is the opening bracket, where errors are reported.
type Index struct {
	Object  Expr
	Bracket token.Token
	Index   Expr
}

type Get struct {
	Object Expr
	Name   token.Token
}

type Set struct {
	Object Expr
	Name   token.Token
	Value  Expr
}

type This struct {
	Keyword token.Token
}

const ThisName = "this"

type Super struct {
	Keyword token.Token
	Method  token.Token
}

const SuperName = "super"

func (*Binary) exprNode()      {}
func (*Grouping) exprNode()    {}
func (*Literal) exprNode()     {}
func (*Unary) exprNode()       {}
func (*Variable) exprNode()    {}
func (*Assign) exprNode()      {}
func (*Logical) exprNode()     {}
func (*Call) exprNode()        {}
func (*Lambda) exprNode()      {}
func (*ListLiteral) exprNode() {}
func (*Index) exprNode()       {}
func (*Get) exprNode()         {}
func (*Set) exprNode()         {}
func (*This) exprNode()        {}
func (*Super) exprNode()       {}

var (
	_ Expr = (*Binary)(nil)
	_ Expr = (*Grouping)(nil)
	_ Expr = (*Literal)(nil)
	_ Expr = (*Unary)(nil)
	_ Expr = (*Variable)(nil)
	_ Expr = (*Assign)(nil)
	_ Expr = (*Logical)(nil)
	_ Expr = (*Call)(nil)
	_ Expr = (*Lambda)(nil)
	_ Expr = (*ListLiteral)(nil)
	_ Expr = (*Index)(nil)
	_ Expr = (*Get)(nil)
	_ Expr = (*Set)(nil)
	_ Expr = (*This)(nil)
	_ Expr = (*Super)(nil)
)
