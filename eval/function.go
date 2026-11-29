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
//
// closure is the environment that was current when the declaration ran. Together
// with the declaration it is a closure: the function can keep reading and
// changing those variables after the code that declared them has finished.
//
// isInitializer is true for the method called init of a class. It is a flag set
// when the class is declared, and not a test of the name at every call, so a plain
// function that happens to be named init is not an initializer. An initializer
// always gives back its instance (see Call).
type Function struct {
	declaration   *ast.FunctionStmt
	closure       *Environment
	isInitializer bool
}

func newFunction(declaration *ast.FunctionStmt, closure *Environment, isInitializer bool) *Function {
	return &Function{declaration: declaration, closure: closure, isInitializer: isInitializer}
}

// Arity is the number of declared parameters.
func (f *Function) Arity() int {
	return len(f.declaration.Params)
}

// Call runs the body in a new environment that holds the parameters. The
// environment is made per call, not per declaration, which is what lets a
// function call itself: each active call has its own parameters. The new
// environment is a child of the closure, the environment of the declaration, not
// of the caller's: variables are found where the function was written, not where
// it happens to be called from. The closure is held by reference, not copied, so
// the function also sees later changes to those variables, and its own name,
// which the declaration defined in that same environment.
//
// The body runs through executeBlock, the same code as a block, so a runtime
// error inside it puts the caller's environment back. The parameters and the
// body's own variables share one scope, and the resolver builds the same single
// scope (resolveFunction), so "var a" in the body with a parameter a is rejected
// before the program runs (D52).
//
// evaluateCall has already checked the count, so arguments has exactly one
// value per parameter. A return statement in the body arrives here as a
// *returnSignal error and becomes the call's value (D39); a body that ends
// without one gives nil.
//
// An initializer is the exception: whichever way its body ends, by a bare
// "return;" or by running off the end, the call gives back the instance. The
// resolver has already rejected "return value;" in an initializer. The instance
// is read from "this" in the closure, which bind made, so an initializer must
// only ever be run after bind.
func (f *Function) Call(interpreter *Interpreter, arguments []any) (any, error) {
	environment := NewEnclosedEnvironment(f.closure)
	for index, parameter := range f.declaration.Params {
		environment.Define(parameter.Lexeme, arguments[index])
	}
	err := interpreter.executeBlock(f.declaration.Body, environment)
	var returned *returnSignal
	switch {
	case errors.As(err, &returned):
		if f.isInitializer {
			return f.closure.GetAt(0, ast.ThisName), nil
		}
		return returned.value, nil
	case err != nil:
		return nil, err
	case f.isInitializer:
		return f.closure.GetAt(0, ast.ThisName), nil
	}
	return nil, nil
}

// bind returns a copy of the method that has an instance to call "this". The copy
// has the same declaration, so it runs the same code, and its closure is a new
// environment, holding "this", inside the old closure. Reading a method from an
// instance does this each time, which is why a method keeps its instance when it
// is stored in a variable or copied to another object: the instance is fixed when
// the method is read, not when it is called. The resolver counts this environment
// as the scope that holds "this" (resolveClass); the two must change together.
func (f *Function) bind(instance *Instance) *Function {
	environment := NewEnclosedEnvironment(f.closure)
	environment.Define(ast.ThisName, instance)
	return newFunction(f.declaration, environment, f.isInitializer)
}

// String is what print shows for a function: its name, so "print f;" gives
// "<fn f>".
func (f *Function) String() string {
	return "<fn " + f.declaration.Name.Lexeme + ">"
}

// Compile-time check that *Function is a Callable.
var _ Callable = (*Function)(nil)
