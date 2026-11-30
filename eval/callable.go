package eval

import "fmt"

// Callable is a Lox value that a call expression can run: user functions,
// native functions and classes. It is defined here, in the package that calls values, and not
// next to the types that implement it (ADR-023).
//
// It embeds fmt.Stringer so the compiler rejects a callable that forgot its
// String method: whatever a program can call, it can also print.
type Callable interface {
	fmt.Stringer
	// Arity is the number of arguments the callable takes. evaluateCall checks it
	// once, before Call, so Call may rely on getting exactly that many.
	Arity() int
	// Call runs the callable with already evaluated arguments. interpreter is the
	// one that is running the call: a user function needs it to run its body.
	Call(interpreter *Interpreter, arguments []any) (any, error)
}

// NativeFunction is a function implemented in Go and visible to Lox programs,
// like clock. It is always used through a pointer (ADR-023): Lox values are
// compared with == on any, and comparing a struct that holds a func field
// panics at run time, while comparing pointers never does and means "the same
// function".
type NativeFunction struct {
	arity int
	call  func(arguments []any) (any, error)
}

// NewNativeFunction returns a NativeFunction that takes arity arguments and runs
// call with them. The arguments are already evaluated and counted by the time
// call runs. The body takes no *Interpreter: no native needs it yet, and a
// native that does can be given one when it exists.
func NewNativeFunction(arity int, call func(arguments []any) (any, error)) *NativeFunction {
	return &NativeFunction{arity: arity, call: call}
}

// Arity returns the number of arguments the function takes.
func (f *NativeFunction) Arity() int {
	return f.arity
}

// Call runs the Go function. The interpreter is not needed (see
// NewNativeFunction), so it is ignored.
func (f *NativeFunction) Call(_ *Interpreter, arguments []any) (any, error) {
	return f.call(arguments)
}

// String is what print shows for a native function. It has no name here, as in
// the book: every native prints the same.
func (f *NativeFunction) String() string {
	return "<native fn>"
}

// Compile-time check that *NativeFunction is a Callable.
var _ Callable = (*NativeFunction)(nil)
