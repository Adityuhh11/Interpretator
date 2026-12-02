// Package resolver is the third stage: it works out, for every local variable
// use, how many scopes out its declaration is, before anything runs.
package resolver

import (
	"errors"
	"fmt"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

type functionKind int

const (
	notInFunction functionKind = iota
	plainFunction
	methodFunction
	initializerFunction
)

type classKind int

const (
	notInClass classKind = iota
	inClass
	subclass
)

type resolver struct {
	scopes []map[string]bool

	locals map[ast.Expr]int

	errs []error

	currentFunction functionKind

	currentClass classKind
}

// Resolve returns, for each local variable use, the number of scopes between the
// use and its declaration; globals are left out. Errors are *Error values joined,
// or nil, and the program must not run when there are any.
func Resolve(statements []ast.Stmt) (map[ast.Expr]int, error) {
	r := &resolver{locals: make(map[ast.Expr]int)}
	r.resolveStatements(statements)
	return r.locals, errors.Join(r.errs...)
}

func (r *resolver) report(at token.Token, message string) {
	r.errs = append(r.errs, &Error{Token: at, Message: message})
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
		r.declare(node.Name)
		if node.Initializer != nil {
			r.resolveExpression(node.Initializer)
		}
		r.define(node.Name)
	case *ast.BlockStmt:
		r.beginScope()
		r.resolveStatements(node.Statements)
		r.endScope()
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
		r.declare(node.Name)
		r.define(node.Name)
		r.resolveFunction(node, plainFunction)
	case *ast.ClassStmt:
		r.resolveClass(node)
	case *ast.ReturnStmt:
		if r.currentFunction == notInFunction {
			r.report(node.Keyword, "Can't return from top-level code.")
		}
		if node.Value != nil {
			if r.currentFunction == initializerFunction {
				r.report(node.Keyword, "Can't return a value from an initializer.")
			}
			r.resolveExpression(node.Value)
		}
	default:
		panic(fmt.Sprintf("resolver.resolveStatement: unknown statement %T", statement))
	}
}

func (r *resolver) resolveExpressions(expressions []ast.Expr) {
	for _, expression := range expressions {
		r.resolveExpression(expression)
	}
}

func (r *resolver) resolveExpression(expression ast.Expr) {
	switch node := expression.(type) {
	case *ast.Literal:
	case *ast.Variable:
		r.resolveVariable(node)
	case *ast.Grouping:
		r.resolveExpression(node.Expression)
	case *ast.Lambda:
		r.resolveFunction(node.Function, plainFunction)
	case *ast.Unary:
		r.resolveExpression(node.Right)
	case *ast.Binary:
		r.resolveExpression(node.Left)
		r.resolveExpression(node.Right)
	case *ast.Logical:
		r.resolveExpression(node.Left)
		r.resolveExpression(node.Right)
	case *ast.Assign:
		r.resolveAssign(node)
	case *ast.Call:
		r.resolveExpression(node.Callee)
		r.resolveExpressions(node.Arguments)
	case *ast.This:
		r.resolveThis(node)
	case *ast.Super:
		r.resolveSuper(node)
	case *ast.Get:
		r.resolveExpression(node.Object)
	case *ast.ListLiteral:
		r.resolveExpressions(node.Elements)
	case *ast.Index:
		r.resolveExpression(node.Object)
		r.resolveExpression(node.Index)
	case *ast.Set:
		r.resolveExpression(node.Value)
		r.resolveExpression(node.Object)
	default:
		panic(fmt.Sprintf("resolver.resolveExpression: unknown expression %T", expression))
	}
}

func (r *resolver) resolveVariable(node *ast.Variable) {
	if r.isBeingDeclared(node.Name) {
		r.report(node.Name, "Can't read local variable in its own initializer.")
	}
	r.resolveLocal(node, node.Name)
}

func (r *resolver) resolveAssign(node *ast.Assign) {
	r.resolveExpression(node.Value)
	if r.isBeingDeclared(node.Name) {
		r.report(node.Name, "Can't assign to local variable in its own initializer.")
	}
	r.resolveLocal(node, node.Name)
}

func (r *resolver) resolveThis(node *ast.This) {
	if r.currentClass == notInClass {
		r.report(node.Keyword, "Can't use 'this' outside of a class.")
	}
	r.resolveLocal(node, node.Keyword)
}

func (r *resolver) resolveSuper(node *ast.Super) {
	switch r.currentClass {
	case notInClass:
		r.report(node.Keyword, "Can't use 'super' outside of a class.")
	case inClass:
		r.report(node.Keyword, "Can't use 'super' in a class with no superclass.")
	}
	r.resolveLocal(node, node.Keyword)
}

func (r *resolver) resolveClass(class *ast.ClassStmt) {
	enclosing := r.currentClass
	r.currentClass = inClass
	defer func() { r.currentClass = enclosing }()

	r.declare(class.Name)
	r.define(class.Name)

	if class.Superclass == nil {
		r.resolveMethods(class)
		return
	}

	r.currentClass = subclass
	r.resolveSuperclass(class)

	r.beginScope()
	r.innermostScope()[ast.SuperName] = true
	r.resolveMethods(class)
	r.endScope()
}

func (r *resolver) resolveSuperclass(class *ast.ClassStmt) {
	if class.Superclass.Name.Lexeme == class.Name.Lexeme {
		r.report(class.Superclass.Name, "A class can't inherit from itself.")
	}
	r.resolveExpression(class.Superclass)
}

// resolveMethods must build the same "this" scope as Function.bind in eval.
func (r *resolver) resolveMethods(class *ast.ClassStmt) {
	r.beginScope()
	r.innermostScope()[ast.ThisName] = true
	for _, method := range class.Methods {
		kind := methodFunction
		if method.HasInitializerName() {
			kind = initializerFunction
		}
		r.resolveFunction(method, kind)
	}
	r.endScope()
}

func (r *resolver) beginScope() {
	r.scopes = append(r.scopes, make(map[string]bool))
}

func (r *resolver) endScope() {
	r.scopes = r.scopes[:len(r.scopes)-1]
}

func (r *resolver) declare(name token.Token) {
	scope := r.innermostScope()
	if scope == nil {
		return
	}
	if _, found := scope[name.Lexeme]; found {
		r.report(name, "Already a variable with this name in this scope.")
	}
	scope[name.Lexeme] = false
}

func (r *resolver) define(name token.Token) {
	scope := r.innermostScope()
	if scope == nil {
		return
	}
	scope[name.Lexeme] = true
}

func (r *resolver) innermostScope() map[string]bool {
	if len(r.scopes) == 0 {
		return nil
	}
	return r.scopes[len(r.scopes)-1]
}

func (r *resolver) resolveLocal(use ast.Expr, name token.Token) {
	for index := len(r.scopes) - 1; index >= 0; index-- {
		if _, found := r.scopes[index][name.Lexeme]; found {
			r.locals[use] = len(r.scopes) - 1 - index
			return
		}
	}
}

func (r *resolver) resolveFunction(function *ast.FunctionStmt, kind functionKind) {
	enclosing := r.currentFunction
	r.currentFunction = kind
	defer func() { r.currentFunction = enclosing }()

	r.beginScope()
	for _, parameter := range function.Params {
		r.declare(parameter)
		r.define(parameter)
	}
	r.resolveStatements(function.Body)
	r.endScope()
}

func (r *resolver) isBeingDeclared(name token.Token) bool {
	defined, found := r.innermostScope()[name.Lexeme]
	return found && !defined
}
