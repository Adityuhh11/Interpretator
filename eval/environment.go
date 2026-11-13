package eval

import "github.com/Adityuhh11/Interpretator/token"

// Environment stores the value of each variable by name.
type Environment struct {
	values map[string]any
}

// NewEnvironment returns an empty Environment.
func NewEnvironment() *Environment {
	return &Environment{values: make(map[string]any)}
}

// Define binds name to value. Defining a name that already exists replaces its
// value, as the book does (D30): a typo is not caught, but redeclaring is easy.
func (e *Environment) Define(name string, value any) {
	e.values[name] = value
}

// Get returns the value of the variable named by the token, or a *RuntimeError
// when no such variable was defined. The comma-ok lookup is needed because the
// value nil is a real Lox value: "var a;" defines a as nil.
func (e *Environment) Get(name token.Token) (any, error) {
	value, defined := e.values[name.Lexeme]
	if !defined {
		return nil, &RuntimeError{Token: name, Message: "Undefined variable '" + name.Lexeme + "'."}
	}
	return value, nil
}
