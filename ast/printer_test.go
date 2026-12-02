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

func TestPrintPanicsOnNilExpression(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Print(nil) did not panic")
		}
	}()

	ast.Print(nil)
}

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

func TestPrintStatementPanicsOnNilStatement(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("PrintStatement(nil) did not panic")
		}
	}()

	ast.PrintStatement(nil)
}

func TestPrintLogical(t *testing.T) {
	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{
			name: "given an or, prints the keyword then both operands",
			expr: &ast.Logical{Left: &ast.Variable{Name: identifier("a")}, Operator: operator(token.Or, "or"), Right: &ast.Variable{Name: identifier("b")}},
			want: "(or a b)",
		},
		{
			name: "given an and, prints the keyword then both operands",
			expr: &ast.Logical{Left: &ast.Variable{Name: identifier("a")}, Operator: operator(token.And, "and"), Right: &ast.Variable{Name: identifier("b")}},
			want: "(and a b)",
		},
		{
			name: "given an and inside an or, the tree shape shows that and binds tighter",
			expr: &ast.Logical{
				Left:     &ast.Variable{Name: identifier("a")},
				Operator: operator(token.Or, "or"),
				Right: &ast.Logical{
					Left:     &ast.Variable{Name: identifier("b")},
					Operator: operator(token.And, "and"),
					Right:    &ast.Variable{Name: identifier("c")},
				},
			},
			want: "(or a (and b c))",
		},
		{
			name: "given a binary as an operand, prints it in its own parentheses",
			expr: &ast.Logical{
				Left:     &ast.Binary{Left: number(1), Operator: operator(token.Less, "<"), Right: number(2)},
				Operator: operator(token.And, "and"),
				Right:    &ast.Literal{Value: true},
			},
			want: "(and (< 1 2) true)",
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

func TestPrintControlFlowStatements(t *testing.T) {
	printOne := &ast.PrintStmt{Expression: number(1)}
	printTwo := &ast.PrintStmt{Expression: number(2)}
	variableA := &ast.Variable{Name: identifier("a")}

	tests := []struct {
		name string
		stmt ast.Stmt
		want string
	}{
		{
			name: "given an if without else, prints the condition and the then branch only",
			stmt: &ast.IfStmt{Condition: variableA, ThenBranch: printOne},
			want: "(if a (print 1))",
		},
		{
			name: "given an if with else, prints the condition, then branch and else branch",
			stmt: &ast.IfStmt{Condition: variableA, ThenBranch: printOne, ElseBranch: printTwo},
			want: "(if a (print 1) (print 2))",
		},
		{
			name: "given a block as then branch, prints the whole block inside the if",
			stmt: &ast.IfStmt{Condition: variableA, ThenBranch: &ast.BlockStmt{Statements: []ast.Stmt{printOne}}},
			want: "(if a (block (print 1)))",
		},
		{
			name: "given an if as else branch, nests it in the else position",
			stmt: &ast.IfStmt{
				Condition:  variableA,
				ThenBranch: printOne,
				ElseBranch: &ast.IfStmt{Condition: &ast.Literal{Value: true}, ThenBranch: printTwo},
			},
			want: "(if a (print 1) (if true (print 2)))",
		},
		{
			name: "given a compound condition, prints it with Print in its own parentheses",
			stmt: &ast.IfStmt{
				Condition:  &ast.Binary{Left: variableA, Operator: operator(token.EqualEqual, "=="), Right: number(1)},
				ThenBranch: printOne,
			},
			want: "(if (== a 1) (print 1))",
		},
		{
			name: "given a while, prints the condition then the body",
			stmt: &ast.WhileStmt{Condition: variableA, Body: printOne},
			want: "(while a (print 1))",
		},
		{
			name: "given a while with a block body, prints the whole block inside the while",
			stmt: &ast.WhileStmt{
				Condition: &ast.Binary{Left: variableA, Operator: operator(token.Less, "<"), Right: number(3)},
				Body:      &ast.BlockStmt{Statements: []ast.Stmt{printOne, printTwo}},
			},
			want: "(while (< a 3) (block (print 1) (print 2)))",
		},
		{
			name: "given a while inside an if, nests the loop in the then position",
			stmt: &ast.IfStmt{Condition: variableA, ThenBranch: &ast.WhileStmt{Condition: variableA, Body: printOne}},
			want: "(if a (while a (print 1)))",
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

func TestPrintCall(t *testing.T) {
	paren := operator(token.RightParen, ")")
	variableF := &ast.Variable{Name: identifier("f")}

	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{
			name: "given a call without arguments, prints only the callee",
			expr: &ast.Call{Callee: variableF, Paren: paren},
			want: "(call f)",
		},
		{
			name: "given a call with arguments, prints the callee then each argument in order",
			expr: &ast.Call{Callee: variableF, Paren: paren, Arguments: []ast.Expr{number(1), number(2)}},
			want: "(call f 1 2)",
		},
		{
			name: "given a call whose callee is a call, nests it in the callee position",
			expr: &ast.Call{
				Callee:    &ast.Call{Callee: variableF, Paren: paren, Arguments: []ast.Expr{number(1)}},
				Paren:     paren,
				Arguments: []ast.Expr{number(2)},
			},
			want: "(call (call f 1) 2)",
		},
		{
			name: "given a call as an argument, prints it inside the argument list",
			expr: &ast.Call{Callee: variableF, Paren: paren, Arguments: []ast.Expr{&ast.Call{Callee: variableF, Paren: paren}}},
			want: "(call f (call f))",
		},
		{
			name: "given a compound argument, prints it with Print in its own parentheses",
			expr: &ast.Call{
				Callee:    variableF,
				Paren:     paren,
				Arguments: []ast.Expr{&ast.Binary{Left: number(1), Operator: operator(token.Plus, "+"), Right: number(2)}},
			},
			want: "(call f (+ 1 2))",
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

func TestPrintFunctionAndReturnStatements(t *testing.T) {
	printA := &ast.PrintStmt{Expression: &ast.Variable{Name: identifier("a")}}

	tests := []struct {
		name string
		stmt ast.Stmt
		want string
	}{
		{
			name: "given a function without parameters and body, prints empty parentheses",
			stmt: &ast.FunctionStmt{Name: identifier("f")},
			want: "(fun f ())",
		},
		{
			name: "given parameters, prints their names in order inside one pair of parentheses",
			stmt: &ast.FunctionStmt{Name: identifier("add"), Params: []token.Token{identifier("a"), identifier("b")}},
			want: "(fun add (a b))",
		},
		{
			name: "given a body, prints each statement after the parameters",
			stmt: &ast.FunctionStmt{
				Name:   identifier("show"),
				Params: []token.Token{identifier("a")},
				Body:   []ast.Stmt{printA, printA},
			},
			want: "(fun show (a) (print a) (print a))",
		},
		{
			name: "given a function inside a function, nests it in the body",
			stmt: &ast.FunctionStmt{
				Name: identifier("outer"),
				Body: []ast.Stmt{&ast.FunctionStmt{Name: identifier("inner"), Body: []ast.Stmt{printA}}},
			},
			want: "(fun outer () (fun inner () (print a)))",
		},
		{
			name: "given a return without a value, prints no operand",
			stmt: &ast.ReturnStmt{Keyword: identifier("return")},
			want: "(return)",
		},
		{
			name: "given a return with a value, prints the value",
			stmt: &ast.ReturnStmt{Keyword: identifier("return"), Value: number(1)},
			want: "(return 1)",
		},
		{
			name: "given a return of a call, prints the call as the value",
			stmt: &ast.ReturnStmt{
				Keyword: identifier("return"),
				Value:   &ast.Call{Callee: &ast.Variable{Name: identifier("f")}, Paren: operator(token.RightParen, ")")},
			},
			want: "(return (call f))",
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

func TestPrintPropertiesAndThis(t *testing.T) {
	a := &ast.Variable{Name: identifier("a")}
	this := &ast.This{Keyword: operator(token.This, "this")}

	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{
			name: "given this, prints the word this",
			expr: this,
			want: "this",
		},
		{
			name: "given a get, prints the object and then the property name",
			expr: &ast.Get{Object: a, Name: identifier("b")},
			want: "(get a b)",
		},
		{
			name: "given a get of a get, nests the inner one as the object",
			expr: &ast.Get{Object: &ast.Get{Object: a, Name: identifier("b")}, Name: identifier("c")},
			want: "(get (get a b) c)",
		},
		{
			name: "given a get on this, prints this as the object",
			expr: &ast.Get{Object: this, Name: identifier("name")},
			want: "(get this name)",
		},
		{
			name: "given a get on a call, prints the call as the object",
			expr: &ast.Get{
				Object: &ast.Call{Callee: &ast.Variable{Name: identifier("f")}, Paren: operator(token.RightParen, ")")},
				Name:   identifier("b"),
			},
			want: "(get (call f) b)",
		},
		{
			name: "given a set, prints the object, the property name and the value",
			expr: &ast.Set{Object: a, Name: identifier("b"), Value: number(1)},
			want: "(set a b 1)",
		},
		{
			name: "given a set on a get, nests the get as the object",
			expr: &ast.Set{Object: &ast.Get{Object: a, Name: identifier("b")}, Name: identifier("c"), Value: number(2)},
			want: "(set (get a b) c 2)",
		},
		{
			name: "given a set whose value is a set, nests it as the value",
			expr: &ast.Set{Object: a, Name: identifier("b"), Value: &ast.Set{Object: a, Name: identifier("c"), Value: number(1)}},
			want: "(set a b (set a c 1))",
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

func TestPrintClassStatement(t *testing.T) {
	printA := &ast.PrintStmt{Expression: &ast.Variable{Name: identifier("a")}}

	tests := []struct {
		name string
		stmt ast.Stmt
		want string
	}{
		{
			name: "given a class without methods, prints only its name",
			stmt: &ast.ClassStmt{Name: identifier("Bagel")},
			want: "(class Bagel)",
		},
		{
			name: "given one method, prints it like a function",
			stmt: &ast.ClassStmt{
				Name:    identifier("Bagel"),
				Methods: []*ast.FunctionStmt{{Name: identifier("eat")}},
			},
			want: "(class Bagel (fun eat ()))",
		},
		{
			name: "given methods with parameters and bodies, keeps them and their order",
			stmt: &ast.ClassStmt{
				Name: identifier("Cake"),
				Methods: []*ast.FunctionStmt{
					{Name: identifier("taste"), Params: []token.Token{identifier("a"), identifier("b")}, Body: []ast.Stmt{printA}},
					{Name: identifier("bake")},
				},
			},
			want: "(class Cake (fun taste (a b) (print a)) (fun bake ()))",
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

func TestPrintSuper(t *testing.T) {
	super := &ast.Super{Keyword: operator(token.Super, "super"), Method: identifier("cook")}
	paren := operator(token.RightParen, ")")

	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{
			name: "given a super, prints the word super and the method name",
			expr: super,
			want: "(super cook)",
		},
		{
			name: "given a call of a super method, nests the super as the callee",
			expr: &ast.Call{Callee: super, Paren: paren},
			want: "(call (super cook))",
		},
		{
			name: "given a call with arguments, keeps them after the callee",
			expr: &ast.Call{Callee: super, Paren: paren, Arguments: []ast.Expr{number(1), number(2)}},
			want: "(call (super cook) 1 2)",
		},
		{
			name: "given a get on a super, prints the super as the object",
			expr: &ast.Get{Object: super, Name: identifier("flavor")},
			want: "(get (super cook) flavor)",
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

func TestPrintClassWithSuperclass(t *testing.T) {
	doughnut := &ast.Variable{Name: identifier("Doughnut")}
	superCook := &ast.ExpressionStmt{Expression: &ast.Call{
		Callee: &ast.Super{Keyword: operator(token.Super, "super"), Method: identifier("cook")},
		Paren:  operator(token.RightParen, ")"),
	}}

	tests := []struct {
		name string
		stmt ast.Stmt
		want string
	}{
		{
			name: "given a superclass and no methods, prints the name, a less-than sign and the superclass",
			stmt: &ast.ClassStmt{Name: identifier("BostonCream"), Superclass: doughnut},
			want: "(class BostonCream < Doughnut)",
		},
		{
			name: "given a superclass and a method, prints the superclass before the methods",
			stmt: &ast.ClassStmt{
				Name:       identifier("BostonCream"),
				Superclass: doughnut,
				Methods:    []*ast.FunctionStmt{{Name: identifier("cook")}},
			},
			want: "(class BostonCream < Doughnut (fun cook ()))",
		},
		{
			name: "given a method that calls super, prints the super call in the body",
			stmt: &ast.ClassStmt{
				Name:       identifier("BostonCream"),
				Superclass: doughnut,
				Methods:    []*ast.FunctionStmt{{Name: identifier("cook"), Body: []ast.Stmt{superCook}}},
			},
			want: "(class BostonCream < Doughnut (fun cook () (expr (call (super cook)))))",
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

func TestPrintLambda(t *testing.T) {
	printA := &ast.PrintStmt{Expression: &ast.Variable{Name: identifier("a")}}
	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{
			name: "given a lambda without parameters and body, prints the word lambda and empty parentheses",
			expr: &ast.Lambda{Function: &ast.FunctionStmt{}},
			want: "(lambda ())",
		},
		{
			name: "given parameters, prints their names in order",
			expr: &ast.Lambda{Function: &ast.FunctionStmt{Params: []token.Token{identifier("a"), identifier("b")}}},
			want: "(lambda (a b))",
		},
		{
			name: "given a body, prints each statement after the parameters",
			expr: &ast.Lambda{Function: &ast.FunctionStmt{Params: []token.Token{identifier("a")}, Body: []ast.Stmt{printA}}},
			want: "(lambda (a) (print a))",
		},
		{
			name: "given a lambda as an argument, prints it inside the call",
			expr: &ast.Call{Callee: &ast.Variable{Name: identifier("apply")}, Arguments: []ast.Expr{&ast.Lambda{Function: &ast.FunctionStmt{}}}},
			want: "(call apply (lambda ()))",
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

func TestPrintListsAndIndexing(t *testing.T) {
	xs := &ast.Variable{Name: identifier("xs")}
	tests := []struct {
		name string
		expr ast.Expr
		want string
	}{
		{name: "given an empty list, prints the word list alone", expr: &ast.ListLiteral{}, want: "(list)"},
		{name: "given elements, prints them in order", expr: &ast.ListLiteral{Elements: []ast.Expr{number(1), number(2)}}, want: "(list 1 2)"},
		{name: "given a list inside a list, nests it", expr: &ast.ListLiteral{Elements: []ast.Expr{&ast.ListLiteral{Elements: []ast.Expr{number(1)}}}}, want: "(list (list 1))"},
		{name: "given an index, prints the object then the subscript", expr: &ast.Index{Object: xs, Index: number(0)}, want: "(index xs 0)"},
		{name: "given an index of an index, nests the first", expr: &ast.Index{Object: &ast.Index{Object: xs, Index: number(0)}, Index: number(1)}, want: "(index (index xs 0) 1)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ast.Print(tt.expr); got != tt.want {
				t.Errorf("Print = %q, want %q", got, tt.want)
			}
		})
	}
}
