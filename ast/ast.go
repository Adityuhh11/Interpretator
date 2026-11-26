// Package ast defines the syntax tree the parser produces and the evaluator
// consumes. The nodes hold data only; operations over them live elsewhere.
package ast

import "github.com/Adityuhh11/Interpretator/token"

// Expr is any expression node. The unexported method closes the set: only this
// package can add node types, so a type switch over Expr knows every case.
type Expr interface {
	exprNode()
}

// Binary is "left operator right", for example 1 + 2.
type Binary struct {
	Left     Expr
	Operator token.Token
	Right    Expr
}

// Grouping is an expression in parentheses.
type Grouping struct {
	Expression Expr
}

// Literal is a number, string, true, false or nil. Value holds a float64, a
// string, a bool or nil.
type Literal struct {
	Value any
}

// Unary is "operator right", for example -x or !x.
type Unary struct {
	Operator token.Token
	Right    Expr
}

// Variable is a read of a variable, for example the a in a + 1.
type Variable struct {
	Name token.Token
}

// Assign is "name = value". It is an expression, so it has a value: the value
// that was assigned. That is why a = b = 1 works.
type Assign struct {
	Name  token.Token
	Value Expr
}

// Logical is "left and right" or "left or right". It has the same fields as
// Binary but is its own node (D33): it must not evaluate Right when Left already
// decides the result, so the evaluator treats it differently from Binary.
type Logical struct {
	Left     Expr
	Operator token.Token
	Right    Expr
}

func (*Binary) exprNode()   {}
func (*Grouping) exprNode() {}
func (*Literal) exprNode()  {}
func (*Unary) exprNode()    {}
func (*Variable) exprNode() {}
func (*Assign) exprNode()   {}
func (*Logical) exprNode()  {}

// Compile-time checks that every node is an Expr.
var (
	_ Expr = (*Binary)(nil)
	_ Expr = (*Grouping)(nil)
	_ Expr = (*Literal)(nil)
	_ Expr = (*Unary)(nil)
	_ Expr = (*Variable)(nil)
	_ Expr = (*Assign)(nil)
	_ Expr = (*Logical)(nil)
)
