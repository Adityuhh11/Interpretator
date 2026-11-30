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
// Binary but is its own node (ADR-019): it must not evaluate Right when Left already
// decides the result, so the evaluator treats it differently from Binary.
type Logical struct {
	Left     Expr
	Operator token.Token
	Right    Expr
}

// Call is "callee(arguments)", for example f(1, 2) or makeCounter()(). Callee is
// any expression, not just a name, because it only has to evaluate to something
// callable. Paren is the closing ")": runtime errors about the call are reported
// at it, since a callee can span several lines and the ")" is where the call
// happens. Arguments is empty (possibly nil) for a call like f().
type Call struct {
	Callee    Expr
	Paren     token.Token
	Arguments []Expr
}

// Get is "object.name", a read of a property, for example bagel.flavor. Object is
// any expression, so a.b.c is a Get whose Object is the Get a.b. Name is only
// text to look up on the value Object produces; it is not a variable and the
// resolver never gives it a depth.
type Get struct {
	Object Expr
	Name   token.Token
}

// Set is "object.name = value", a write to a field. It is made from a Get when
// the parser finds an "=" after it. Like Assign it is an expression whose value
// is the value that was assigned.
type Set struct {
	Object Expr
	Name   token.Token
	Value  Expr
}

// This is the word "this" inside a method. Keyword is the "this" token, kept for
// the resolver's error position and as the name it is looked up by: "this" is
// resolved like a local variable that every method has.
type This struct {
	Keyword token.Token
}

// ThisName is the name under which a method finds its instance. The resolver
// declares it in the scope around the methods and Function.bind defines it in the
// environment it makes at run time; the two must use the same name, so it is
// defined once here, next to the node that is looked up by it.
const ThisName = "this"

// Super is "super.method", a method looked up in the superclass of the class whose
// body contains the word. Keyword is the "super" token, kept for the resolver's
// error position and as the name it is looked up by, like This. Method is only
// text to look up, like Get.Name, never a variable. A call such as super.f() is
// a Call whose Callee is a Super, so the argument list is not part of this node.
type Super struct {
	Keyword token.Token
	Method  token.Token
}

// SuperName is the name under which a method finds its superclass. The resolver
// declares it in the scope around the "this" scope of a subclass and the
// interpreter defines it when the class is declared; the two must use the same
// name, so it is defined once here, next to ThisName (ADR-037).
const SuperName = "super"

func (*Binary) exprNode()   {}
func (*Grouping) exprNode() {}
func (*Literal) exprNode()  {}
func (*Unary) exprNode()    {}
func (*Variable) exprNode() {}
func (*Assign) exprNode()   {}
func (*Logical) exprNode()  {}
func (*Call) exprNode()     {}
func (*Get) exprNode()      {}
func (*Set) exprNode()      {}
func (*This) exprNode()     {}
func (*Super) exprNode()    {}

// Compile-time checks that every node is an Expr.
var (
	_ Expr = (*Binary)(nil)
	_ Expr = (*Grouping)(nil)
	_ Expr = (*Literal)(nil)
	_ Expr = (*Unary)(nil)
	_ Expr = (*Variable)(nil)
	_ Expr = (*Assign)(nil)
	_ Expr = (*Logical)(nil)
	_ Expr = (*Call)(nil)
	_ Expr = (*Get)(nil)
	_ Expr = (*Set)(nil)
	_ Expr = (*This)(nil)
	_ Expr = (*Super)(nil)
)
