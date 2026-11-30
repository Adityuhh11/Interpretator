package eval

import "github.com/Adityuhh11/Interpretator/ast"

// Class is a class declared in the Lox program, the value a "class" statement
// binds to its name. It is used as a pointer, for the same reason as Function
// (ADR-023, ADR-032): Lox values are compared with == on any, so a class equals only
// itself, and two declarations of the same name make two different classes.
//
// superclass is the class this one inherits from, or nil: there is no root class
// that every class has above it (ADR-036). It is a *Class, so a chain of superclasses
// ends at the first class that has nil.
//
// methods are the functions declared in the class body, by name. They belong to
// the class and not to each instance, so a thousand instances share one table;
// only the fields (see Instance) are per object.
type Class struct {
	name       string
	superclass *Class
	methods    map[string]*Function
}

func newClass(name string, superclass *Class, methods map[string]*Function) *Class {
	return &Class{name: name, superclass: superclass, methods: methods}
}

// findMethod returns the method called name: the class's own if it declares one,
// otherwise the one of the nearest superclass that does. Asking itself first is
// what makes overriding work, and asking up the chain is what makes inheriting
// work. The chain is as long as the classes written in the program, and it cannot
// loop: a class only gets a superclass that already existed when it was declared.
func (c *Class) findMethod(name string) (*Function, bool) {
	if method, found := c.methods[name]; found {
		return method, true
	}
	if c.superclass != nil {
		return c.superclass.findMethod(name)
	}
	return nil, false
}

// Arity is the arity of the initializer, because a class call hands its arguments
// to it. A class without an init takes no arguments.
func (c *Class) Arity() int {
	if initializer, found := c.findMethod(ast.InitializerName); found {
		return initializer.Arity()
	}
	return 0
}

// Call makes a new instance of the class. There is no "new" keyword: calling the
// class is how an object is made, so a class is a Callable like a function.
// Making an object is two steps, as in the book: the instance is allocated, then
// the initializer, if there is one, runs on it with the arguments of the call.
// The initializer is bound first so that "this" in it is the new instance. The
// result of the call is the instance whatever the initializer does, and an error
// in the initializer is the error of the call.
func (c *Class) Call(interpreter *Interpreter, arguments []any) (any, error) {
	instance := newInstance(c)
	if initializer, found := c.findMethod(ast.InitializerName); found {
		if _, err := initializer.bind(instance).Call(interpreter, arguments); err != nil {
			return nil, err
		}
	}
	return instance, nil
}

// String is what print shows for a class: its name, so "print Bagel;" gives
// "Bagel".
func (c *Class) String() string {
	return c.name
}

// Compile-time check that *Class is a Callable, and so also a fmt.Stringer.
var _ Callable = (*Class)(nil)
