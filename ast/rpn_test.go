package ast_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

// Exercise 5.5
func TestPrintRPN(t *testing.T) {
	plus := operator(token.Plus, "+")
	minus := operator(token.Minus, "-")
	star := operator(token.Star, "*")

	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{
			name: "given a literal, prints just the value",
			expr: number(1),
			want: "1",
		},
		{
			name: "given a binary, prints both operands then the operator",
			expr: &ast.Binary{Left: number(1), Operator: plus, Right: number(2)},
			want: "1 2 +",
		},
		{
			name: "given a grouping, prints only the inner expression",
			expr: &ast.Grouping{Expression: number(1)},
			want: "1",
		},
		{
			name: "given the book's challenge, prints (1 + 2) * (4 - 3) as 1 2 + 4 3 - *",
			expr: &ast.Binary{
				Left:     &ast.Grouping{Expression: &ast.Binary{Left: number(1), Operator: plus, Right: number(2)}},
				Operator: star,
				Right:    &ast.Grouping{Expression: &ast.Binary{Left: number(4), Operator: minus, Right: number(3)}},
			},
			want: "1 2 + 4 3 - *",
		},
		{
			name: "given a product on the right, it is printed before the sum",
			expr: &ast.Binary{
				Left:     number(1),
				Operator: plus,
				Right:    &ast.Binary{Left: number(2), Operator: star, Right: number(3)},
			},
			want: "1 2 3 * +",
		},
		{
			name: "given a chain grouped to the left, prints the inner subtraction first",
			expr: &ast.Binary{
				Left:     &ast.Binary{Left: number(1), Operator: minus, Right: number(2)},
				Operator: minus,
				Right:    number(3),
			},
			want: "1 2 - 3 -",
		},
		{
			name: "given a unary bang, prints the operand then the operator",
			expr: &ast.Unary{Operator: operator(token.Bang, "!"), Right: &ast.Literal{Value: true}},
			want: "true !",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ast.PrintRPN(tt.expr); got != tt.want {
				t.Errorf("PrintRPN = %q, want %q", got, tt.want)
			}
		})
	}
}

// Exercise 5.5. A nil Expr is a bug in our code, so PrintRPN must fail loudly
// like Print does (ADR-005).
func TestPrintRPNPanicsOnNilExpression(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("PrintRPN(nil) did not panic")
		}
	}()

	ast.PrintRPN(nil)
}
