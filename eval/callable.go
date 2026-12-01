package eval

import "fmt"

// Callable is any Lox value a call expression can run: functions, natives and
// classes. The caller checks the argument count against Arity before Call.
type Callable interface {
	fmt.Stringer
	Arity() int
	Call(interpreter *Interpreter, arguments []any) (any, error)
}

// NativeFunction is always used as a pointer: == on a struct holding a func panics at run time.
type NativeFunction struct {
	arity int
	call  func(arguments []any) (any, error)
}

func NewNativeFunction(arity int, call func(arguments []any) (any, error)) *NativeFunction {
	return &NativeFunction{arity: arity, call: call}
}

func (f *NativeFunction) Arity() int {
	return f.arity
}

func (f *NativeFunction) Call(_ *Interpreter, arguments []any) (any, error) {
	return f.call(arguments)
}

func (f *NativeFunction) String() string {
	return "<native fn>"
}

// nativeFailure is how a native reports a mistake in the Lox program that called it.
// A native has no token, so evaluateCall reports it at the call's closing parenthesis.
type nativeFailure struct {
	message string
}

func (f *nativeFailure) Error() string {
	return f.message
}

var _ Callable = (*NativeFunction)(nil)
