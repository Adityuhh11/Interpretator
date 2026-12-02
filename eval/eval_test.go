package eval_test

import (
	"errors"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/Adityuhh11/Interpretator/ast"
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

type evalCase struct {
	name   string
	source string
	want   any
}

type errorCase struct {
	name   string
	source string
	want   string
}

const notNumbers = "Operands must be numbers."

func evaluate(expr ast.Expr) (any, error) {
	return newInterpreter(io.Discard).Evaluate(expr)
}

func evaluateSource(t *testing.T, source string) (any, error) {
	t.Helper()
	return evaluate(parseExpression(t, source))
}

func parseExpression(t *testing.T, source string) ast.Expr {
	t.Helper()
	tokens, err := scanner.Scan(source + ";")
	if err != nil {
		t.Fatalf("Scan(%q) failed: %v", source, err)
	}
	statements, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("Parse(%q) failed: %v", source, err)
	}
	if len(statements) != 1 {
		t.Fatalf("Parse(%q) = %d statements, want 1", source, len(statements))
	}
	statement, ok := statements[0].(*ast.ExpressionStmt)
	if !ok {
		t.Fatalf("Parse(%q) = %T, want *ast.ExpressionStmt", source, statements[0])
	}
	return statement.Expression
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

func assertRuntimeErrors(t *testing.T, tests []errorCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := evaluateSource(t, tt.source)
			if err == nil {
				t.Fatalf("Evaluate(%q) = %#v, want error %q", tt.source, got, tt.want)
			}
			if err.Error() != tt.want {
				t.Errorf("Evaluate(%q) error = %q, want %q", tt.source, err.Error(), tt.want)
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
	_, _ = evaluate(nil)
}

func TestEvaluateUnaryMinus(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given a number, negates it", source: "-3", want: -3.0},
		{name: "given two minuses, negates twice", source: "--3", want: 3.0},
		{name: "given a grouped number, negates the group's value", source: "-(1)", want: -1.0},
	})
}

func TestEvaluateUnaryNot(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given true, returns false", source: "!true", want: false},
		{name: "given false, returns true", source: "!false", want: true},
		{name: "given nil, returns true because nil is falsey", source: "!nil", want: true},
		{name: "given zero, returns false because zero is truthy", source: "!0", want: false},
		{name: "given an empty string, returns false because it is truthy", source: `!""`, want: false},
		{name: "given a nonempty string, returns false", source: `!"hi"`, want: false},
		{name: "given two bangs on a truthy value, returns true", source: "!!1", want: true},
	})
}

func TestEvaluateUnaryErrors(t *testing.T) {
	const notANumber = "Operand must be a number."
	assertRuntimeErrors(t, []errorCase{
		{name: "given a string, minus reports the operator position", source: `-"muffin"`, want: "1:1 Runtime error at '-': " + notANumber},
		{name: "given true, minus reports an error", source: "-true", want: "1:1 Runtime error at '-': " + notANumber},
		{name: "given nil, minus reports an error", source: "-nil", want: "1:1 Runtime error at '-': " + notANumber},
		{name: "given two minuses on a string, reports the inner one", source: `--"a"`, want: "1:2 Runtime error at '-': " + notANumber},
		{name: "given an error inside a group, passes it through unchanged", source: `(-"a")`, want: "1:2 Runtime error at '-': " + notANumber},
	})
}

func TestEvaluatePanicsOnUnknownUnaryOperator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Evaluate with a '+' unary operator did not panic")
		}
	}()
	tree := &ast.Unary{
		Operator: token.Token{Type: token.Plus, Lexeme: "+", Line: 1, Column: 1},
		Right:    &ast.Literal{Value: 1.0},
	}
	_, _ = evaluate(tree)
}

func TestEvaluateBinarySubtract(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given two numbers, subtracts the right from the left", source: "5 - 3", want: 2.0},
		{name: "given a larger right number, returns a negative result", source: "3 - 5", want: -2.0},
		{name: "given a chain, subtracts from left to right", source: "1 - 2 - 3", want: -4.0},
	})
}

func TestEvaluateBinaryMultiply(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given two numbers, multiplies them", source: "2 * 3", want: 6.0},
		{name: "given a decimal, multiplies it exactly", source: "2 * 0.5", want: 1.0},
		{name: "given a negated left operand, multiplies the negative value", source: "-2 * 3", want: -6.0},
	})
}

func TestEvaluateBinaryPrecedence(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given * after -, multiplies first", source: "1 - 2 * 3", want: -5.0},
		{name: "given a group, evaluates it first", source: "(1 - 2) * 3", want: -3.0},
	})
}

func TestEvaluateBinaryErrors(t *testing.T) {
	assertRuntimeErrors(t, []errorCase{
		{name: "given a string on the left, subtraction reports the operator position", source: `"a" - 1`, want: "1:5 Runtime error at '-': " + notNumbers},
		{name: "given true on the right, multiplication reports the operator position", source: "1 * true", want: "1:3 Runtime error at '*': " + notNumbers},
		{name: "given two nils, subtraction reports an error", source: "nil - nil", want: "1:5 Runtime error at '-': " + notNumbers},
		{name: "given a failing right operand, reports its error instead of a type mismatch", source: `1 - -"a"`, want: "1:5 Runtime error at '-': Operand must be a number."},
		{name: "given a bad left value and a failing right operand, still reports the right operand's error", source: `"a" - -"b"`, want: "1:7 Runtime error at '-': Operand must be a number."},
		{name: "given a failing left operand, reports its error", source: `-"a" - 1`, want: "1:1 Runtime error at '-': Operand must be a number."},
		{name: "given two failing operands, reports the left one first", source: `-"a" - -"b"`, want: "1:1 Runtime error at '-': Operand must be a number."},
	})
}

func TestEvaluateBinaryDivide(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given two numbers, divides the left by the right", source: "6 / 3", want: 2.0},
		{name: "given a remainder, returns a fraction", source: "7 / 2", want: 3.5},
		{name: "given a larger divisor, returns a decimal below one", source: "1 / 4", want: 0.25},
		{name: "given a zero dividend, returns zero", source: "0 / 5", want: 0.0},
		{name: "given a negated dividend, returns a negative result", source: "-6 / 3", want: -2.0},
		{name: "given a chain, divides from left to right", source: "8 / 2 / 2", want: 2.0},
		{name: "given / after -, divides first", source: "1 - 6 / 3", want: -1.0},
	})
}

func TestEvaluateBinaryDivideByZero(t *testing.T) {
	const divisionByZero = "1:3 Runtime error at '/': Division by zero."
	assertRuntimeErrors(t, []errorCase{
		{name: "given a zero divisor, reports division by zero", source: "1 / 0", want: divisionByZero},
		{name: "given zero divided by zero, reports division by zero", source: "0 / 0", want: divisionByZero},
		{name: "given a decimal zero divisor, reports division by zero", source: "1 / 0.0", want: divisionByZero},
		{name: "given a divisor that computes to zero, reports division by zero", source: "1 / (2 - 2)", want: divisionByZero},
		{name: "given a negative zero divisor, reports division by zero", source: "1 / -0", want: divisionByZero},
	})
}

func TestEvaluateBinaryDivideTypeErrors(t *testing.T) {
	assertRuntimeErrors(t, []errorCase{
		{name: "given a string dividend, reports the operator position", source: `"a" / 1`, want: "1:5 Runtime error at '/': " + notNumbers},
		{name: "given a string divisor, reports a type error instead of division by zero", source: `1 / "a"`, want: "1:3 Runtime error at '/': " + notNumbers},
		{name: "given a string dividend and a zero divisor, checks the types first", source: `"a" / 0`, want: "1:5 Runtime error at '/': " + notNumbers},
	})
}

func TestEvaluateBinaryRemainder(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given two numbers, returns what is left after dividing", source: "7 % 3", want: 1.0},
		{name: "given a negative left operand, takes the sign of the left operand", source: "-7 % 3", want: -1.0},
		{name: "given a negative right operand, takes the sign of the left operand", source: "7 % -3", want: 1.0},
		{name: "given a fractional left operand, keeps the fraction", source: "7.5 % 2", want: 1.5},
		{name: "given an exact multiple, returns zero", source: "6 % 3", want: 0.0},
		{name: "given a zero left operand, returns zero", source: "0 % 5", want: 0.0},
		{name: "given a larger right operand, returns the left operand", source: "2 % 5", want: 2.0},
		{name: "given a chain, takes the remainder from left to right", source: "20 % 7 % 4", want: 2.0},
		{name: "given % after +, takes the remainder first", source: "1 + 5 % 3", want: 3.0},
		{name: "given % before *, groups from the left", source: "5 % 3 * 2", want: 4.0},
	})
}

func TestEvaluateBinaryRemainderByZero(t *testing.T) {
	const divisionByZero = "1:3 Runtime error at '%': Division by zero."
	assertRuntimeErrors(t, []errorCase{
		{name: "given a zero right operand, reports division by zero at the operator", source: "1 % 0", want: divisionByZero},
		{name: "given zero remainder zero, reports division by zero", source: "0 % 0", want: divisionByZero},
		{name: "given a decimal zero right operand, reports division by zero", source: "1 % 0.0", want: divisionByZero},
		{name: "given a right operand that computes to zero, reports division by zero", source: "1 % (2 - 2)", want: divisionByZero},
		{name: "given a negative zero right operand, reports division by zero", source: "1 % -0", want: divisionByZero},
	})
}

func TestEvaluateBinaryRemainderTypeErrors(t *testing.T) {
	assertRuntimeErrors(t, []errorCase{
		{name: "given a string on the left, reports the operator position", source: `"a" % 1`, want: "1:5 Runtime error at '%': " + notNumbers},
		{name: "given a string on the right, reports a type error instead of division by zero", source: `1 % "a"`, want: "1:3 Runtime error at '%': " + notNumbers},
		{name: "given a string on the left and a zero on the right, checks the types first", source: `"a" % 0`, want: "1:5 Runtime error at '%': " + notNumbers},
		{name: "given nil on the left, reports the operator position", source: "nil % 2", want: "1:5 Runtime error at '%': " + notNumbers},
	})
}

func TestEvaluatePanicsOnUnknownBinaryOperator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Evaluate with a ',' binary operator did not panic")
		}
	}()
	tree := &ast.Binary{
		Left:     &ast.Literal{Value: 1.0},
		Operator: token.Token{Type: token.Comma, Lexeme: ",", Line: 1, Column: 2},
		Right:    &ast.Literal{Value: 2.0},
	}
	_, _ = evaluate(tree)
}

func TestEvaluateBinaryAdd(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given two numbers, adds them", source: "1 + 2", want: 3.0},
		{name: "given decimals, adds them exactly", source: "0.5 + 0.25", want: 0.75},
		{name: "given a chain of numbers, adds from left to right", source: "1 + 2 + 3", want: 6.0},
		{name: "given two strings, joins them", source: `"con" + "cat"`, want: "concat"},
		{name: "given an empty string on the left, returns the right string", source: `"" + "x"`, want: "x"},
		{name: "given a chain of strings, joins from left to right", source: `"a" + "b" + "c"`, want: "abc"},
	})
}

func TestEvaluateBinaryAddTypeErrors(t *testing.T) {
	const notAddable = "Operands must be two numbers or two strings."
	assertRuntimeErrors(t, []errorCase{
		{name: "given a number and a string, reports the plus position", source: `1 + "a"`, want: "1:3 Runtime error at '+': " + notAddable},
		{name: "given a string and a number, reports the plus position", source: `"a" + 1`, want: "1:5 Runtime error at '+': " + notAddable},
		{name: "given two booleans, reports an error", source: "true + true", want: "1:6 Runtime error at '+': " + notAddable},
		{name: "given nil and a number, reports an error", source: "nil + 1", want: "1:5 Runtime error at '+': " + notAddable},
		{name: "given a numeric-looking string and a number, still reports an error", source: `"1" + 2`, want: "1:5 Runtime error at '+': " + notAddable},
	})
}

func TestEvaluateBinaryCompare(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given a larger left number, > is true", source: "3 > 2", want: true},
		{name: "given a smaller left number, > is false", source: "2 > 3", want: false},
		{name: "given equal numbers, > is false", source: "2 > 2", want: false},
		{name: "given equal numbers, >= is true", source: "2 >= 2", want: true},
		{name: "given a smaller left number, >= is false", source: "1 >= 2", want: false},
		{name: "given a larger left number, >= is true", source: "3 >= 2", want: true},
		{name: "given a smaller left number, < is true", source: "1 < 2", want: true},
		{name: "given equal numbers, < is false", source: "2 < 2", want: false},
		{name: "given a larger left number, < is false", source: "3 < 2", want: false},
		{name: "given equal numbers, <= is true", source: "2 <= 2", want: true},
		{name: "given a larger left number, <= is false", source: "3 <= 2", want: false},
		{name: "given a smaller left number, <= is true", source: "1 <= 2", want: true},
	})
}

func TestEvaluateBinaryCompareTypeErrors(t *testing.T) {
	assertRuntimeErrors(t, []errorCase{
		{name: "given a string and a number, < reports an error at the operator", source: `"a" < 1`, want: "1:5 Runtime error at '<': " + notNumbers},
		{name: "given a number and nil, >= reports an error at the operator", source: "1 >= nil", want: "1:3 Runtime error at '>=': " + notNumbers},
		{name: "given two strings, > reports an error because strings are not ordered", source: `"a" > "b"`, want: "1:5 Runtime error at '>': " + notNumbers},
		{name: "given two booleans, < reports an error", source: "true < false", want: "1:6 Runtime error at '<': " + notNumbers},
	})
}

func TestEvaluateBinaryEquality(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given equal numbers, == is true", source: "1 == 1", want: true},
		{name: "given different numbers, == is false", source: "1 == 2", want: false},
		{name: "given equal strings, == is true", source: `"a" == "a"`, want: true},
		{name: "given different strings, == is false", source: `"a" == "b"`, want: false},
		{name: "given two nils, == is true", source: "nil == nil", want: true},
		{name: "given equal booleans, == is true", source: "true == true", want: true},
		{name: "given different booleans, == is false", source: "true == false", want: false},
		{name: "given a number and its text, == is false because the types differ", source: `1 == "1"`, want: false},
		{name: "given nil and false, == is false because nil is not a boolean", source: "nil == false", want: false},
		{name: "given zero and false, == is false because zero is not a boolean", source: "0 == false", want: false},
		{name: "given nil and zero, == is false", source: "nil == 0", want: false},
		{name: "given different numbers, != is true", source: "1 != 2", want: true},
		{name: "given equal numbers, != is false", source: "1 != 1", want: false},
		{name: "given nil and false, != is true", source: "nil != false", want: true},
		{name: "given equal strings, != is false", source: `"a" != "a"`, want: false},
		{name: "given a chain, compares from left to right", source: "1 == 1 == true", want: true},
	})
}

var (
	largeNumber   = "1" + strings.Repeat("0", 200)
	nearMaxNumber = "1" + strings.Repeat("0", 308)
)

func TestEvaluateOverflowIsARuntimeError(t *testing.T) {
	const overflow = "Number overflow."
	assertRuntimeErrors(t, []errorCase{
		{name: "given a product beyond the float range, * reports overflow", source: largeNumber + " * " + largeNumber, want: "1:203 Runtime error at '*': " + overflow},
		{name: "given a sum beyond the float range, + reports overflow", source: nearMaxNumber + " + " + nearMaxNumber, want: "1:311 Runtime error at '+': " + overflow},
		{name: "given a difference beyond the float range, - reports overflow", source: "-" + nearMaxNumber + " - " + nearMaxNumber, want: "1:312 Runtime error at '-': " + overflow},
		{name: "given a quotient beyond the float range, / reports overflow", source: nearMaxNumber + " / 0.0001", want: "1:311 Runtime error at '/': " + overflow},
		{name: "given an overflowing operand, reports it before the outer operator", source: "(" + largeNumber + " * " + largeNumber + ") - (" + largeNumber + " * " + largeNumber + ")", want: "1:204 Runtime error at '*': " + overflow},
	})
}

func TestEvaluateLargeResultBelowTheLimitIsAValue(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given a result just under the float range, returns it", source: nearMaxNumber + " + 1", want: 1e308},
	})
}

func TestStringify(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "given nil, shows nil", value: nil, want: "nil"},
		{name: "given true, shows true", value: true, want: "true"},
		{name: "given false, shows false", value: false, want: "false"},
		{name: "given a string, shows it without quotes", value: "hi", want: "hi"},
		{name: "given an empty string, shows nothing", value: "", want: ""},
		{name: "given a string with a space, keeps it unchanged", value: "a b", want: "a b"},
		{name: "given a whole number, shows no decimal point", value: 3.0, want: "3"},
		{name: "given a fraction, shows the shortest exact digits", value: 3.5, want: "3.5"},
		{name: "given 0.1, shows 0.1", value: 0.1, want: "0.1"},
		{name: "given a negative whole number, shows the sign", value: -2.0, want: "-2"},
		{name: "given zero, shows 0", value: 0.0, want: "0"},
		{name: "given a seven-digit number, shows no exponent", value: 1234567.0, want: "1234567"},
		{name: "given a nine-digit number, shows no exponent", value: 100000000.0, want: "100000000"},
		{name: "given a native function, shows <native fn>", value: eval.NewNativeFunction(0, nil), want: "<native fn>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := eval.Stringify(tt.value); got != tt.want {
				t.Errorf("Stringify(%#v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestStringifyPanicsOnUnsupportedValue(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Stringify(3) did not panic")
		}
	}()
	_ = eval.Stringify(3)
}

func TestEvaluateRuntimeErrorsAcrossOperators(t *testing.T) {
	assertRuntimeErrors(t, []errorCase{
		{name: "given a failing operator on the second line, reports line 2", source: "1 +\n\"a\" * 2", want: "2:5 Runtime error at '*': " + notNumbers},
		{name: "given an operator on a different line than its operands, reports the operator's line", source: "1\n+\n\"a\"", want: "2:1 Runtime error at '+': Operands must be two numbers or two strings."},
		{name: "given a failing group inside an operand, reports the inner operator", source: `1 + (2 - "a")`, want: "1:8 Runtime error at '-': " + notNumbers},
		{name: "given two failing operands that are themselves operations, reports the left one", source: `("a" - 1) * ("b" - 1)`, want: "1:6 Runtime error at '-': " + notNumbers},
		{name: "given a failing operand of ==, still reports it although == itself never fails", source: `("a" < 1) == true`, want: "1:6 Runtime error at '<': " + notNumbers},
		{name: "given a division by zero inside a larger expression, reports the slash", source: "1 + 2 / 0", want: "1:7 Runtime error at '/': Division by zero."},
		{name: "given a string on the left of >, reports > at its column", source: `"a" > 1`, want: "1:5 Runtime error at '>': " + notNumbers},
		{name: "given a string on the left of >=, reports >= at its column", source: `"a" >= 1`, want: "1:5 Runtime error at '>=': " + notNumbers},
		{name: "given a string on the right of <, reports < at its column", source: `1 < "a"`, want: "1:3 Runtime error at '<': " + notNumbers},
		{name: "given a string on the right of <=, reports <= at its column", source: `1 <= "a"`, want: "1:3 Runtime error at '<=': " + notNumbers},
	})
}

func FuzzEvaluate(f *testing.F) {
	seeds := []string{
		"", "1", "1 + 2", "1 - 2", "2 * 3", "6 / 3", "1 / 0", "1 < 2", "1 <= 2",
		"1 > 2", "1 >= 2", "1 == 1", "1 != 2", "-1", "!true", "!nil",
		`"a" + "b"`, `"a" + 1`, `-"a"`, "((((1))))", "(1 + 2) * 3", "1 + 2 * 3 - 4 / 5",
		"(1", "$", `"abc`, largeNumber + " * " + largeNumber,
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		tokens, _ := scanner.Scan(source + ";")
		statements, err := parser.Parse(tokens)
		if err != nil || len(statements) != 1 {
			return
		}
		statement, ok := statements[0].(*ast.ExpressionStmt)
		if !ok {
			return
		}

		value, err := evaluate(statement.Expression)

		var runtimeError *eval.RuntimeError
		if err != nil {
			if !errors.As(err, &runtimeError) || value != nil {
				t.Fatalf("Evaluate(%q) = %#v, %v: want a nil value and a *eval.RuntimeError", source, value, err)
			}
			return
		}

		switch typed := value.(type) {
		case nil, string, bool:
		case float64:
			if math.IsInf(typed, 0) || math.IsNaN(typed) {
				t.Fatalf("Evaluate(%q) = %v: numbers must be finite", source, typed)
			}
		default:
			t.Fatalf("Evaluate(%q) = %#v: not a Lox value", source, value)
		}
		eval.Stringify(value)
	})
}

func TestEvaluateLogicalReturnsAnOperand(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given a truthy left of or, returns the left value", source: `"hi" or 2`, want: "hi"},
		{name: "given a falsey nil left of or, returns the right value", source: `nil or "yes"`, want: "yes"},
		{name: "given a falsey false left of or, returns the right value", source: "false or 3", want: 3.0},
		{name: "given both falsey in an or, returns the right value", source: "false or nil", want: nil},
		{name: "given a truthy left of and, returns the right value", source: "1 and 2", want: 2.0},
		{name: "given a falsey nil left of and, returns the left value", source: "nil and 1", want: nil},
		{name: "given a falsey false left of and, returns the left value", source: "false and true", want: false},
		{name: "given two booleans in an and, returns a boolean", source: "true and false", want: false},
		{name: "given zero as left of or, treats it as truthy and returns it", source: "0 or 1", want: 0.0},
		{name: "given the empty string as left of or, treats it as truthy and returns it", source: `"" or 1`, want: ""},
		{name: "given a chain of ors, returns the first truthy value", source: "nil or false or 3", want: 3.0},
		{name: "given and then or, applies and first", source: "1 and nil or 2", want: 2.0},
	})
}

func TestEvaluateLogicalShortCircuits(t *testing.T) {
	assertValues(t, []evalCase{
		{name: "given a falsey left of and, skips the right side", source: "false and 1 / 0", want: false},
		{name: "given a truthy left of or, skips the right side", source: "true or 1 / 0", want: true},
		{name: "given nil on the left of and, skips an operand type error", source: `nil and -"a"`, want: nil},
		{name: "given a string on the left of or, skips an operand type error", source: `"x" or -"a"`, want: "x"},
	})
}

func TestEvaluateLogicalErrors(t *testing.T) {
	assertRuntimeErrors(t, []errorCase{
		{name: "given a truthy left of and, evaluates the right side and reports its error", source: "true and 1 / 0", want: "1:12 Runtime error at '/': Division by zero."},
		{name: "given a falsey left of or, evaluates the right side and reports its error", source: "false or 1 / 0", want: "1:12 Runtime error at '/': Division by zero."},
		{name: "given an error on the left of or, reports it instead of short-circuiting", source: "1 / 0 or true", want: "1:3 Runtime error at '/': Division by zero."},
		{name: "given errors on both sides, reports the left one first", source: `-"a" or 1 / 0`, want: "1:1 Runtime error at '-': Operand must be a number."},
	})
}

func TestEvaluatePanicsOnUnknownLogicalOperator(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Evaluate with a '+' logical operator did not panic")
		}
	}()
	tree := &ast.Logical{
		Left:     &ast.Literal{Value: 1.0},
		Operator: token.Token{Type: token.Plus, Lexeme: "+", Line: 1, Column: 2},
		Right:    &ast.Literal{Value: 2.0},
	}
	_, _ = evaluate(tree)
}
