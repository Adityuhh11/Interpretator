package eval

import "github.com/Adityuhh11/Interpretator/autograd"

func newValueNative() *NativeFunction {
	return NewNativeFunction(1, func(arguments []any) (any, error) {
		number, isNumber := arguments[0].(float64)
		if !isNumber {
			return nil, &nativeFailure{message: "Argument to value() must be a number."}
		}
		return autograd.New(number), nil
	})
}
