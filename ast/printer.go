package ast

import (
	"fmt"
	"strconv"
	"strings"
)

// Print returns expr in prefix notation with one pair of parentheses per node,
// for example "(* (- 123) (group 45.67))". It is pure: it only builds a string.
func Print(expr Expr) string {
	switch node := expr.(type) {
	case *Literal:
		return printLiteral(node.Value)
	case *Unary:
		return parenthesize(node.Operator.Lexeme, node.Right)
	case *Grouping:
		return parenthesize("group", node.Expression)
	case *Binary:
		return parenthesize(node.Operator.Lexeme, node.Left, node.Right)
	case *Variable:
		return node.Name.Lexeme
	case *Assign:
		return parenthesize("= "+node.Name.Lexeme, node.Value)
	case *Logical:
		// Same shape as Binary. The two differ in how they are evaluated, not in
		// how they are printed.
		return parenthesize(node.Operator.Lexeme, node.Left, node.Right)
	case *Call:
		// The callee comes first, as a child like the arguments: it is an
		// expression too, so f(1)(2) prints as (call (call f 1) 2).
		return parenthesize("call", append([]Expr{node.Callee}, node.Arguments...)...)
	case *Get:
		// The name is text, not an expression, so parenthesize (which prints
		// children with Print) does not fit and the pieces are joined by hand.
		return "(get " + Print(node.Object) + " " + node.Name.Lexeme + ")"
	case *Set:
		return "(set " + Print(node.Object) + " " + node.Name.Lexeme + " " + Print(node.Value) + ")"
	case *This:
		return "this"
	case *Super:
		return "(super " + node.Method.Lexeme + ")"
	default:
		// Only a bug can reach this (a nil Expr, or a new node type without a
		// case here), never the user's program. See ADR-005.
		panic(fmt.Sprintf("ast.Print: unknown expression %T", expr))
	}
}

func printLiteral(value any) string {
	switch typed := value.(type) {
	case nil:
		return "nil"
	case float64:
		// 'f' avoids the exponent form fmt would use for large numbers, and -1
		// keeps the fewest digits that read back as the same value.
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		return fmt.Sprint(typed)
	}
}

// parenthesize prints "(name child child ...)". It calls Print on each child,
// so the recursion follows the shape of the tree.
func parenthesize(name string, children ...Expr) string {
	var builder strings.Builder
	builder.WriteString("(" + name)
	for _, child := range children {
		builder.WriteString(" " + Print(child))
	}
	builder.WriteString(")")
	return builder.String()
}

// PrintStatement returns stmt in the same prefix notation as Print, for example
// "(print (+ 1 2))", "(var a 1)" or "(block (print a))". It is pure and is used
// by tests and debugging output.
func PrintStatement(stmt Stmt) string {
	switch node := stmt.(type) {
	case *ExpressionStmt:
		return parenthesize("expr", node.Expression)
	case *PrintStmt:
		return parenthesize("print", node.Expression)
	case *VarStmt:
		if node.Initializer == nil {
			return "(var " + node.Name.Lexeme + ")"
		}
		return parenthesize("var "+node.Name.Lexeme, node.Initializer)
	case *BlockStmt:
		parts := []string{"block"}
		for _, inner := range node.Statements {
			parts = append(parts, PrintStatement(inner))
		}
		return "(" + strings.Join(parts, " ") + ")"
	case *IfStmt:
		parts := []string{"if", Print(node.Condition), PrintStatement(node.ThenBranch)}
		// ElseBranch is the nil interface when the source has no else.
		if node.ElseBranch != nil {
			parts = append(parts, PrintStatement(node.ElseBranch))
		}
		return "(" + strings.Join(parts, " ") + ")"
	case *WhileStmt:
		return "(while " + Print(node.Condition) + " " + PrintStatement(node.Body) + ")"
	case *FunctionStmt:
		return printFunction(node)
	case *ReturnStmt:
		// Value is the nil interface for a bare "return;".
		if node.Value == nil {
			return "(return)"
		}
		return parenthesize("return", node.Value)
	case *ClassStmt:
		return printClass(node)
	default:
		// Only a bug can reach this, never the user's program. See ADR-005.
		panic(fmt.Sprintf("ast.PrintStatement: unknown statement %T", stmt))
	}
}

// printFunction prints "(fun name (param param) statement ...)". The parameters
// get their own parentheses so a function with none still shows "()" and the
// body cannot be mistaken for a parameter.
func printFunction(node *FunctionStmt) string {
	names := make([]string, 0, len(node.Params))
	for _, param := range node.Params {
		names = append(names, param.Lexeme)
	}
	parts := []string{"fun", node.Name.Lexeme, "(" + strings.Join(names, " ") + ")"}
	for _, statement := range node.Body {
		parts = append(parts, PrintStatement(statement))
	}
	return "(" + strings.Join(parts, " ") + ")"
}

// printClass prints "(class Name method method ...)", each method in the shape of
// a function, because a method is a FunctionStmt. A class with a superclass has
// "< Superclass" after its name, as in the source.
func printClass(node *ClassStmt) string {
	parts := []string{"class", node.Name.Lexeme}
	if node.Superclass != nil {
		parts = append(parts, "<", Print(node.Superclass))
	}
	for _, method := range node.Methods {
		parts = append(parts, printFunction(method))
	}
	return "(" + strings.Join(parts, " ") + ")"
}
