package eval

import "github.com/Adityuhh11/Interpretator/ast"

type Class struct {
	name       string
	superclass *Class
	methods    map[string]*Function
}

func newClass(name string, superclass *Class, methods map[string]*Function) *Class {
	return &Class{name: name, superclass: superclass, methods: methods}
}

func (c *Class) findMethod(name string) (*Function, bool) {
	if method, found := c.methods[name]; found {
		return method, true
	}
	if c.superclass != nil {
		return c.superclass.findMethod(name)
	}
	return nil, false
}

func (c *Class) Arity() int {
	if initializer, found := c.findMethod(ast.InitializerName); found {
		return initializer.Arity()
	}
	return 0
}

func (c *Class) Call(interpreter *Interpreter, arguments []any) (any, error) {
	instance := newInstance(c)
	if initializer, found := c.findMethod(ast.InitializerName); found {
		if _, err := initializer.bind(instance).Call(interpreter, arguments); err != nil {
			return nil, err
		}
	}
	return instance, nil
}

func (c *Class) String() string {
	return c.name
}

var _ Callable = (*Class)(nil)
