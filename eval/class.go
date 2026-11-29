package eval

// Class is a class declared in the Lox program, the value a "class" statement
// binds to its name. It is used as a pointer, for the same reason as Function
// (D38, D54): Lox values are compared with == on any, so a class equals only
// itself, and two declarations of the same name make two different classes.
//
// methods are the functions declared in the class body, by name. They belong to
// the class and not to each instance, so a thousand instances share one table;
// only the fields (see Instance) are per object.
type Class struct {
	name    string
	methods map[string]*Function
}

func newClass(name string, methods map[string]*Function) *Class {
	return &Class{name: name, methods: methods}
}

// findMethod returns the method called name, if the class declares one.
func (c *Class) findMethod(name string) (*Function, bool) {
	method, found := c.methods[name]
	return method, found
}

// Arity is 0: a class takes no arguments yet. It will take the arguments of its
// initializer once classes have one.
func (c *Class) Arity() int {
	return 0
}

// Call makes a new instance of the class. There is no "new" keyword: calling the
// class is how an object is made, so a class is a Callable like a function.
func (c *Class) Call(_ *Interpreter, _ []any) (any, error) {
	return newInstance(c), nil
}

// String is what print shows for a class: its name, so "print Bagel;" gives
// "Bagel".
func (c *Class) String() string {
	return c.name
}

// Compile-time check that *Class is a Callable, and so also a fmt.Stringer.
var _ Callable = (*Class)(nil)
