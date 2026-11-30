// Package resolver is the pass between parsing and running. It reads the syntax
// tree once, follows the scopes the way the program is written, and works out for
// every variable use how many scopes up its declaration is. The interpreter then
// finds the variable by that number instead of searching by name at run time. It
// changes nothing in the tree: the answer is a separate table (ADR-029).
package resolver

import (
	"errors"
	"fmt"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

// functionKind says what kind of function body the resolver is inside, so that
// "return" can be checked against it. It grows with the chapters: methods and
// initializers add their own kinds, because the rules for return differ.
type functionKind int

const (
	// notInFunction is top-level code, where "return" has nowhere to go.
	notInFunction functionKind = iota
	// plainFunction is the body of a "fun" declaration.
	plainFunction
	// methodFunction is the body of a method inside a class.
	methodFunction
	// initializerFunction is the body of the method called init. It gives back
	// its instance, so "return" there may not carry a value.
	initializerFunction
)

// classKind says whether the resolver is inside a class body, and whether that
// class has a superclass. That decides whether "this" and "super" mean anything.
type classKind int

const (
	// notInClass is everything outside a class declaration.
	notInClass classKind = iota
	// inClass is the body of a class without a superclass, including the methods
	// and whatever they contain.
	inClass
	// subclass is the body of a class with a superclass, the only place where
	// "super" has something to refer to.
	subclass
)

// resolver is the state of one Resolve call. It is created per call, so there is
// no package-level state.
type resolver struct {
	// scopes is a stack with the innermost block scope last. Each scope maps a
	// variable name to whether its declaration is finished. Only block scopes are
	// here: a name that is in none of them is taken to be a global, which the
	// interpreter looks up by name at run time.
	scopes []map[string]bool

	// locals is the result: for each variable use that refers to a local, the
	// number of scopes between the use and its declaration. A use that refers to a
	// global is not in the table (ADR-029).
	locals map[ast.Expr]int

	// errs are the mistakes found so far. The walk goes on after one, so a single
	// run reports them all (ADR-031).
	errs []error

	// currentFunction is the kind of the innermost function body being walked, or
	// notInFunction at top level. It started as a bool (ADR-035) and became a type
	// when chapter 12 added kinds of functions.
	currentFunction functionKind

	// currentClass is whether the walk is inside a class body, so that "this"
	// outside one can be reported.
	currentClass classKind
}

// Resolve walks statements and returns the table of depths for the variable uses
// that refer to locals. It does not run anything: a loop body is visited once and
// both branches of an if are visited, so it always ends. The error is every
// *Error found, joined, or nil; the table is only meaningful when there is none.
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
		// The name is defined before the body is walked, so a function can call
		// itself. That is safe where "var a = a;" is not: the body does not run
		// until the function is called, after the name exists.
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
		// Only a bug can reach this, never the user's program. See ADR-005.
		panic(fmt.Sprintf("resolver.resolveStatement: unknown statement %T", statement))
	}
}

func (r *resolver) resolveExpression(expression ast.Expr) {
	switch node := expression.(type) {
	case *ast.Literal:
		// Nothing below it to walk into.
	case *ast.Variable:
		if r.isBeingDeclared(node.Name) {
			r.report(node.Name, "Can't read local variable in its own initializer.")
		}
		r.resolveLocal(node, node.Name)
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
		// The value first, then the target, so a read inside the value is resolved
		// before the name it is assigned to.
		r.resolveExpression(node.Value)
		if r.isBeingDeclared(node.Name) {
			r.report(node.Name, "Can't assign to local variable in its own initializer.")
		}
		r.resolveLocal(node, node.Name)
	case *ast.Call:
		r.resolveExpression(node.Callee)
		for _, argument := range node.Arguments {
			r.resolveExpression(argument)
		}
	case *ast.This:
		r.resolveThis(node)
	case *ast.Super:
		r.resolveSuper(node)
	case *ast.Get:
		// Only the object is walked. The property name is looked up at run time,
		// on whatever value the object turns out to be, so there is nothing to
		// resolve for it.
		r.resolveExpression(node.Object)
	case *ast.Set:
		// Like Assign: the value first, then the place it is stored in.
		r.resolveExpression(node.Value)
		r.resolveExpression(node.Object)
	default:
		// Only a bug can reach this, never the user's program. See ADR-005.
		panic(fmt.Sprintf("resolver.resolveExpression: unknown expression %T", expression))
	}
}

// resolveThis checks that "this" is inside a class and resolves it like a local
// variable that every method has. Outside a class no scope holds that name, so
// nothing is recorded and the error is the only effect.
func (r *resolver) resolveThis(node *ast.This) {
	if r.currentClass == notInClass {
		r.report(node.Keyword, "Can't use 'this' outside of a class.")
	}
	r.resolveLocal(node, node.Keyword)
}

// resolveSuper checks that "super" is inside a subclass and resolves it like
// "this", as a local that the surrounding scopes hold. When it is an error no
// scope has it and nothing is recorded.
func (r *resolver) resolveSuper(node *ast.Super) {
	switch r.currentClass {
	case notInClass:
		r.report(node.Keyword, "Can't use 'super' outside of a class.")
	case inClass:
		r.report(node.Keyword, "Can't use 'super' in a class with no superclass.")
	}
	r.resolveLocal(node, node.Keyword)
}

// resolveClass declares and defines the class name first, so it is a local of
// the current scope when this is not top level and a method can mention its own
// class. The superclass, if there is one, is walked next, in the scope where the
// class is written. The methods are walked right away, once each, like any
// function body, inside one scope that holds "this" and, for a subclass, one more
// outside it that holds "super".
//
// The previous value of currentClass is put back at the end, not set to
// notInClass: a class inside a method must leave the outer method still inside a
// class, and "this" there still legal.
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

	// A subclass has one more scope, outside the one for "this", that holds
	// "super". The interpreter makes it once, when the class is declared, because
	// the superclass is a fact about the declaration; "this" is made again each
	// time a method is read. A class without a superclass has no such scope, which
	// is why "super" in it is an error.
	r.beginScope()
	r.innermostScope()[ast.SuperName] = true
	r.resolveMethods(class)
	r.endScope()
}

// resolveSuperclass walks the name after "<". It is read in the scope where the
// class is written, before the scopes of the class body, so its depth does not
// count them. Naming the class itself is an error and not only a style rule: the
// name is already declared by now, so the lookup would be recorded as a local at
// depth 0, but at run time the class does not exist yet while its superclass is
// evaluated.
func (r *resolver) resolveSuperclass(class *ast.ClassStmt) {
	if class.Superclass.Name.Lexeme == class.Name.Lexeme {
		r.report(class.Superclass.Name, "A class can't inherit from itself.")
	}
	r.resolveExpression(class.Superclass)
}

// resolveMethods walks the methods inside the one scope that holds "this". It is
// the scope that Function.bind makes at run time when a method is read from an
// instance, and the two have to stay in step: a method's own scope is its
// parameters and body, one scope inside this one.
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

// declare adds the name to the innermost scope as "not defined yet". There is
// nothing to do at top level: globals are not tracked, so declaring one twice is
// allowed. A name that is already in the innermost scope is an error, reported at
// the second one; the first declaration is replaced and the walk goes on.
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

// define marks the name as ready to use, once its initializer has been walked.
func (r *resolver) define(name token.Token) {
	scope := r.innermostScope()
	if scope == nil {
		return
	}
	scope[name.Lexeme] = true
}

// innermostScope is the scope that new declarations go into, or nil at top level,
// where globals are not tracked. Reading a name from the nil map finds nothing,
// which is the right answer there; writing to it would panic, so declare and
// define check for nil first.
func (r *resolver) innermostScope() map[string]bool {
	if len(r.scopes) == 0 {
		return nil
	}
	return r.scopes[len(r.scopes)-1]
}

// resolveLocal looks for name from the innermost scope outward and records how
// many scopes it had to step over to find it. If no scope has it the use is left
// out of the table, which is how a global is told apart from a local.
func (r *resolver) resolveLocal(use ast.Expr, name token.Token) {
	for index := len(r.scopes) - 1; index >= 0; index-- {
		if _, found := r.scopes[index][name.Lexeme]; found {
			r.locals[use] = len(r.scopes) - 1 - index
			return
		}
	}
}

// resolveFunction opens one scope for the parameters and the body together, the
// same single scope the interpreter makes for each call (Function.Call in eval
// builds it; the two must change together). For a method there is one more scope
// outside this one, which holds "this" (resolveClass and Function.bind). Unlike
// the interpreter, which runs the body only when the function is called, the
// resolver walks it right away, once.
//
// The previous value of currentFunction is put back at the end, not set to
// notInFunction: a function inside a function must leave the outer body still
// inside a function, and of the same kind.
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

// isBeingDeclared reports whether name is in the innermost scope but not defined
// yet, which means the use is inside the initializer of that very variable. Only
// the innermost scope is checked on purpose: a use inside a function body in the
// initializer is in the function's own, newer scope, and it is legal, because the
// body runs later, after the variable is defined. Checking every scope would
// reject that once functions can appear in initializers.
func (r *resolver) isBeingDeclared(name token.Token) bool {
	defined, found := r.innermostScope()[name.Lexeme]
	return found && !defined
}
