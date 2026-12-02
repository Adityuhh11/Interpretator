// Package autograd is reverse-mode automatic differentiation on scalars. It imports
// nothing from the interpreter; only eval may import it.
package autograd

import (
	"errors"
	"math"
	"slices"
	"strconv"
)

var (
	// ErrDivisionByZero is returned by Div for a divisor of zero.
	ErrDivisionByZero = errors.New("division by zero")
	// ErrOverflow is returned when a result, a local derivative or a gradient is not
	// a finite number; a silent Inf or NaN would be a wrong answer.
	ErrOverflow = errors.New("number overflow")
)

// Value is a number that remembers how it was made, so Backward can tell how much
// the final result changes when it changes.
type Value struct {
	data    float64
	grad    float64
	parents []*Value
	// locals[i] is the derivative of this value with respect to parents[i], worked
	// out when the value was made, while its operands were at hand.
	locals []float64
}

// New returns a leaf holding data, which must be finite.
func New(data float64) *Value {
	return &Value{data: data}
}

// Data returns the number itself.
func (v *Value) Data() float64 { return v.data }

// Grad returns the derivative of the value Backward last ran on with respect to v;
// it is 0 until then.
func (v *Value) Grad() float64 { return v.grad }

// String prints the number the way the interpreter prints numbers.
func (v *Value) String() string {
	return "value(" + strconv.FormatFloat(v.data, 'f', -1, 64) + ")"
}

func isFinite(number float64) bool {
	return !math.IsInf(number, 0) && !math.IsNaN(number)
}

func operation(data float64, parents []*Value, locals ...float64) (*Value, error) {
	if notFinite(data) || slices.ContainsFunc(locals, notFinite) {
		return nil, ErrOverflow
	}
	return &Value{data: data, parents: parents, locals: locals}, nil
}

func notFinite(number float64) bool { return !isFinite(number) }

// Add returns a + b.
func Add(a, b *Value) (*Value, error) {
	return operation(a.data+b.data, []*Value{a, b}, 1, 1)
}

// Sub returns a - b.
func Sub(a, b *Value) (*Value, error) {
	return operation(a.data-b.data, []*Value{a, b}, 1, -1)
}

// Mul returns a * b.
func Mul(a, b *Value) (*Value, error) {
	return operation(a.data*b.data, []*Value{a, b}, b.data, a.data)
}

// Div returns a / b, or ErrDivisionByZero.
func Div(a, b *Value) (*Value, error) {
	if b.data == 0 {
		return nil, ErrDivisionByZero
	}
	quotient := a.data / b.data
	return operation(quotient, []*Value{a, b}, 1/b.data, -quotient/b.data)
}

// Tanh returns the hyperbolic tangent of a, whose derivative is 1 - tanh². It cannot
// overflow for a finite a, so it has no error.
func Tanh(a *Value) *Value {
	tanh := math.Tanh(a.data)
	return &Value{data: tanh, parents: []*Value{a}, locals: []float64{1 - tanh*tanh}}
}

// ReLU returns a if it is positive and 0 otherwise. At 0 the derivative is taken to be 0.
func ReLU(a *Value) *Value {
	if a.data > 0 {
		return &Value{data: a.data, parents: []*Value{a}, locals: []float64{1}}
	}
	return &Value{parents: []*Value{a}, locals: []float64{0}}
}

// Backward sets v's gradient to 1 and every other gradient in v's graph to the
// derivative of v with respect to it. A value used twice receives both shares.
// Gradients are reset first, so calling it again gives the same answer. It returns
// ErrOverflow if any gradient is not finite.
func (v *Value) Backward() error {
	order := v.dependencies()
	for _, node := range order {
		node.grad = 0
	}
	v.grad = 1
	for _, node := range slices.Backward(order) {
		for index, parent := range node.parents {
			parent.grad += node.locals[index] * node.grad
		}
	}
	if slices.ContainsFunc(order, func(node *Value) bool { return notFinite(node.grad) }) {
		return ErrOverflow
	}
	return nil
}

// dependencies returns v and everything it is made of, each once, with every value
// after the values it is made of (a topological order). It is iterative because a
// loop in a Lox program can build a chain deeper than the Go stack allows.
func (v *Value) dependencies() []*Value {
	type visit struct {
		node *Value
		next int
	}
	var order []*Value
	seen := map[*Value]bool{v: true}
	stack := []visit{{node: v}}
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.next == len(top.node.parents) {
			order = append(order, top.node)
			stack = stack[:len(stack)-1]
			continue
		}
		parent := top.node.parents[top.next]
		top.next++
		if !seen[parent] {
			seen[parent] = true
			stack = append(stack, visit{node: parent})
		}
	}
	return order
}
