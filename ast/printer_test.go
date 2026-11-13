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

func identifier(name string) token.Token {
	return token.Token{Type: token.Identifier, Lexeme: name, Line: 1, Column: 1}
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

// Exercise 8.2
func TestPrintVariablesAndAssignments(t *testing.T) {
	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{
			name: "given a variable, prints its name",
			expr: &ast.Variable{Name: identifier("a")},
			want: "a",
		},
		{
			name: "given an assignment, prints = then the name then the value",
			expr: &ast.Assign{Name: identifier("a"), Value: number(1)},
			want: "(= a 1)",
		},
		{
			name: "given an assignment of an assignment, nests the inner one in the value",
			expr: &ast.Assign{
				Name:  identifier("a"),
				Value: &ast.Assign{Name: identifier("b"), Value: number(2)},
			},
			want: "(= a (= b 2))",
		},
		{
			name: "given a variable inside a binary, prints it like any operand",
			expr: &ast.Binary{Left: &ast.Variable{Name: identifier("a")}, Operator: operator(token.Plus, "+"), Right: number(1)},
			want: "(+ a 1)",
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

// Exercise 8.2
func TestPrintStatements(t *testing.T) {
	tests := []struct {
		name string
		stmt ast.Stmt
		want string
	}{
		{
			name: "given an expression statement, prints expr then the expression",
			stmt: &ast.ExpressionStmt{Expression: &ast.Binary{Left: number(1), Operator: operator(token.Plus, "+"), Right: number(2)}},
			want: "(expr (+ 1 2))",
		},
		{
			name: "given a print statement, prints print then the expression",
			stmt: &ast.PrintStmt{Expression: number(1)},
			want: "(print 1)",
		},
		{
			name: "given a var with an initializer, prints var, the name and the initializer",
			stmt: &ast.VarStmt{Name: identifier("a"), Initializer: number(1)},
			want: "(var a 1)",
		},
		{
			name: "given a var without an initializer, prints only var and the name",
			stmt: &ast.VarStmt{Name: identifier("a")},
			want: "(var a)",
		},
		{
			name: "given an empty block, prints just block",
			stmt: &ast.BlockStmt{},
			want: "(block)",
		},
		{
			name: "given a block, prints each statement inside it in order",
			stmt: &ast.BlockStmt{Statements: []ast.Stmt{
				&ast.PrintStmt{Expression: number(1)},
				&ast.VarStmt{Name: identifier("a")},
			}},
			want: "(block (print 1) (var a))",
		},
		{
			name: "given a block inside a block, nests the inner block",
			stmt: &ast.BlockStmt{Statements: []ast.Stmt{
				&ast.BlockStmt{Statements: []ast.Stmt{&ast.PrintStmt{Expression: number(1)}}},
			}},
			want: "(block (block (print 1)))",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ast.PrintStatement(tt.stmt); got != tt.want {
				t.Errorf("PrintStatement = %q, want %q", got, tt.want)
			}
		})
	}
}

// Exercise 8.2. Same rule as for Print (ADR-005): a nil Stmt is a bug in our
// code, so PrintStatement fails loudly.
func TestPrintStatementPanicsOnNilStatement(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("PrintStatement(nil) did not panic")
		}
	}()

	ast.PrintStatement(nil)
}
