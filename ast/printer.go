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
