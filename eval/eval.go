package eval

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/autograd"
	"github.com/Adityuhh11/Interpretator/token"
)

type RuntimeError struct {
	Token   token.Token
	Message string
}

func (e *RuntimeError) Error() string {
	return fmt.Sprintf("%d:%d Runtime error at '%s': %s", e.Token.Line, e.Token.Column, e.Token.Lexeme, e.Message)
}

var _ error = (*RuntimeError)(nil)

func (i *Interpreter) Evaluate(expr ast.Expr) (any, error) {
	switch node := expr.(type) {
	case *ast.Literal:
		return node.Value, nil
	case *ast.Grouping:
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
	case *ast.Lambda:
		return newFunction(node.Function, i.environment, false), nil
	case *ast.ListLiteral:
		return i.evaluateListLiteral(node)
	case *ast.Index:
		return i.evaluateIndex(node)
	case *ast.This:
		return i.lookUpVariable(node.Keyword, node)
	case *ast.Super:
		return i.evaluateSuper(node)
	case *ast.Get:
		return i.evaluateGet(node)
	case *ast.Set:
		return i.evaluateSet(node)
	default:
		panic(fmt.Sprintf("eval.Evaluate: unknown expression %T", expr))
	}
}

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

func (i *Interpreter) lookUpVariable(name token.Token, expr ast.Expr) (any, error) {
	if distance, local := i.locals[expr]; local {
		return i.environment.GetAt(distance, name.Lexeme), nil
	}
	return i.globals.Get(name)
}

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
		panic(fmt.Sprintf("eval.evaluateLogical: unknown operator %q", node.Operator.Lexeme))
	}

	return i.Evaluate(node.Right)
}

// callableFor returns value as something that can be called with argumentCount
// arguments, or the message that says why it cannot.
func callableFor(value any, argumentCount int) (Callable, string) {
	function, isCallable := value.(Callable)
	if !isCallable {
		return nil, "Can only call functions and classes."
	}
	if argumentCount != function.Arity() {
		return nil, fmt.Sprintf("Expected %d arguments but got %d.", function.Arity(), argumentCount)
	}
	return function, ""
}

func (i *Interpreter) evaluateCall(node *ast.Call) (any, error) {
	callee, err := i.Evaluate(node.Callee)
	if err != nil {
		return nil, err
	}

	arguments, err := i.evaluateExpressions(node.Arguments)
	if err != nil {
		return nil, err
	}

	function, problem := callableFor(callee, len(arguments))
	if problem != "" {
		return nil, &RuntimeError{Token: node.Paren, Message: problem}
	}
	if i.callDepth >= maxCallDepth {
		return nil, &RuntimeError{Token: node.Paren, Message: "Stack overflow."}
	}
	i.callDepth++
	defer func() { i.callDepth-- }()
	result, err := function.Call(i, arguments)
	if failure, isFailure := errors.AsType[*nativeFailure](err); isFailure {
		return nil, &RuntimeError{Token: node.Paren, Message: failure.Error()}
	}
	return result, err
}

func (i *Interpreter) evaluateGet(node *ast.Get) (any, error) {
	object, err := i.Evaluate(node.Object)
	if err != nil {
		return nil, err
	}
	if value, isValue := object.(*autograd.Value); isValue {
		return valueProperty(value, node.Name)
	}
	if tensor, isTensor := object.(*autograd.Tensor); isTensor {
		return tensorProperty(tensor, node.Name)
	}
	if list, isList := object.(*List); isList {
		return i.listProperty(list, node.Name)
	}
	instance, isInstance := object.(*Instance)
	if !isInstance {
		return nil, &RuntimeError{Token: node.Name, Message: "Only instances have properties."}
	}
	return instance.get(node.Name)
}

func (i *Interpreter) evaluateSuper(node *ast.Super) (any, error) {
	distance := i.locals[node]
	superclass := i.environment.GetAt(distance, ast.SuperName).(*Class)
	instance := i.environment.GetAt(distance-1, ast.ThisName).(*Instance)
	method, found := superclass.findMethod(node.Method.Lexeme)
	if !found {
		return nil, undefinedProperty(node.Method)
	}
	return method.bind(instance), nil
}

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

func (i *Interpreter) evaluateExpressions(expressions []ast.Expr) ([]any, error) {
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
		panic(fmt.Sprintf("eval.evaluateUnary: unknown operator %q", node.Operator.Lexeme))
	}
}

func numberOperands(operator token.Token, left, right any) (float64, float64, error) {
	leftNumber, leftIsNumber := left.(float64)
	rightNumber, rightIsNumber := right.(float64)
	if !leftIsNumber || !rightIsNumber {
		return 0, 0, &RuntimeError{Token: operator, Message: "Operands must be numbers."}
	}
	return leftNumber, rightNumber, nil
}

func finiteNumber(operator token.Token, result float64) (any, error) {
	if math.IsInf(result, 0) {
		return nil, &RuntimeError{Token: operator, Message: "Number overflow."}
	}
	return result, nil
}

func arithmetic(operator token.Token, left, right any, apply func(leftNumber, rightNumber float64) float64) (any, error) {
	leftNumber, rightNumber, err := numberOperands(operator, left, right)
	if err != nil {
		return nil, err
	}
	return finiteNumber(operator, apply(leftNumber, rightNumber))
}

func divisionOperands(operator token.Token, left, right any) (float64, float64, error) {
	leftNumber, rightNumber, err := numberOperands(operator, left, right)
	if err != nil {
		return 0, 0, err
	}
	if rightNumber == 0 {
		return 0, 0, &RuntimeError{Token: operator, Message: "Division by zero."}
	}
	return leftNumber, rightNumber, nil
}

func divide(operator token.Token, left, right any) (any, error) {
	dividend, divisor, err := divisionOperands(operator, left, right)
	if err != nil {
		return nil, err
	}
	return finiteNumber(operator, dividend/divisor)
}

func remainder(operator token.Token, left, right any) (any, error) {
	dividend, divisor, err := divisionOperands(operator, left, right)
	if err != nil {
		return nil, err
	}
	return math.Mod(dividend, divisor), nil
}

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

func compare(operator token.Token, left, right any, holds func(leftNumber, rightNumber float64) bool) (any, error) {
	leftNumber, rightNumber, err := numberOperands(operator, left, right)
	if err != nil {
		return nil, err
	}
	return holds(leftNumber, rightNumber), nil
}

func (i *Interpreter) evaluateBinary(node *ast.Binary) (any, error) {
	left, err := i.Evaluate(node.Left)
	if err != nil {
		return nil, err
	}
	right, err := i.Evaluate(node.Right)
	if err != nil {
		return nil, err
	}
	if result, handled, err := tensorBinary(node.Operator, left, right); handled {
		return result, err
	}
	if result, handled, err := differentiableBinary(node.Operator, left, right); handled {
		return result, err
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
	case token.Percent:
		return remainder(node.Operator, left, right)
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
		return valuesEqual(left, right), nil
	case token.BangEqual:
		return !valuesEqual(left, right), nil
	default:
		panic(fmt.Sprintf("eval.evaluateBinary: unknown operator %q", node.Operator.Lexeme))
	}
}

func Stringify(value any) string {
	switch typed := value.(type) {
	case nil:
		return "nil"
	case bool:
		return strconv.FormatBool(typed)
	case string:
		return typed
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case *autograd.Tensor:
		return stringifyTensor(typed)
	case fmt.Stringer:
		return typed.String()
	default:
		panic(fmt.Sprintf("eval.Stringify: unsupported value %T", value))
	}
}
