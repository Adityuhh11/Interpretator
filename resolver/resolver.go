// Package resolver is the pass between parsing and running. It reads the syntax
// tree once, follows the scopes the way the program is written, and works out for
// every variable use how many scopes up its declaration is. The interpreter then
// finds the variable by that number instead of searching by name at run time. It
// changes nothing in the tree: the answer is a separate table (D45, D47).
package resolver

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/ast"
)

// resolver is the state of one Resolve call. It is created per call, so there is
// no package-level state.
type resolver struct {
	// locals is the result: for each variable use that refers to a local, the
	// number of scopes between the use and its declaration. A use that refers to a
	// global is not in the table (D47).
	locals map[ast.Expr]int
}

// Resolve walks statements and returns the table of depths for the variable uses
// that refer to locals. It does not run anything: a loop body is visited once and
// both branches of an if are visited, so it always ends.
func Resolve(statements []ast.Stmt) (map[ast.Expr]int, error) {
	r := &resolver{locals: make(map[ast.Expr]int)}
	r.resolveStatements(statements)
	return r.locals, nil
}

func (r *resolver) resolveStatements(statements []ast.Stmt) {
	for _, statement := range statements {
		r.resolveStatement(statement)
	}
}

func (r *resolver) resolveStatement(statement ast.Stmt) {
	switch node := statement.(type) {
	case *ast.ExpressionStmt:
		r.resolveExpression(node.Expression)
	case *ast.PrintStmt:
		r.resolveExpression(node.Expression)
	case *ast.VarStmt:
		if node.Initializer != nil {
			r.resolveExpression(node.Initializer)
		}
	case *ast.BlockStmt:
		r.resolveStatements(node.Statements)
	case *ast.IfStmt:
		r.resolveExpression(node.Condition)
		r.resolveStatement(node.ThenBranch)
		if node.ElseBranch != nil {
			r.resolveStatement(node.ElseBranch)
		}
	case *ast.WhileStmt:
		r.resolveExpression(node.Condition)
		r.resolveStatement(node.Body)
	case *ast.FunctionStmt:
		r.resolveStatements(node.Body)
	case *ast.ReturnStmt:
		if node.Value != nil {
			r.resolveExpression(node.Value)
		}
	default:
		// Only a bug can reach this, never the user's program. See ADR-005.
		panic(fmt.Sprintf("resolver.resolveStatement: unknown statement %T", statement))
	}
}

func (r *resolver) resolveExpression(expression ast.Expr) {
	switch node := expression.(type) {
	case *ast.Literal, *ast.Variable:
		// Nothing below them to walk into.
	case *ast.Grouping:
		r.resolveExpression(node.Expression)
	case *ast.Unary:
		r.resolveExpression(node.Right)
	case *ast.Binary:
		r.resolveExpression(node.Left)
		r.resolveExpression(node.Right)
	case *ast.Logical:
		// Both sides are visited: the resolver reads the program, it does not run
		// it, so there is no short circuit here.
		r.resolveExpression(node.Left)
		r.resolveExpression(node.Right)
	case *ast.Assign:
		r.resolveExpression(node.Value)
	case *ast.Call:
		r.resolveExpression(node.Callee)
		for _, argument := range node.Arguments {
			r.resolveExpression(argument)
		}
	default:
		// Only a bug can reach this, never the user's program. See ADR-005.
		panic(fmt.Sprintf("resolver.resolveExpression: unknown expression %T", expression))
	}
}
