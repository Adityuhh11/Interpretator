package eval

import (
	"errors"

	"github.com/Adityuhh11/Interpretator/ast"
)

// Function is a function declared in the Lox program: a Callable that wraps the
// syntax node it came from. The node (package ast) stays pure data, and this type
// adds what only the running program has, so the syntax tree does not depend on
// the interpreter. It is used as a pointer, for the same reason as
// NativeFunction (D38).
type Function struct {
	declaration *ast.FunctionStmt
}

func newFunction(declaration *ast.FunctionStmt) *Function {
	return &Function{declaration: declaration}
}

// Arity is the number of declared parameters.
func (f *Function) Arity() int {
	return len(f.declaration.Params)
}

// Call runs the body in a new environment that holds the parameters. The
// environment is made per call, not per declaration, which is what lets a
// function call itself: each active call has its own parameters. The new
// environment is a child of the global scope for now, so a function sees globals
// but not the locals around its declaration; closures fix that (10.16).
//
// The body runs through executeBlock, the same code as a block, so a runtime
// error inside it puts the caller's environment back. The parameters and the
// body's own variables share one scope, so "var a" in the body with a parameter
// a replaces it, as redeclaring does anywhere else (D30).
//
// evaluateCall has already checked the count, so arguments has exactly one
// value per parameter. A return statement in the body arrives here as a
// *returnSignal error and becomes the call's value (D39); a body that ends
// without one gives nil.
func (f *Function) Call(interpreter *Interpreter, arguments []any) (any, error) {
	environment := NewEnclosedEnvironment(interpreter.globals)
	for index, parameter := range f.declaration.Params {
		environment.Define(parameter.Lexeme, arguments[index])
	}
	err := interpreter.executeBlock(f.declaration.Body, environment)
	var returned *returnSignal
	if errors.As(err, &returned) {
		return returned.value, nil
	}
	return nil, err
}

// String is what print shows for a function: its name, so "print f;" gives
// "<fn f>".
func (f *Function) String() string {
	return "<fn " + f.declaration.Name.Lexeme + ">"
}

// Compile-time check that *Function is a Callable.
var _ Callable = (*Function)(nil)
