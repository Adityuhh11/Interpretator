package eval_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/eval"
	"github.com/Adityuhh11/Interpretator/parser"
	"github.com/Adityuhh11/Interpretator/scanner"
	"github.com/Adityuhh11/Interpretator/token"
)

func TestRuntimeErrorMessage(t *testing.T) {
	tests := []struct {
		name string
		err  *eval.RuntimeError
		want string
	}{
		{
			name: "given an operator token, names its position, lexeme and message",
			err: &eval.RuntimeError{
				Token:   token.Token{Type: token.Minus, Lexeme: "-", Line: 1, Column: 3},
				Message: "Operand must be a number.",
			},
			want: "1:3 Runtime error at '-': Operand must be a number.",
		},
		{
			name: "given a later line and a two-digit column, reports both unchanged",
			err: &eval.RuntimeError{
				Token:   token.Token{Type: token.Slash, Lexeme: "/", Line: 4, Column: 12},
				Message: "Division by zero.",
			},
			want: "4:12 Runtime error at '/': Division by zero.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

// The evaluator tests are sociable (D15): the real scanner and parser turn each
// source string into a tree, because both are pure and already tested, so no
// test double is needed and no tree is built by hand.

// evalCase is one source string and the Lox value it should evaluate to.
type evalCase struct {
	name   string
	source string
	want   any
}

func evaluateSource(t *testing.T, source string) (any, error) {
	t.Helper()
	tokens, err := scanner.Scan(source)
	if err != nil {
		t.Fatalf("Scan(%q) failed: %v", source, err)
	}
	expr, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("Parse(%q) failed: %v", source, err)
	}
	return eval.Evaluate(expr)
}

func assertValues(t *testing.T, tests []evalCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := evaluateSource(t, tt.source)
			if err != nil {
				t.Fatalf("Evaluate(%q) error: %v", tt.source, err)
			}
			if got != tt.want {
				t.Errorf("Evaluate(%q) = %#v, want %#v", tt.source, got, tt.want)
			}
		})
	}
}

func TestEvaluateLiterals(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given an integer, returns it as a float64", source: "123", want: 123.0},
		{name: "given a decimal, returns it as a float64", source: "45.67", want: 45.67},
		{name: "given a string, returns its text without quotes", source: `"hi"`, want: "hi"},
		{name: "given true, returns true", source: "true", want: true},
		{name: "given false, returns false", source: "false", want: false},
		{name: "given nil, returns nil", source: "nil", want: nil},
	})
}

func TestEvaluateGrouping(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given a parenthesised literal, returns the literal", source: "(1)", want: 1.0},
		{name: "given nested parentheses, returns the innermost value", source: `(("a"))`, want: "a"},
	})
}

func TestEvaluatePanicsOnNilExpression(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Evaluate(nil) did not panic")
		}
	}()
	_, _ = eval.Evaluate(nil)
}
