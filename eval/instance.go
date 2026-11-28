package eval

import "fmt"

// Instance is one object made by calling a class. It is used as a pointer (D54),
// so == on two Lox values is identity: an instance equals only itself, and every
// call of a class makes a new one. It is not a Callable, only a value; Stringify
// prints it through String.
type Instance struct {
	class *Class
}

func newInstance(class *Class) *Instance {
	return &Instance{class: class}
}

// String is what print shows for an instance: its class name and the word
// "instance", so "print Bagel();" gives "Bagel instance".
func (i *Instance) String() string {
	return i.class.name + " instance"
}

// Compile-time check that *Instance is a fmt.Stringer.
var _ fmt.Stringer = (*Instance)(nil)
