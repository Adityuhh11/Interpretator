package eval_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/Adityuhh11/Interpretator/eval"
)

// Exercise 10.5. These tests build NativeFunctions with plain Go functions, so no
// test double is needed: the function under test is the real code, only its
// body is chosen by the test.

func TestNativeFunctionArity(t *testing.T) {
	tests := []struct {
		name  string
		arity int
		want  int
	}{
		{name: "given arity 0, reports 0", arity: 0, want: 0},
		{name: "given arity 2, reports 2", arity: 2, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			native := eval.NewNativeFunction(tt.arity, nil)
			if got := native.Arity(); got != tt.want {
				t.Errorf("Arity() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestNativeFunctionCall(t *testing.T) {
	failure := errors.New("native failed")
	echo := func(arguments []any) (any, error) { return arguments, nil }
	fail := func([]any) (any, error) { return nil, failure }
	answer := func([]any) (any, error) { return 42.0, nil }

	tests := []struct {
		name      string
		function  func([]any) (any, error)
		arguments []any
		want      any
		wantErr   error
	}{
		{name: "given a function returning a value, returns that value", function: answer, want: 42.0},
		{name: "given arguments, passes them to the function in order", function: echo, arguments: []any{1.0, "two"}, want: []any{1.0, "two"}},
		{name: "given a function returning an error, returns that error unchanged", function: fail, wantErr: failure},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := eval.NewNativeFunction(len(tt.arguments), tt.function).Call(nil, tt.arguments)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Call() error = %v, want %v", err, tt.wantErr)
			}
			if !equalValues(got, tt.want) {
				t.Errorf("Call() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

// equalValues compares two Lox values; the only slice a test returns is the
// argument list echoed back by a native function.
func equalValues(got, want any) bool {
	gotSlice, gotIsSlice := got.([]any)
	wantSlice, wantIsSlice := want.([]any)
	if gotIsSlice || wantIsSlice {
		return gotIsSlice && wantIsSlice && slices.Equal(gotSlice, wantSlice)
	}
	return got == want
}

// Exercise 10.5 (ADR-023). Values are compared with == on any. Comparing two
// structs that hold a func field would panic at run time, so a NativeFunction
// must be handed around as a pointer; this pins that, and that two natives are
// equal only when they are the same one.
func TestNativeFunctionEquality(t *testing.T) {
	first := eval.NewNativeFunction(0, nil)
	second := eval.NewNativeFunction(0, nil)

	tests := []struct {
		name        string
		left, right any
		want        bool
	}{
		{name: "given the same native twice, is equal", left: first, right: first, want: true},
		{name: "given two natives built the same way, is not equal", left: first, right: second, want: false},
		{name: "given a native and nil, is not equal", left: first, right: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.left == tt.right; got != tt.want {
				t.Errorf("left == right is %v, want %v", got, tt.want)
			}
		})
	}
}
