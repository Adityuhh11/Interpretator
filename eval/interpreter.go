package eval

import (
	"fmt"
	"io"
	"maps"
	"time"

	"github.com/Adityuhh11/Interpretator/ast"
)

// Interpreter runs statements. It owns the output stream, so a test can pass
// in a buffer instead of the real console, and the environment that holds the
// variables (D29).
type Interpreter struct {
	stdout io.Writer
	// globals is the outermost environment. A variable use the resolver left out
	// of its table is a global and is looked up here by name; environment is
	// where the running code is, which is globals at top level.
	globals     *Environment
	environment *Environment
	// locals is the resolver's table: for each variable use that refers to a
	// local, how many environments out its variable is (D45, D47).
	locals map[ast.Expr]int
	// callDepth is the number of calls that are running right now. It is mutable
	// state like environment, and for the same reason it lives on the interpreter
	// (D28): evaluateCall changes it on the way in and back on the way out.
	callDepth int
}

// maxCallDepth is the most calls that may be running at once. Every Lox call
// uses several Go stack frames, and a Go program that runs out of stack ends
// with a fatal error that cannot be recovered, so a runaway recursion has to
// become a runtime error before that happens (D41). 1000 is far below the Go
// limit and far above what a sensible program needs.
const maxCallDepth = 1000

// NewInterpreter returns an Interpreter that prints to stdout and starts with
// one variable: clock, a native function that reads now. The clock is a
// parameter so a test can hand in a fixed time and a run of the real binary can
// hand in time.Now (D42); nothing in the interpreter calls time.Now itself.
func NewInterpreter(stdout io.Writer, now func() time.Time) *Interpreter {
	globals := NewEnvironment()
	globals.Define("clock", newClock(now))
	return &Interpreter{stdout: stdout, globals: globals, environment: globals, locals: make(map[ast.Expr]int)}
}

// newClock is the native behind clock(): the time as seconds since the Unix
// epoch, with the fraction, so a Lox program can measure how long something
// took by subtracting two readings. Dividing by time.Second (one second as a
// number of nanoseconds) turns nanoseconds into seconds without a magic 1e9.
func newClock(now func() time.Time) *NativeFunction {
	return NewNativeFunction(0, func([]any) (any, error) {
		return float64(now().UnixNano()) / float64(time.Second), nil
	})
}

// Interpret runs statements in order and stops at the first failure. What was
// printed before the failure stays printed. The error is a *RuntimeError, or the
// write error from stdout wrapped with %w (D31).
//
// locals is what resolver.Resolve returned for the same statements (D46). It is
// added to the depths the interpreter already has instead of replacing them, so a
// function made by an earlier call still finds its variables when a later call
// runs it. The keys are node pointers, so two programs never collide. Without
// it every variable would be looked up as a global.
//
// A "return" outside every function is rejected by the resolver, so it never
// gets here; if a caller skips the resolver, the *returnSignal comes back as the
// error.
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

// executeBlock runs statements with environment as the current one, then puts
// the previous one back. The restore is deferred so it also happens when a
// statement fails: otherwise a runtime error inside a block would leave the
// interpreter stuck in the inner scope.
//
// The current environment is a mutable field, as in the book (D28). Passing the
// environment down as a parameter would avoid the swap, at the price of an extra
// parameter on every method.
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
	// Without an initializer the variable is nil (D30).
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

// executeIf runs exactly one branch, or none. The branch that is not taken is
// never executed, so its side effects and its runtime errors never happen: this
// is the one place where a statement's subtree may be skipped on purpose.
func (i *Interpreter) executeIf(node *ast.IfStmt) error {
	condition, err := i.Evaluate(node.Condition)
	if err != nil {
		return err
	}
	if isTruthy(condition) {
		return i.execute(node.ThenBranch)
	}
	// ElseBranch is nil when the source has no else (see ast.IfStmt).
	if node.ElseBranch != nil {
		return i.execute(node.ElseBranch)
	}
	return nil
}

// executeWhile tests the condition before every run of the body, including the
// first, so the body may run zero times. The condition is evaluated inside the
// loop (not in a Go loop header) because evaluating it can fail, and the error
// must end the loop. A program whose condition never becomes falsey never
// returns from here; the interpreter has no step limit (D36).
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

// executeReturn evaluates the value, if there is one, and hands it up as a
// *returnSignal. A bare "return;" returns nil, the same as falling off the end of
// the body. A failing value is an ordinary error and no signal is sent.
func (i *Interpreter) executeReturn(node *ast.ReturnStmt) error {
	// Without a value the result stays nil, which is also what a function that
	// never returns gives.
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

// executeClass binds the class name in the current scope, like a function
// declaration does, so a class declared in a block belongs to that block. Each
// method becomes a function that keeps an environment as its closure, as a "fun"
// declaration there would: the current one for a plain class, and for a subclass
// one more environment between that and the methods, which holds "super". The
// superclass is evaluated first, before anything of the new class exists.
//
// The name is defined once, after the class exists. The book defines it as nil
// first and assigns after, so that methods can name their own class; here a
// method body runs only when it is called, long after the name is defined, and
// the environment it looks in is held by reference, so one Define is enough
// (D62, pinned by the "makes an instance of its own class" cases).
func (i *Interpreter) executeClass(node *ast.ClassStmt) error {
	superclass, err := i.evaluateSuperclass(node.Superclass)
	if err != nil {
		return err
	}
	// The methods of a subclass close over one more environment than a plain
	// class's, between the one where the class is written and the one that bind
	// makes for "this". It holds "super", and is made once here because the
	// superclass is fixed by the declaration. It is a local value and i.environment
	// is not touched: the class name below is defined where the class is written,
	// not inside this environment. The resolver builds the same scope.
	closure := i.environment
	if superclass != nil {
		closure = NewEnclosedEnvironment(i.environment)
		closure.Define(ast.SuperName, superclass)
	}
	methods := make(map[string]*Function, len(node.Methods))
	for _, method := range node.Methods {
		isInitializer := method.Name.Lexeme == ast.InitializerName
		methods[method.Name.Lexeme] = newFunction(method, closure, isInitializer)
	}
	i.environment.Define(node.Name.Lexeme, newClass(node.Name.Lexeme, superclass, methods))
	return nil
}

// evaluateSuperclass evaluates the name after "<" and checks that it holds a
// class. It returns nil, with no error, for a class that has no "<" clause. The
// name is an ordinary variable read, so it can hold any value, and what a
// variable holds is only known while the program runs: that is why this check is
// here and not in the resolver. The error is at the superclass name.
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
		// The value is thrown away; only the effect and the error matter.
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
		// Only the function value is made here; the body runs at each call. The
		// name is defined in the current scope, so a function declared in a block
		// belongs to that block, and the function keeps that scope as its closure.
		i.environment.Define(node.Name.Lexeme, newFunction(node, i.environment, false))
		return nil
	default:
		// Only a bug can reach this, never the user's program. See ADR-005.
		panic(fmt.Sprintf("eval.Interpreter.execute: unknown statement %T", statement))
	}
}
