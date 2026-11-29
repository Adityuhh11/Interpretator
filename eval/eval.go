// Package eval walks the syntax tree and produces values.
package eval

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/token"
)

// RuntimeError is a problem found while running a valid program, reported as a
// value instead of a panic.
type RuntimeError struct {
	Token   token.Token
	Message string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("%d:%d Runtime error at '%s': %s", e.Token.Line, e.Token.Column, e.Token.Lexeme, e.Message)
}

// Compile-time check that *RuntimeError is an error.
var _ error = (*RuntimeError)(nil)

// Evaluate walks expr and returns its Lox value: a float64, string, bool or nil.
// A nil value with a nil error is the Lox value nil; only the error says failure.
func (i *Interpreter) Evaluate(expr ast.Expr) (any, error) {
	switch node := expr.(type) {
	case *ast.Literal:
		// The scanner already stored the Lox value in the node.
		return node.Value, nil
	case *ast.Grouping:
		// Forward both results so a runtime error from inside the parentheses
		// reaches the caller unchanged.
		return i.Evaluate(node.Expression)
	case *ast.Unary:
		return i.evaluateUnary(node)
	case *ast.Binary:
		return i.evaluateBinary(node)
	case *ast.Variable:
		return i.lookUpVariable(node.Name, node)
	case *ast.Assign:
		return i.evaluateAssign(node)
	case *ast.Logical:
		return i.evaluateLogical(node)
	case *ast.Call:
		return i.evaluateCall(node)
	case *ast.This:
		// "this" is a local variable of the scope bind made, so it is looked up
		// by the depth the resolver recorded, like any other variable.
		return i.lookUpVariable(node.Keyword, node)
	case *ast.Super:
		return i.evaluateSuper(node)
	case *ast.Get:
		return i.evaluateGet(node)
	case *ast.Set:
		return i.evaluateSet(node)
	default:
		// Only a bug can reach this (a nil tree, or a node type without a case
		// here), never the user's program. Same rule as ast.Print, ADR-005.
		panic(fmt.Sprintf("eval.Evaluate: unknown expression %T", expr))
	}
}

// isTruthy follows Ruby (D20): only nil and false are falsey, so 0 and "" are
// truthy.
func isTruthy(value any) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case bool:
		return typed
	default:
		return true
	}
}

// evaluateAssign returns the assigned value, so an assignment can be used inside
// a larger expression: print a = 2; and a = b = 3; both work.
func (i *Interpreter) evaluateAssign(node *ast.Assign) (any, error) {
	value, err := i.Evaluate(node.Value)
	if err != nil {
		return nil, err
	}
	if distance, local := i.locals[node]; local {
		i.environment.AssignAt(distance, node.Name.Lexeme, value)
		return value, nil
	}
	if err := i.globals.Assign(node.Name, value); err != nil {
		return nil, err
	}
	return value, nil
}

// lookUpVariable reads a variable where the resolver said it is: a number of
// environments out from the current one, or in the globals when the resolver
// recorded nothing. Only the global lookup can fail for the user, because a global
// may not exist (yet); a local always does, which is why GetAt has no error.
//
// It takes the name and the expression separately because the resolver's table is
// keyed by the expression node, and more than one kind of node is looked up by a
// name: a variable, and "this".
func (i *Interpreter) lookUpVariable(name token.Token, expr ast.Expr) (any, error) {
	if distance, local := i.locals[expr]; local {
		return i.environment.GetAt(distance, name.Lexeme), nil
	}
	return i.globals.Get(name)
}

// evaluateLogical is and/or. Unlike evaluateBinary it evaluates the left side
// first and the right side only when the left value does not already decide the
// result, so a skipped side has no effect the program can see (D33).
//
// The result is one of the two operand values, not a bool: "hi" or 2 is "hi" and
// nil or "yes" is "yes". That keeps the "default value" idiom working, and the
// value always has the truthiness the caller needs.
func (i *Interpreter) evaluateLogical(node *ast.Logical) (any, error) {
	left, err := i.Evaluate(node.Left)
	if err != nil {
		return nil, err
	}

	switch node.Operator.Type {
	case token.Or:
		if isTruthy(left) {
			return left, nil
		}
	case token.And:
		if !isTruthy(left) {
			return left, nil
		}
	default:
		// The parser only builds Logical nodes for or and and, so only a bug gets
		// here.
		panic(fmt.Sprintf("eval.evaluateLogical: unknown operator %q", node.Operator.Lexeme))
	}

	// Reached when the left value did not decide: or with a falsey left, and with
	// a truthy left. The right side's value or error is then the whole result.
	return i.Evaluate(node.Right)
}

// evaluateCall runs a call in a fixed order: the callee, then the arguments from
// left to right, then the checks, then the call. An error in an earlier step wins
// over a mistake in a later one, so "missing(-nil)" reports the undefined
// callee. The checks come after the arguments because the book does it that way
// (Scheme and C leave the order open, so a program must not depend on it).
//
// The checks and the depth limit are reported at the closing ")" (node.Paren).
// The arity is checked here, once, and not inside every Callable, so no
// implementation can forget it and Call may assume it gets exactly Arity()
// arguments.
func (i *Interpreter) evaluateCall(node *ast.Call) (any, error) {
	callee, err := i.Evaluate(node.Callee)
	if err != nil {
		return nil, err
	}

	arguments, err := i.evaluateArguments(node.Arguments)
	if err != nil {
		return nil, err
	}

	function, isCallable := callee.(Callable)
	if !isCallable {
		return nil, &RuntimeError{Token: node.Paren, Message: "Can only call functions and classes."}
	}
	if len(arguments) != function.Arity() {
		return nil, &RuntimeError{
			Token:   node.Paren,
			Message: fmt.Sprintf("Expected %d arguments but got %d.", function.Arity(), len(arguments)),
		}
	}
	if i.callDepth >= maxCallDepth {
		return nil, &RuntimeError{Token: node.Paren, Message: "Stack overflow."}
	}
	i.callDepth++
	// Deferred so the count also goes back down when the call fails or returns.
	defer func() { i.callDepth-- }()
	return function.Call(i, arguments)
}

// evaluateGet reads a property. Only an instance has them: a number, a class or
// a function does not, and the error says so at the property name.
func (i *Interpreter) evaluateGet(node *ast.Get) (any, error) {
	object, err := i.Evaluate(node.Object)
	if err != nil {
		return nil, err
	}
	instance, isInstance := object.(*Instance)
	if !isInstance {
		return nil, &RuntimeError{Token: node.Name, Message: "Only instances have properties."}
	}
	return instance.get(node.Name)
}

// evaluateSuper is "super.name": the method is looked up in the superclass that
// the class declaration closed over, and bound to the current instance. The
// lookup starts at that superclass and not at the superclass of the instance's
// class, which is what lets a method written in B reach A even when the instance
// is a C (a C that inherits the method from B).
//
// The resolver recorded how many scopes up "super" is. "this" is always the scope
// directly inside it, because a subclass's scope for "super" and the scope bind
// makes for "this" are built next to each other (resolveClass, executeClass,
// Function.bind). If the layout ever changes, this distance - 1 is the line to
// change with it. The depth is trusted like every other (D51): a missing entry
// reads as depth 0, and GetAt panics when "super" is not there.
//
// The two type assertions cannot fail on their own. Only executeClass defines
// "super", and always with a *Class; only bind defines "this", and always with an
// *Instance; and "super" and "this" are keywords, so no program can define them
// itself. A wrong depth is therefore already caught by GetAt's own panic, which
// names the missing variable and the distance, so there is nothing to add here.
func (i *Interpreter) evaluateSuper(node *ast.Super) (any, error) {
	distance := i.locals[node]
	superclass := i.environment.GetAt(distance, ast.SuperName).(*Class)
	instance := i.environment.GetAt(distance-1, ast.ThisName).(*Instance)
	method, found := superclass.findMethod(node.Method.Lexeme)
	if !found {
		return nil, &RuntimeError{Token: node.Method, Message: "Undefined property '" + node.Method.Lexeme + "'."}
	}
	return method.bind(instance), nil
}

// evaluateSet stores a value in a field and returns it, so a set can be used
// inside a larger expression, like an assignment. The order is part of the
// language, because a program can see it: the object is evaluated first, then it
// is checked to be an instance, and only then is the value evaluated. A set on
// something that is not an instance therefore never runs the right-hand side.
func (i *Interpreter) evaluateSet(node *ast.Set) (any, error) {
	object, err := i.Evaluate(node.Object)
	if err != nil {
		return nil, err
	}
	instance, isInstance := object.(*Instance)
	if !isInstance {
		return nil, &RuntimeError{Token: node.Name, Message: "Only instances have fields."}
	}
	value, err := i.Evaluate(node.Value)
	if err != nil {
		return nil, err
	}
	instance.set(node.Name.Lexeme, value)
	return value, nil
}

// evaluateArguments evaluates the argument expressions from left to right and
// returns their values in the same order. It stops at the first error, so later
// arguments are not evaluated.
func (i *Interpreter) evaluateArguments(expressions []ast.Expr) ([]any, error) {
	values := make([]any, 0, len(expressions))
	for _, expression := range expressions {
		value, err := i.Evaluate(expression)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (i *Interpreter) evaluateUnary(node *ast.Unary) (any, error) {
	// The operand is evaluated before the operator is applied, so an error
	// inside it is reported first.
	operand, err := i.Evaluate(node.Right)
	if err != nil {
		return nil, err
	}

	switch node.Operator.Type {
	case token.Minus:
		number, isNumber := operand.(float64)
		if !isNumber {
			return nil, &RuntimeError{Token: node.Operator, Message: "Operand must be a number."}
		}
		return -number, nil
	case token.Bang:
		return !isTruthy(operand), nil
	default:
		// The parser only builds Unary nodes for - and !, so only a bug gets here.
		panic(fmt.Sprintf("eval.evaluateUnary: unknown operator %q", node.Operator.Lexeme))
	}
}

// numberOperands returns both values as float64, or a RuntimeError at the
// operator when either is not a number. It hands back the converted numbers so
// the caller does not repeat the type assertion.
func numberOperands(operator token.Token, left, right any) (float64, float64, error) {
	leftNumber, leftIsNumber := left.(float64)
	rightNumber, rightIsNumber := right.(float64)
	if !leftIsNumber || !rightIsNumber {
		return 0, 0, &RuntimeError{Token: operator, Message: "Operands must be numbers."}
	}
	return leftNumber, rightNumber, nil
}

// finiteNumber returns result as a Lox value, or a RuntimeError when the
// arithmetic overflowed to +Inf or -Inf. The scanner already rejects literals
// that are too big, so overflow in arithmetic is the only way Inf could enter a
// program; and with no Inf there is no Inf - Inf, so no NaN either. Together
// with the division-by-zero check this is what D21 promises.
func finiteNumber(operator token.Token, result float64) (any, error) {
	if math.IsInf(result, 0) {
		return nil, &RuntimeError{Token: operator, Message: "Number overflow."}
	}
	return result, nil
}

// arithmetic is the part - and * share: both operands must be numbers and the
// result must not overflow. The operator itself is passed in as apply.
func arithmetic(operator token.Token, left, right any, apply func(leftNumber, rightNumber float64) float64) (any, error) {
	leftNumber, rightNumber, err := numberOperands(operator, left, right)
	if err != nil {
		return nil, err
	}
	return finiteNumber(operator, apply(leftNumber, rightNumber))
}

// divide has its own function because it must reject a zero divisor before
// dividing, which apply in arithmetic cannot express.
func divide(operator token.Token, left, right any) (any, error) {
	leftNumber, rightNumber, err := numberOperands(operator, left, right)
	if err != nil {
		return nil, err
	}
	// Checked before dividing: float64 division by zero would give Inf or NaN
	// without any error (D21).
	if rightNumber == 0 {
		return nil, &RuntimeError{Token: operator, Message: "Division by zero."}
	}
	return finiteNumber(operator, leftNumber/rightNumber)
}

// add is + on two numbers or two strings. Unlike the other arithmetic
// operators it accepts strings, so it looks at the left type first and does not
// use numberOperands.
func add(operator token.Token, left, right any) (any, error) {
	switch leftValue := left.(type) {
	case float64:
		if rightNumber, isNumber := right.(float64); isNumber {
			return finiteNumber(operator, leftValue+rightNumber)
		}
	case string:
		if rightText, isText := right.(string); isText {
			return leftValue + rightText, nil
		}
	}
	return nil, &RuntimeError{Token: operator, Message: "Operands must be two numbers or two strings."}
}

// compare orders two numbers; strings and other types are not ordered (D20).
// Passing the comparison in as holds leaves no inner switch, so there is no
// branch that only a bug could reach.
func compare(operator token.Token, left, right any, holds func(leftNumber, rightNumber float64) bool) (any, error) {
	leftNumber, rightNumber, err := numberOperands(operator, left, right)
	if err != nil {
		return nil, err
	}
	return holds(leftNumber, rightNumber), nil
}

func (i *Interpreter) evaluateBinary(node *ast.Binary) (any, error) {
	// Both operands are evaluated, left first, before their types are checked,
	// so the order a program can observe is the order it is written in.
	left, err := i.Evaluate(node.Left)
	if err != nil {
		return nil, err
	}
	right, err := i.Evaluate(node.Right)
	if err != nil {
		return nil, err
	}

	switch node.Operator.Type {
	case token.Minus:
		return arithmetic(node.Operator, left, right, func(leftNumber, rightNumber float64) float64 {
			return leftNumber - rightNumber
		})
	case token.Star:
		return arithmetic(node.Operator, left, right, func(leftNumber, rightNumber float64) float64 {
			return leftNumber * rightNumber
		})
	case token.Slash:
		return divide(node.Operator, left, right)
	case token.Plus:
		return add(node.Operator, left, right)
	case token.Greater:
		return compare(node.Operator, left, right, func(leftNumber, rightNumber float64) bool {
			return leftNumber > rightNumber
		})
	case token.GreaterEqual:
		return compare(node.Operator, left, right, func(leftNumber, rightNumber float64) bool {
			return leftNumber >= rightNumber
		})
	case token.Less:
		return compare(node.Operator, left, right, func(leftNumber, rightNumber float64) bool {
			return leftNumber < rightNumber
		})
	case token.LessEqual:
		return compare(node.Operator, left, right, func(leftNumber, rightNumber float64) bool {
			return leftNumber <= rightNumber
		})
	case token.EqualEqual:
		// == on two `any` values is Lox's rule already: equal only when the types
		// and the values match, and nil equals nil. It cannot panic because Lox
		// values are only float64, string, bool and nil, all comparable.
		return left == right, nil
	case token.BangEqual:
		return left != right, nil
	default:
		// Only a bug gets here: the parser builds Binary nodes only for operators
		// that have a case above.
		panic(fmt.Sprintf("eval.evaluateBinary: unknown operator %q", node.Operator.Lexeme))
	}
}

// Stringify returns the text a Lox user sees for a value: nil as "nil", strings
// without quotes, numbers without a trailing ".0", functions as "<fn name>" or
// "<native fn>", and classes and their instances by their own String method.
func Stringify(value any) string {
	switch typed := value.(type) {
	case nil:
		return "nil"
	case bool:
		return strconv.FormatBool(typed)
	case string:
		return typed
	case float64:
		// 'f' never uses an exponent (fmt would print 1234567 as 1.234567e+06) and
		// -1 keeps the fewest digits that read back as the same number (D22).
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case fmt.Stringer:
		// Every value that is not a Go basic type prints itself: callables, classes
		// and instances. Not every one of them is a Callable (an instance is not),
		// which is why the case is fmt.Stringer and not Callable (D55).
		return typed.String()
	default:
		// Only a bug can hand over another Go type; Evaluate never produces one.
		panic(fmt.Sprintf("eval.Stringify: unsupported value %T", value))
	}
}
