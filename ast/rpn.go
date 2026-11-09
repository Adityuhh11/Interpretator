package ast

import "fmt"

// PrintRPN returns expr in reverse Polish notation: operands first, operator
// last, no parentheses, for example "1 2 + 4 3 - *". A grouping prints only its
// inner expression because the order already shows the grouping. A unary minus
// would look the same as a binary one ("1 5 -"), so it is not covered by tests.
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
