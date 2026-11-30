package ast

import "fmt"

func PrintRPN(expr Expr) string {
	switch node := expr.(type) {
	case *Literal:
		return printLiteral(node.Value)
	case *Grouping:
		return PrintRPN(node.Expression)
	case *Binary:
		return fmt.Sprintf("%s %s %s", PrintRPN(node.Left), PrintRPN(node.Right), node.Operator.Lexeme)
	case *Unary:
		return fmt.Sprintf("%s %s", PrintRPN(node.Right), node.Operator.Lexeme)
	default:
		panic(fmt.Sprintf("ast.PrintRPN: unknown expression %T", expr))
	}
}
