package eval

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/token"
)

type Environment struct {
	values    map[string]any
	enclosing *Environment
}

func NewEnvironment() *Environment {
	return NewEnclosedEnvironment(nil)
}

func NewEnclosedEnvironment(enclosing *Environment) *Environment {
	return &Environment{values: make(map[string]any), enclosing: enclosing}
}

func (e *Environment) Define(name string, value any) {
	e.values[name] = value
}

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

// GetAt trusts the resolver's distance and panics if it is wrong (ADR-030).
func (e *Environment) GetAt(distance int, name string) any {
	return e.ancestorHolding(distance, name).values[name]
}

func (e *Environment) AssignAt(distance int, name string, value any) {
	e.ancestorHolding(distance, name).values[name] = value
}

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
