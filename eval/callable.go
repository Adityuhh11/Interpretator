package eval

import "fmt"

type Callable interface {
	fmt.Stringer
	Arity() int
	Call(interpreter *Interpreter, arguments []any) (any, error)
}

// Always used as a pointer: == on a struct holding a func panics at run time.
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
