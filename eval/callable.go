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

var _ Callable = (*NativeFunction)(nil)
