package eval

import (
	"fmt"

	"github.com/Adityuhh11/Interpretator/token"
)

type Instance struct {
	class  *Class
	fields map[string]any
}

func newInstance(class *Class) *Instance {
	return &Instance{class: class, fields: make(map[string]any)}
}

func (i *Instance) get(name token.Token) (any, error) {
	if value, found := i.fields[name.Lexeme]; found {
		return value, nil
	}
	if method, found := i.class.findMethod(name.Lexeme); found {
		return method.bind(i), nil
	}
	return nil, undefinedProperty(name)
}

func undefinedProperty(name token.Token) *RuntimeError {
	return &RuntimeError{Token: name, Message: "Undefined property '" + name.Lexeme + "'."}
}

func (i *Instance) set(name string, value any) {
	i.fields[name] = value
}

func (i *Instance) String() string {
	return i.class.name + " instance"
}

var _ fmt.Stringer = (*Instance)(nil)
