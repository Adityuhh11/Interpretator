package autograd_test

import (
	"errors"
	"math"
	"testing"

	"github.com/Adityuhh11/Interpretator/autograd"
)

const (
	finiteDifferenceStep = 1e-6
	tolerance            = 1e-6
)

func closeTo(got, want float64) bool {
	return math.Abs(got-want) <= tolerance*math.Max(1, math.Abs(want))
}

// must unwraps a result that the test has chosen so that it cannot fail. It takes
// t first and the call second because Go cannot pass t next to a two-valued call.
func must(t *testing.T) func(*autograd.Value, error) *autograd.Value {
	return func(value *autograd.Value, err error) *autograd.Value {
		t.Helper()
		if err != nil {
			t.Fatalf("building the expression failed: %v", err)
		}
		return value
	}
}

// expression builds the same graph from the leaves it is given.
type expression func(t *testing.T, inputs []*autograd.Value) *autograd.Value

func binary(operation func(a, b *autograd.Value) (*autograd.Value, error)) expression {
	return func(t *testing.T, inputs []*autograd.Value) *autograd.Value {
		value, err := operation(inputs[0], inputs[1])
		return must(t)(value, err)
	}
}

func unary(operation func(a *autograd.Value) *autograd.Value) expression {
	return func(_ *testing.T, inputs []*autograd.Value) *autograd.Value {
		return operation(inputs[0])
	}
}

func leaves(points []float64) []*autograd.Value {
	inputs := make([]*autograd.Value, len(points))
	for index, point := range points {
		inputs[index] = autograd.New(point)
	}
	return inputs
}

func evaluateAt(t *testing.T, build expression, points []float64) float64 {
	t.Helper()
	return build(t, leaves(points)).Data()
}

// finiteDifference is the oracle: it needs only the forward value, so it shares no
// code with the backward pass it checks.
func finiteDifference(t *testing.T, build expression, points []float64, index int) float64 {
	t.Helper()
	above := append([]float64(nil), points...)
	below := append([]float64(nil), points...)
	above[index] += finiteDifferenceStep
	below[index] -= finiteDifferenceStep
	return (evaluateAt(t, build, above) - evaluateAt(t, build, below)) / (2 * finiteDifferenceStep)
}

func neuron(t *testing.T, inputs []*autograd.Value) *autograd.Value {
	product1 := must(t)(autograd.Mul(inputs[0], inputs[1]))
	product2 := must(t)(autograd.Mul(inputs[2], inputs[3]))
	sum := must(t)(autograd.Add(product1, product2))
	biased := must(t)(autograd.Add(sum, inputs[4]))
	return autograd.Tanh(biased)
}

func TestNewLeaf(t *testing.T) {
	tests := []struct {
		name     string
		data     float64
		wantText string
	}{
		{name: "given a whole number, then it prints without a decimal point", data: 3, wantText: "value(3)"},
		{name: "given a fraction, then it prints the shortest exact form", data: -0.25, wantText: "value(-0.25)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			leaf := autograd.New(tt.data)

			if leaf.Data() != tt.data {
				t.Errorf("Data() = %v, want %v", leaf.Data(), tt.data)
			}
			if leaf.Grad() != 0 {
				t.Errorf("Grad() = %v, want 0 before Backward", leaf.Grad())
			}
			if leaf.String() != tt.wantText {
				t.Errorf("String() = %q, want %q", leaf.String(), tt.wantText)
			}
		})
	}
}

func TestForwardValues(t *testing.T) {
	tests := []struct {
		name   string
		build  expression
		points []float64
		want   float64
	}{
		{name: "given 2 and 3, then Add is 5", build: binary(autograd.Add), points: []float64{2, 3}, want: 5},
		{name: "given 2 and 3, then Sub is -1", build: binary(autograd.Sub), points: []float64{2, 3}, want: -1},
		{name: "given 2 and 3, then Mul is 6", build: binary(autograd.Mul), points: []float64{2, 3}, want: 6},
		{name: "given 3 and 2, then Div is 1.5", build: binary(autograd.Div), points: []float64{3, 2}, want: 1.5},
		{name: "given 0, then Tanh is 0", build: unary(autograd.Tanh), points: []float64{0}, want: 0},
		{name: "given 1, then Tanh is math.Tanh(1)", build: unary(autograd.Tanh), points: []float64{1}, want: math.Tanh(1)},
		{name: "given 2, then ReLU is 2", build: unary(autograd.ReLU), points: []float64{2}, want: 2},
		{name: "given -2, then ReLU is 0", build: unary(autograd.ReLU), points: []float64{-2}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evaluateAt(t, tt.build, tt.points); got != tt.want {
				t.Errorf("Data() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBackwardMatchesAnalyticGradients(t *testing.T) {
	tests := []struct {
		name   string
		build  expression
		points []float64
		want   []float64
	}{
		{name: "given a + b, then both gradients are 1", build: binary(autograd.Add), points: []float64{2, 3}, want: []float64{1, 1}},
		{name: "given a - b, then the gradients are 1 and -1", build: binary(autograd.Sub), points: []float64{2, 3}, want: []float64{1, -1}},
		{name: "given a * b, then each gradient is the other operand", build: binary(autograd.Mul), points: []float64{2, 3}, want: []float64{3, 2}},
		{name: "given a / b, then the gradients are 1/b and -a/b squared", build: binary(autograd.Div), points: []float64{3, 2}, want: []float64{0.5, -0.75}},
		{name: "given tanh(0), then the gradient is 1", build: unary(autograd.Tanh), points: []float64{0}, want: []float64{1}},
		{name: "given relu(2), then the gradient is 1", build: unary(autograd.ReLU), points: []float64{2}, want: []float64{1}},
		{name: "given relu(-2), then the gradient is 0", build: unary(autograd.ReLU), points: []float64{-2}, want: []float64{0}},
		{name: "given relu(0), then the gradient is 0", build: unary(autograd.ReLU), points: []float64{0}, want: []float64{0}},
		{
			name: "given x * x, then the shares of both uses accumulate to 2x",
			build: func(t *testing.T, inputs []*autograd.Value) *autograd.Value {
				return must(t)(autograd.Mul(inputs[0], inputs[0]))
			},
			points: []float64{3},
			want:   []float64{6},
		},
		{
			name: "given x + x, then the gradient is 2",
			build: func(t *testing.T, inputs []*autograd.Value) *autograd.Value {
				return must(t)(autograd.Add(inputs[0], inputs[0]))
			},
			points: []float64{3},
			want:   []float64{2},
		},
		{
			name: "given x * x + 2 * x, then the gradient is 2x + 2",
			build: func(t *testing.T, inputs []*autograd.Value) *autograd.Value {
				square := must(t)(autograd.Mul(inputs[0], inputs[0]))
				twice := must(t)(autograd.Mul(autograd.New(2), inputs[0]))
				return must(t)(autograd.Add(square, twice))
			},
			points: []float64{3},
			want:   []float64{8},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputs := leaves(tt.points)
			result := tt.build(t, inputs)

			if err := result.Backward(); err != nil {
				t.Fatalf("Backward() failed: %v", err)
			}

			for index, want := range tt.want {
				if got := inputs[index].Grad(); got != want {
					t.Errorf("Grad() of input %d = %v, want %v", index, got, want)
				}
			}
		})
	}
}

func TestBackwardAgreesWithFiniteDifferences(t *testing.T) {
	tests := []struct {
		name   string
		build  expression
		points []float64
	}{
		{name: "given a * b, then each gradient matches", build: binary(autograd.Mul), points: []float64{1.5, -2.5}},
		{name: "given a / b, then each gradient matches", build: binary(autograd.Div), points: []float64{1.5, -2.5}},
		{name: "given tanh, then the gradient matches away from zero", build: unary(autograd.Tanh), points: []float64{0.7}},
		{name: "given relu on the positive side, then the gradient matches", build: unary(autograd.ReLU), points: []float64{0.7}},
		{name: "given relu on the negative side, then the gradient matches", build: unary(autograd.ReLU), points: []float64{-0.7}},
		{name: "given a neuron tanh(w1*x1 + w2*x2 + b), then every gradient matches", build: neuron, points: []float64{0.5, -1.5, 2, 0.25, 0.1}},
		{
			name: "given (a - b) / (a * b + 3) with a shared in both halves, then every gradient matches",
			build: func(t *testing.T, inputs []*autograd.Value) *autograd.Value {
				difference := must(t)(autograd.Sub(inputs[0], inputs[1]))
				product := must(t)(autograd.Mul(inputs[0], inputs[1]))
				denominator := must(t)(autograd.Add(product, autograd.New(3)))
				return must(t)(autograd.Div(difference, denominator))
			},
			points: []float64{1.25, 0.5},
		},
		{
			name: "given relu(tanh(a) * a - b), then every gradient matches",
			build: func(t *testing.T, inputs []*autograd.Value) *autograd.Value {
				scaled := must(t)(autograd.Mul(autograd.Tanh(inputs[0]), inputs[0]))
				return autograd.ReLU(must(t)(autograd.Sub(scaled, inputs[1])))
			},
			points: []float64{1.5, 0.25},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputs := leaves(tt.points)
			if err := tt.build(t, inputs).Backward(); err != nil {
				t.Fatalf("Backward() failed: %v", err)
			}

			for index := range tt.points {
				want := finiteDifference(t, tt.build, tt.points, index)
				if got := inputs[index].Grad(); !closeTo(got, want) {
					t.Errorf("Grad() of input %d = %v, finite difference says %v", index, got, want)
				}
			}
		})
	}
}

func TestBackwardIsRepeatable(t *testing.T) {
	x := autograd.New(3)
	square := must(t)(autograd.Mul(x, x))

	for call := 1; call <= 2; call++ {
		if err := square.Backward(); err != nil {
			t.Fatalf("Backward() call %d failed: %v", call, err)
		}
		if x.Grad() != 6 {
			t.Errorf("Grad() after call %d = %v, want 6 both times", call, x.Grad())
		}
	}
	if square.Grad() != 1 {
		t.Errorf("root Grad() = %v, want 1", square.Grad())
	}
}

func TestBackwardHandlesALongChain(t *testing.T) {
	const length = 200_000
	x := autograd.New(1)
	chain := x
	for range length {
		chain = must(t)(autograd.Add(chain, autograd.New(0)))
	}

	if err := chain.Backward(); err != nil {
		t.Fatalf("Backward() failed: %v", err)
	}
	if x.Grad() != 1 {
		t.Errorf("Grad() = %v, want 1", x.Grad())
	}
}

func TestOperationErrors(t *testing.T) {
	huge := math.MaxFloat64
	tiny := math.SmallestNonzeroFloat64

	tests := []struct {
		name      string
		operation func(a, b *autograd.Value) (*autograd.Value, error)
		a, b      float64
		wantError error
	}{
		{name: "given a zero divisor, then Div fails with ErrDivisionByZero", operation: autograd.Div, a: 1, b: 0, wantError: autograd.ErrDivisionByZero},
		{name: "given a sum beyond float64, then Add fails with ErrOverflow", operation: autograd.Add, a: huge, b: huge, wantError: autograd.ErrOverflow},
		{name: "given a difference beyond float64, then Sub fails with ErrOverflow", operation: autograd.Sub, a: huge, b: -huge, wantError: autograd.ErrOverflow},
		{name: "given a product beyond float64, then Mul fails with ErrOverflow", operation: autograd.Mul, a: huge, b: 2, wantError: autograd.ErrOverflow},
		{name: "given a quotient beyond float64, then Div fails with ErrOverflow", operation: autograd.Div, a: huge, b: 0.5, wantError: autograd.ErrOverflow},
		{name: "given a divisor whose reciprocal is beyond float64, then Div fails with ErrOverflow", operation: autograd.Div, a: 0, b: tiny, wantError: autograd.ErrOverflow},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.operation(autograd.New(tt.a), autograd.New(tt.b))

			if !errors.Is(err, tt.wantError) {
				t.Errorf("error = %v, want %v", err, tt.wantError)
			}
			if got != nil {
				t.Errorf("value = %v, want nil on error", got)
			}
		})
	}
}

func TestBackwardOverflow(t *testing.T) {
	// Every value and every local derivative is finite; only the product of the two
	// local derivatives along the path (1e200 times 1e200) is not.
	x := autograd.New(1e-200)
	first := must(t)(autograd.Mul(x, autograd.New(1e200)))
	second := must(t)(autograd.Mul(first, autograd.New(1e200)))

	err := second.Backward()

	if !errors.Is(err, autograd.ErrOverflow) {
		t.Errorf("Backward() error = %v, want ErrOverflow", err)
	}
}

// FuzzBackward reads a byte string as a program that builds an expression graph from
// two leaves: each triple of bytes is an operation and the two earlier values it uses.
func FuzzBackward(f *testing.F) {
	f.Add(2.0, -3.0, []byte{2, 0, 1, 0, 2, 0})
	f.Add(1e-200, 1e200, []byte{2, 0, 1, 2, 2, 1})
	f.Add(0.0, 0.0, []byte{3, 0, 1, 4, 2, 2, 5, 3, 3})
	f.Add(1.0, 1.0, []byte{})
	f.Add(math.MaxFloat64, 2.0, []byte{0, 0, 1, 2, 2, 0, 3, 0, 1})

	f.Fuzz(func(t *testing.T, first, second float64, program []byte) {
		if math.IsNaN(first) || math.IsInf(first, 0) || math.IsNaN(second) || math.IsInf(second, 0) {
			t.Skip("autograd.New takes finite numbers; eval guarantees that")
		}
		nodes := []*autograd.Value{autograd.New(first), autograd.New(second)}
		for step := 0; step+2 < len(program); step += 3 {
			left := nodes[int(program[step+1])%len(nodes)]
			right := nodes[int(program[step+2])%len(nodes)]
			var next *autograd.Value
			var err error
			switch program[step] % 6 {
			case 0:
				next, err = autograd.Add(left, right)
			case 1:
				next, err = autograd.Sub(left, right)
			case 2:
				next, err = autograd.Mul(left, right)
			case 3:
				next, err = autograd.Div(left, right)
			case 4:
				next = autograd.Tanh(left)
			default:
				next = autograd.ReLU(left)
			}
			if err == nil {
				nodes = append(nodes, next)
			}
		}

		result := nodes[len(nodes)-1]
		if err := result.Backward(); err != nil {
			if !errors.Is(err, autograd.ErrOverflow) {
				t.Fatalf("Backward() = %v, want nil or ErrOverflow", err)
			}
			return
		}
		for index, node := range nodes {
			if grad := node.Grad(); math.IsNaN(grad) || math.IsInf(grad, 0) {
				t.Fatalf("node %d has grad %v after a successful Backward", index, grad)
			}
		}
	})
}
