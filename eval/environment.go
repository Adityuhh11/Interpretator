package eval

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/token"
)

// Environment stores the value of each variable by name. Each block gets its own
// Environment whose enclosing field points at the surrounding one, so the
// environments form a chain from the innermost scope out to the global one.
type Environment struct {
	values    map[string]any
	enclosing *Environment // nil for the global environment
}

// NewEnvironment returns an empty global Environment, with nothing around it.
func NewEnvironment() *Environment {
	return NewEnclosedEnvironment(nil)
}

// NewEnclosedEnvironment returns an empty Environment for a nested scope. Names
// it does not hold itself are looked up in enclosing.
func NewEnclosedEnvironment(enclosing *Environment) *Environment {
	return &Environment{values: make(map[string]any), enclosing: enclosing}
}

// Define binds name to value in this scope only. A new variable always lives in
// the innermost scope, so an inner Define shadows an outer variable without
// touching it. Defining a name that already exists in this scope replaces its
// value, as the book does (ADR-016): a typo is not caught, but redeclaring is easy.
func (e *Environment) Define(name string, value any) {
	e.values[name] = value
}

// Get returns the value of the variable named by the token, looking in this
// scope first and then outward, or a *RuntimeError when no scope defines it. The
// comma-ok lookup is needed because the value nil is a real Lox value: "var a;"
// defines a as nil.
func (e *Environment) Get(name token.Token) (any, error) {
	value, defined := e.values[name.Lexeme]
	if defined {
		return value, nil
	}
	if e.enclosing != nil {
		return e.enclosing.Get(name)
	}
	return nil, undefinedVariable(name)
}

// Assign gives an existing variable a new value in the nearest scope that holds
// it, or returns a *RuntimeError when no scope does. Unlike Define it never
// creates a variable, so a typo in "a = 1" is an error and not a new global.
func (e *Environment) Assign(name token.Token, value any) error {
	if _, defined := e.values[name.Lexeme]; defined {
		e.values[name.Lexeme] = value
		return nil
	}
	if e.enclosing != nil {
		return e.enclosing.Assign(name, value)
	}
	return undefinedVariable(name)
}

func undefinedVariable(name token.Token) *RuntimeError {
	return &RuntimeError{Token: name, Message: "Undefined variable '" + name.Lexeme + "'."}
}

// GetAt returns the variable name from the scope exactly distance steps out from
// this one (0 is this scope). It never searches: the resolver already worked out
// which scope holds the variable, and this is what makes a use mean the same
// declaration every time. A distance that does not lead to the name is a bug in
// our code, not in the user's program, so it panics (ADR-030).
func (e *Environment) GetAt(distance int, name string) any {
	return e.ancestorHolding(distance, name).values[name]
}

// AssignAt gives the variable name in the scope distance steps out a new value.
// Like Assign it never creates a variable, and like GetAt it panics when the
// distance is wrong (ADR-030). The name is a string, not a token: nothing here can
// fail for the user, so there is no position to report.
func (e *Environment) AssignAt(distance int, name string, value any) {
	e.ancestorHolding(distance, name).values[name] = value
}

// ancestorHolding walks distance steps outward and checks that name is there. The
// comma-ok check matters because nil is a real value: a missing name and a
// variable holding nil must not look the same.
func (e *Environment) ancestorHolding(distance int, name string) *Environment {
	environment := e.ancestor(distance)
	if _, defined := environment.values[name]; !defined {
		panic(fmt.Sprintf("eval.Environment: no variable %q at distance %d", name, distance))
	}
	return environment
}

func (e *Environment) ancestor(distance int) *Environment {
	environment := e
	for range distance {
		if environment.enclosing == nil {
			panic(fmt.Sprintf("eval.Environment: distance %d is longer than the chain", distance))
		}
		environment = environment.enclosing
	}
	return environment
}
