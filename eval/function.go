package eval

import (
	"errors"

	"github.com/Adityuhh11/Interpretator/ast"
)

type Function struct {
	declaration   *ast.FunctionStmt
	closure       *Environment
	isInitializer bool
}

func newFunction(declaration *ast.FunctionStmt, closure *Environment, isInitializer bool) *Function {
	return &Function{declaration: declaration, closure: closure, isInitializer: isInitializer}
}

func (f *Function) Arity() int {
	return len(f.declaration.Params)
}

func (f *Function) Call(interpreter *Interpreter, arguments []any) (any, error) {
	environment := NewEnclosedEnvironment(f.closure)
	for index, parameter := range f.declaration.Params {
		environment.Define(parameter.Lexeme, arguments[index])
	}
	err := interpreter.executeBlock(f.declaration.Body, environment)
	var returned *returnSignal
	if err != nil && !errors.As(err, &returned) {
		return nil, err
	}
	if f.isInitializer {
		// The instance comes from the scope bind made, so an initializer only works after bind.
		return f.closure.GetAt(0, ast.ThisName), nil
	}
	if returned != nil {
		return returned.value, nil
	}
	return nil, nil
}

// bind makes the scope that holds "this"; resolveMethods in the resolver must build the same one.
func (f *Function) bind(instance *Instance) *Function {
	environment := NewEnclosedEnvironment(f.closure)
	environment.Define(ast.ThisName, instance)
	return newFunction(f.declaration, environment, f.isInitializer)
}

func (f *Function) String() string {
	if f.declaration.Name.Lexeme == "" {
		return "<fn>"
	}
	return "<fn " + f.declaration.Name.Lexeme + ">"
}

var _ Callable = (*Function)(nil)
