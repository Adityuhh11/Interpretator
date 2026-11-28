package eval

import "fmt"

// Class is a class declared in the Lox program, the value a "class" statement
// binds to its name. It is used as a pointer, for the same reason as Function
// (D38, D54): Lox values are compared with == on any, so a class equals only
// itself, and two declarations of the same name make two different classes.
type Class struct {
	name string
}

func newClass(name string) *Class {
	return &Class{name: name}
}

// String is what print shows for a class: its name, so "print Bagel;" gives
// "Bagel".
func (c *Class) String() string {
	return c.name
}

// Compile-time check that *Class is a fmt.Stringer, which is all Stringify needs
// to print it (D55).
var _ fmt.Stringer = (*Class)(nil)
