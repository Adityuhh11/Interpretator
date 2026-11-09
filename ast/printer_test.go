package ast_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

func number(value float64) *ast.Literal {
	return &ast.Literal{Value: value}
}

func operator(tokenType token.Type, lexeme string) token.Token {
	return token.Token{Type: tokenType, Lexeme: lexeme, Line: 1, Column: 1}
}

// Exercise 5.2
func TestPrintLiteral(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{"given nil, prints nil", nil, "nil"},
		{"given true, prints true", true, "true"},
		{"given false, prints false", false, "false"},
		{"given a whole number, prints it without a decimal point", 123.0, "123"},
		{"given a fraction, prints the fewest digits that keep the value", 45.67, "45.67"},
		{"given a half, prints 0.5", 0.5, "0.5"},
		{"given a large number, prints plain digits and not an exponent", 100000000.0, "100000000"},
		{"given a string, prints its text without quotes", "hi", "hi"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ast.Print(&ast.Literal{Value: tt.value})

			if got != tt.want {
				t.Errorf("Print = %q, want %q", got, tt.want)
			}
		})
	}
}

// Exercise 5.2. A nil Expr is a bug in our code, never a user mistake
// (ADR-005), so Print must fail loudly instead of returning text.
func TestPrintPanicsOnNilExpression(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Print(nil) did not panic")
		}
	}()

	ast.Print(nil)
}

// Exercises 5.3 and 5.4
func TestPrintExpressions(t *testing.T) {
	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{
			name: "given a unary minus, prints the operator then the operand",
			expr: &ast.Unary{Operator: operator(token.Minus, "-"), Right: number(123)},
			want: "(- 123)",
		},
		{
			name: "given a unary bang, prints the operator then the operand",
			expr: &ast.Unary{Operator: operator(token.Bang, "!"), Right: &ast.Literal{Value: true}},
			want: "(! true)",
		},
		{
			name: "given a grouping, prints group then the inner expression",
			expr: &ast.Grouping{Expression: number(1)},
			want: "(group 1)",
		},
		{
			name: "given a binary, prints the operator then both operands",
			expr: &ast.Binary{Left: number(1), Operator: operator(token.Plus, "+"), Right: number(2)},
			want: "(+ 1 2)",
		},
		{
			name: "given a two-character operator, prints its lexeme",
			expr: &ast.Binary{Left: number(1), Operator: operator(token.BangEqual, "!="), Right: number(2)},
			want: "(!= 1 2)",
		},
		{
			name: "given nested unary expressions, prints each level in its own parentheses",
			expr: &ast.Unary{
				Operator: operator(token.Minus, "-"),
				Right:    &ast.Unary{Operator: operator(token.Minus, "-"), Right: number(1)},
			},
			want: "(- (- 1))",
		},
		{
			name: "given a binary inside a binary, the tree shape shows the precedence",
			expr: &ast.Binary{
				Left:     number(1),
				Operator: operator(token.Plus, "+"),
				Right:    &ast.Binary{Left: number(2), Operator: operator(token.Star, "*"), Right: number(3)},
			},
			want: "(+ 1 (* 2 3))",
		},
		{
			name: "given a grouped binary on the left, the group wraps it",
			expr: &ast.Binary{
				Left: &ast.Grouping{
					Expression: &ast.Binary{Left: number(1), Operator: operator(token.Plus, "+"), Right: number(2)},
				},
				Operator: operator(token.Star, "*"),
				Right:    number(3),
			},
			want: "(* (group (+ 1 2)) 3)",
		},
		{
			name: "given the book's example tree, prints (* (- 123) (group 45.67))",
			expr: &ast.Binary{
				Left:     &ast.Unary{Operator: operator(token.Minus, "-"), Right: number(123)},
				Operator: operator(token.Star, "*"),
				Right:    &ast.Grouping{Expression: number(45.67)},
			},
			want: "(* (- 123) (group 45.67))",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ast.Print(tt.expr); got != tt.want {
				t.Errorf("Print = %q, want %q", got, tt.want)
			}
		})
	}
}
