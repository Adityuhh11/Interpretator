package ast

import (
	"fmt"
	"strconv"
	"strings"
)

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
		return parenthesize(node.Operator.Lexeme, node.Left, node.Right)
	case *Call:
		return parenthesize("call", append([]Expr{node.Callee}, node.Arguments...)...)
	case *Lambda:
		return printLambda(node)
	case *ListLiteral:
		return parenthesize("list", node.Elements...)
	case *Index:
		return parenthesize("index", node.Object, node.Index)
	case *Get:
		return "(get " + Print(node.Object) + " " + node.Name.Lexeme + ")"
	case *Set:
		return "(set " + Print(node.Object) + " " + node.Name.Lexeme + " " + Print(node.Value) + ")"
	case *This:
		return "this"
	case *Super:
		return "(super " + node.Method.Lexeme + ")"
	default:
		panic(fmt.Sprintf("ast.Print: unknown expression %T", expr))
	}
}

func printLiteral(value any) string {
	switch typed := value.(type) {
	case nil:
		return "nil"
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		return fmt.Sprint(typed)
	}
}

func parenthesize(name string, children ...Expr) string {
	var builder strings.Builder
	builder.WriteString("(" + name)
	for _, child := range children {
		builder.WriteString(" " + Print(child))
	}
	builder.WriteString(")")
	return builder.String()
}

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
		if node.ElseBranch != nil {
			parts = append(parts, PrintStatement(node.ElseBranch))
		}
		return "(" + strings.Join(parts, " ") + ")"
	case *WhileStmt:
		return "(while " + Print(node.Condition) + " " + PrintStatement(node.Body) + ")"
	case *FunctionStmt:
		return printFunction(node)
	case *ReturnStmt:
		if node.Value == nil {
			return "(return)"
		}
		return parenthesize("return", node.Value)
	case *ClassStmt:
		return printClass(node)
	default:
		panic(fmt.Sprintf("ast.PrintStatement: unknown statement %T", stmt))
	}
}

func printFunction(node *FunctionStmt) string {
	return printFunctionParts("fun", node, node.Name.Lexeme)
}

func printLambda(node *Lambda) string {
	return printFunctionParts("lambda", node.Function)
}

func printFunctionParts(keyword string, node *FunctionStmt, name ...string) string {
	names := make([]string, 0, len(node.Params))
	for _, param := range node.Params {
		names = append(names, param.Lexeme)
	}
	parts := append([]string{keyword}, name...)
	parts = append(parts, "("+strings.Join(names, " ")+")")
	for _, statement := range node.Body {
		parts = append(parts, PrintStatement(statement))
	}
	return "(" + strings.Join(parts, " ") + ")"
}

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
