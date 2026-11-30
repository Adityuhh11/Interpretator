package eval

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/token"
)

// Instance is one object made by calling a class. It is used as a pointer (ADR-032),
// so == on two Lox values is identity: an instance equals only itself, and every
// call of a class makes a new one. It is not a Callable, only a value; Stringify
// prints it through String.
//
// fields holds the state of this one object, by name. A field exists from the
// first time it is set: there is no declaration, so an instance starts empty.
type Instance struct {
	class  *Class
	fields map[string]any
}

func newInstance(class *Class) *Instance {
	return &Instance{class: class, fields: make(map[string]any)}
}

// get returns the property called name: a field if there is one, otherwise a
// method of the class. Fields come first, so a field shadows a method of the same
// name. A field that holds nil is found, with the value nil: only a name that is
// neither a field nor a method is an error, which the book prefers to quietly
// returning nil because a misspelt name would otherwise hide a bug. The error is
// reported at the name token, which is why get takes the token and set only the
// text.
func (i *Instance) get(name token.Token) (any, error) {
	if value, found := i.fields[name.Lexeme]; found {
		return value, nil
	}
	if method, found := i.class.findMethod(name.Lexeme); found {
		return method.bind(i), nil
	}
	return nil, undefinedProperty(name)
}

// undefinedProperty is the error for a property name that nothing has: reading
// it from an instance, and looking it up with super, both report it the same way,
// at the name token.
func undefinedProperty(name token.Token) *RuntimeError {
	return &RuntimeError{Token: name, Message: "Undefined property '" + name.Lexeme + "'."}
}

// set stores value in the field called name, creating the field if it is new.
// Setting cannot fail for the user, so it returns nothing.
func (i *Instance) set(name string, value any) {
	i.fields[name] = value
}

// String is what print shows for an instance: its class name and the word
// "instance", so "print Bagel();" gives "Bagel instance".
func (i *Instance) String() string {
	return i.class.name + " instance"
}

// Compile-time check that *Instance is a fmt.Stringer.
var _ fmt.Stringer = (*Instance)(nil)
