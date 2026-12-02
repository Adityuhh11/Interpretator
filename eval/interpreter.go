// Package eval is the last stage: it runs a resolved syntax tree.
package eval

import (
	"fmt"
	"io"
	"maps"
	"time"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/autograd"
)

type Interpreter struct {
	stdout      io.Writer
	globals     *Environment
	environment *Environment
	locals      map[ast.Expr]int
	callDepth   int
}

// A Go stack overflow is fatal and cannot be recovered, so runaway recursion must fail first.
const maxCallDepth = 1000

// NewInterpreter returns an Interpreter that prints to stdout and defines the
// natives clock(), which reads the time from now, value(x), tanh(v) and relu(v) for
// differentiable numbers (ADR-039), and len(xs) and range(n) for lists (ADR-042).
func NewInterpreter(stdout io.Writer, now func() time.Time) *Interpreter {
	globals := NewEnvironment()
	globals.Define("clock", newClock(now))
	globals.Define("value", newValueNative())
	globals.Define("tanh", newValueFunction("tanh", autograd.Tanh, (*autograd.Tensor).Tanh))
	globals.Define("relu", newValueFunction("relu", autograd.ReLU, (*autograd.Tensor).ReLU))
	globals.Define("sum", newTensorReduction("sum", (*autograd.Tensor).Sum))
	globals.Define("mean", newTensorReduction("mean", (*autograd.Tensor).Mean))
	globals.Define("len", newLenNative())
	globals.Define("range", newRangeNative())
	globals.Define("tensor", newTensorNative())
	globals.Define("column", newColumnNative())
	globals.Define("linspace", newLinspaceNative())
	globals.Define("randn", newRandnNative())
	return &Interpreter{stdout: stdout, globals: globals, environment: globals, locals: make(map[ast.Expr]int)}
}

func newClock(now func() time.Time) *NativeFunction {
	return NewNativeFunction(0, func([]any) (any, error) {
		return float64(now().UnixNano()) / float64(time.Second), nil
	})
}

// Interpret runs statements with the depths from resolver.Resolve, adding them to
// the ones from earlier calls. It stops at the first failure and returns a
// *RuntimeError, or the error from writing to stdout wrapped with %w.
func (i *Interpreter) Interpret(statements []ast.Stmt, locals map[ast.Expr]int) error {
	maps.Copy(i.locals, locals)
	return i.executeAll(statements)
}

func (i *Interpreter) executeAll(statements []ast.Stmt) error {
	for _, statement := range statements {
		if err := i.execute(statement); err != nil {
			return err
		}
	}
	return nil
}

func (i *Interpreter) executeBlock(statements []ast.Stmt, environment *Environment) error {
	previous := i.environment
	i.environment = environment
	defer func() { i.environment = previous }()
	return i.executeAll(statements)
}

func (i *Interpreter) executePrint(node *ast.PrintStmt) error {
	value, err := i.Evaluate(node.Expression)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(i.stdout, Stringify(value)); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

func (i *Interpreter) executeVar(node *ast.VarStmt) error {
	var value any
	if node.Initializer != nil {
		var err error
		value, err = i.Evaluate(node.Initializer)
		if err != nil {
			return err
		}
	}
	i.environment.Define(node.Name.Lexeme, value)
	return nil
}

func (i *Interpreter) executeIf(node *ast.IfStmt) error {
	condition, err := i.Evaluate(node.Condition)
	if err != nil {
		return err
	}
	if isTruthy(condition) {
		return i.execute(node.ThenBranch)
	}
	if node.ElseBranch != nil {
		return i.execute(node.ElseBranch)
	}
	return nil
}

func (i *Interpreter) executeWhile(node *ast.WhileStmt) error {
	for {
		condition, err := i.Evaluate(node.Condition)
		if err != nil {
			return err
		}
		if !isTruthy(condition) {
			return nil
		}
		if err := i.execute(node.Body); err != nil {
			return err
		}
	}
}

func (i *Interpreter) executeReturn(node *ast.ReturnStmt) error {
	var value any
	if node.Value != nil {
		var err error
		value, err = i.Evaluate(node.Value)
		if err != nil {
			return err
		}
	}
	return &returnSignal{value: value}
}

func (i *Interpreter) executeClass(node *ast.ClassStmt) error {
	superclass, err := i.evaluateSuperclass(node.Superclass)
	if err != nil {
		return err
	}
	closure := i.environment
	if superclass != nil {
		closure = NewEnclosedEnvironment(i.environment)
		closure.Define(ast.SuperName, superclass)
	}
	methods := make(map[string]*Function, len(node.Methods))
	for _, method := range node.Methods {
		methods[method.Name.Lexeme] = newFunction(method, closure, method.HasInitializerName())
	}
	i.environment.Define(node.Name.Lexeme, newClass(node.Name.Lexeme, superclass, methods))
	return nil
}

func (i *Interpreter) evaluateSuperclass(node *ast.Variable) (*Class, error) {
	if node == nil {
		return nil, nil
	}
	value, err := i.Evaluate(node)
	if err != nil {
		return nil, err
	}
	superclass, isClass := value.(*Class)
	if !isClass {
		return nil, &RuntimeError{Token: node.Name, Message: "Superclass must be a class."}
	}
	return superclass, nil
}

func (i *Interpreter) execute(statement ast.Stmt) error {
	switch node := statement.(type) {
	case *ast.ExpressionStmt:
		_, err := i.Evaluate(node.Expression)
		return err
	case *ast.PrintStmt:
		return i.executePrint(node)
	case *ast.VarStmt:
		return i.executeVar(node)
	case *ast.BlockStmt:
		return i.executeBlock(node.Statements, NewEnclosedEnvironment(i.environment))
	case *ast.IfStmt:
		return i.executeIf(node)
	case *ast.WhileStmt:
		return i.executeWhile(node)
	case *ast.ReturnStmt:
		return i.executeReturn(node)
	case *ast.ClassStmt:
		return i.executeClass(node)
	case *ast.FunctionStmt:
		i.environment.Define(node.Name.Lexeme, newFunction(node, i.environment, false))
		return nil
	default:
		panic(fmt.Sprintf("eval.Interpreter.execute: unknown statement %T", statement))
	}
}
