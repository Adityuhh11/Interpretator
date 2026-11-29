package eval_test

import "testing"

// Exercise 12.7. Declaring a class creates the value and binds the name, the way
// a function declaration does; nothing in the body runs. A class prints as its
// name, and like a function it is compared by identity.
func TestInterpretClassDeclaration(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a class, shows its name", source: "class Bagel {} print Bagel;", wantOutput: "Bagel\n"},
		{name: "given a class with a method, runs nothing at declaration", source: "class A { f() { print 1; } }", wantOutput: ""},
		{name: "given a class in a variable, shows the same class", source: "class A {} var B = A; print B;", wantOutput: "A\n"},
		{name: "given a class compared with itself, is equal", source: "class A {} print A == A;", wantOutput: "true\n"},
		{name: "given two classes, is not equal", source: "class A {} class B {} print A == B;", wantOutput: "false\n"},
		{name: "given a name declared again, the old class is not equal to the new one", source: "class A {} var old = A; class A {} print old == A;", wantOutput: "false\n"},
		{name: "given a class and a function, is not equal", source: "class A {} fun f() {} print A == f;", wantOutput: "false\n"},
		{name: "given a class as a condition, is truthy", source: `class A {} if (A) print "yes";`, wantOutput: "yes\n"},
		{name: "given a class declared in a block, is visible inside the block", source: "{ class A {} print A; }", wantOutput: "A\n"},
		{name: "given a class declared in a block, is not visible after it", source: "{ class A {} } print A;", wantError: "1:22 Runtime error at 'A': Undefined variable 'A'."},
		{name: "given a class in arithmetic, reports it at the operator", source: "class A {} print A + 1;", wantError: "1:20 Runtime error at '+': Operands must be two numbers or two strings."},
	})
}

// Exercise 12.8. Calling a class makes a new instance of it; there is no "new"
// keyword. Every call makes a different instance, and an instance, like a class,
// is compared by identity.
func TestInterpretClassCall(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a class call, shows the instance as its class name and the word instance", source: "class Bagel {} print Bagel();", wantOutput: "Bagel instance\n"},
		{name: "given an instance in a variable, shows the same instance", source: "class A {} var a = A(); print a;", wantOutput: "A instance\n"},
		{name: "given two classes, each instance shows its own class name", source: "class A {} class B {} print A(); print B();", wantOutput: "A instance\nB instance\n"},
		{name: "given an instance compared with itself, is equal", source: "class A {} var a = A(); print a == a;", wantOutput: "true\n"},
		{name: "given a copy in a variable, is equal", source: "class A {} var a = A(); var b = a; print a == b;", wantOutput: "true\n"},
		{name: "given two calls of one class, makes two different instances", source: "class A {} print A() == A();", wantOutput: "false\n"},
		{name: "given an instance and its class, is not equal", source: "class A {} print A() == A;", wantOutput: "false\n"},
		{name: "given an instance as a condition, is truthy", source: `class A {} if (A()) print "yes";`, wantOutput: "yes\n"},
		{name: "given a class call inside a function, returns the instance", source: "class A {} fun make() { return A(); } print make();", wantOutput: "A instance\n"},
		{name: "given an argument, reports the expected and actual count at the closing parenthesis", source: "class A {} A(1);", wantError: "1:15 Runtime error at ')': Expected 0 arguments but got 1."},
		{name: "given an instance called like a function, rejects it", source: "class A {} var a = A(); a();", wantError: "1:27 Runtime error at ')': Can only call functions and classes."},
	})
}

// Exercise 12.12 and 12.13. Fields live on the instance and can be created by
// assigning to them: there is no declaration. A get reads one back, and a set is
// an expression whose value is the value stored.
func TestInterpretFields(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a field set, a get reads it back", source: "class A {} var a = A(); a.x = 1; print a.x;", wantOutput: "1\n"},
		{name: "given a set used as an expression, its value is the stored value", source: "class A {} var a = A(); print a.x = 3;", wantOutput: "3\n"},
		{name: "given a chain of sets, stores the value in both fields", source: "class A {} var a = A(); a.x = a.y = 4; print a.x; print a.y;", wantOutput: "4\n4\n"},
		{name: "given a field set twice, keeps the later value", source: "class A {} var a = A(); a.x = 1; a.x = 2; print a.x;", wantOutput: "2\n"},
		{name: "given a field set to nil, the field exists and reads as nil", source: "class A {} var a = A(); a.x = nil; print a.x;", wantOutput: "nil\n"},
		{name: "given a string in a field, reads the string back", source: `class A {} var a = A(); a.x = "hi"; print a.x;`, wantOutput: "hi\n"},
		{name: "given a field computed from itself, reads then writes", source: "class A {} var a = A(); a.n = 1; a.n = a.n + 1; print a.n;", wantOutput: "2\n"},
		{name: "given two instances, each has its own fields", source: "class A {} var a = A(); var b = A(); a.x = 1; b.x = 2; print a.x; print b.x;", wantOutput: "1\n2\n"},
		{name: "given a copy of an instance, shares the fields because it is the same object", source: "class A {} var a = A(); var b = a; b.x = 5; print a.x;", wantOutput: "5\n"},
		{name: "given an instance passed to a function, the function can set a field of it", source: "class A {} fun setX(o) { o.x = 7; } var a = A(); setX(a); print a.x;", wantOutput: "7\n"},
		{name: "given an instance in a field, chains gets and sets through it", source: "class A {} var a = A(); a.next = A(); a.next.v = 2; print a.next.v;", wantOutput: "2\n"},
		{name: "given a get on the result of a call, reads the field of the returned instance", source: "class A {} fun make() { var a = A(); a.v = 1; return a; } print make().v;", wantOutput: "1\n"},
		{name: "given a function stored in a field, calls it through the field", source: `class A {} fun hi() { print "hi"; } var a = A(); a.f = hi; a.f();`, wantOutput: "hi\n"},
		{name: "given a field named like a variable, keeps them apart", source: "var x = 1; class A {} var a = A(); a.x = 2; print x; print a.x;", wantOutput: "1\n2\n"},
	})
}

// Exercise 12.12. A get can fail in two ways, both reported at the property name:
// the object is not an instance, or it has no such field. Only an instance has
// properties: numbers, nil, strings, functions and classes do not.
func TestInterpretGetErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a get on a number, reports that only instances have properties", source: "var n = 1; n.x;", wantError: "1:14 Runtime error at 'x': Only instances have properties."},
		{name: "given a get on nil, reports that only instances have properties", source: "nil.x;", wantError: "1:5 Runtime error at 'x': Only instances have properties."},
		{name: "given a get on a string, reports that only instances have properties", source: `"s".x;`, wantError: "1:5 Runtime error at 'x': Only instances have properties."},
		{name: "given a get on a function, reports that only instances have properties", source: "fun f() {} f.x;", wantError: "1:14 Runtime error at 'x': Only instances have properties."},
		{name: "given a get on a native function, reports that only instances have properties", source: "clock.x;", wantError: "1:7 Runtime error at 'x': Only instances have properties."},
		{name: "given a get on a class, reports that only instances have properties", source: "class A {} A.x;", wantError: "1:14 Runtime error at 'x': Only instances have properties."},
		{name: "given a get on a field that holds a number, reports that only instances have properties", source: "class A {} var a = A(); a.n = 1; a.n.x;", wantError: "1:38 Runtime error at 'x': Only instances have properties."},
		{name: "given a field that was never set, reports it as undefined", source: "class A {} var a = A(); print a.x;", wantError: "1:33 Runtime error at 'x': Undefined property 'x'."},
		{name: "given a chain with a missing first field, reports the first one", source: "class A {} var a = A(); a.b.c;", wantError: "1:27 Runtime error at 'b': Undefined property 'b'."},
		{name: "given a field set on one instance, another instance does not have it", source: "class A {} var a = A(); a.x = 1; var b = A(); print b.x;", wantError: "1:55 Runtime error at 'x': Undefined property 'x'."},
	})
}

// Exercise 12.13. A set on something that is not an instance fails at the
// property name, and the order of evaluation is part of the language: the object
// first, then the check that it is an instance, then the value. So the value of a
// failed set is never evaluated (no output from say), while for a good set the
// object is evaluated before the value.
func TestInterpretSetErrorsAndOrder(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a set on a number, reports that only instances have fields", source: "var n = 1; n.x = 2;", wantError: "1:14 Runtime error at 'x': Only instances have fields."},
		{name: "given a set on a class, reports that only instances have fields", source: "class A {} A.x = 1;", wantError: "1:14 Runtime error at 'x': Only instances have fields."},
		{
			name:       "given a set on a non-instance, does not evaluate the value",
			source:     `var n = 1; fun say(v) { print v; return v; } n.x = say("value");`,
			wantOutput: "",
			wantError:  "1:48 Runtime error at 'x': Only instances have fields.",
		},
		{
			name:       "given a set on an instance, evaluates the object before the value",
			source:     `class A {} fun obj() { print "object"; return A(); } fun say(v) { print v; return v; } obj().x = say("value");`,
			wantOutput: "object\nvalue\n",
		},
		{name: "given an error in the value, reports it at its own position", source: "class A {} var a = A(); a.x = missing;", wantError: "1:31 Runtime error at 'missing': Undefined variable 'missing'."},
		{
			name:       "given an error in the object, does not evaluate the value",
			source:     "fun say(v) { print v; return v; } missing.x = say(1);",
			wantOutput: "",
			wantError:  "1:35 Runtime error at 'missing': Undefined variable 'missing'.",
		},
	})
}

// Exercise 12.14. Methods live on the class, not on the instance: reading a name
// on an instance looks at its fields first and then at the methods of its class.
// These cases use no "this" yet, so a method here is a function reached through
// an instance.
func TestInterpretMethods(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a method, calling it through an instance runs its body", source: `class A { f() { print "f"; } } A().f();`, wantOutput: "f\n"},
		{name: "given a method with parameters, passes the arguments and returns the value", source: "class A { add(a, b) { return a + b; } } print A().add(1, 2);", wantOutput: "3\n"},
		{name: "given a method read without a call, shows it as a function", source: "class A { f() {} } print A().f;", wantOutput: "<fn f>\n"},
		{name: "given a method stored in a variable, calls it later", source: `class A { f() { print "f"; } } var m = A().f; m();`, wantOutput: "f\n"},
		{name: "given two classes with a method of the same name, each class uses its own", source: `class A { f() { print "A"; } } class B { f() { print "B"; } } A().f(); B().f();`, wantOutput: "A\nB\n"},
		{name: "given a method declared twice in one class, the later one wins", source: "class A { f() { print 1; } f() { print 2; } } A().f();", wantOutput: "2\n"},
		{name: "given a method and a field of the same name, the field shadows the method", source: `class A { f() { print "method"; } } var a = A(); a.f = 1; print a.f;`, wantOutput: "1\n"},
		{name: "given a field that holds a function, the call runs the function and not the method", source: `class A { f() { print "method"; } } fun g() { print "field"; } var a = A(); a.f = g; a.f();`, wantOutput: "field\n"},
		{name: "given a method that reads a global, finds it at call time", source: `var x = "outer"; class A { f() { print x; } } A().f();`, wantOutput: "outer\n"},
		{name: "given a method of a local class that reads a local around it, finds it", source: `{ var x = "local"; class A { f() { print x; } } A().f(); }`, wantOutput: "local\n"},
		{name: "given a method that makes an instance of its own class, finds the class (global)", source: "class A { make() { return A(); } } print A().make();", wantOutput: "A instance\n"},
		{name: "given a method that makes an instance of its own class, finds the class (local)", source: "{ class A { make() { return A(); } } print A().make(); }", wantOutput: "A instance\n"},
		{name: "given a method with a wrong number of arguments, reports it at the closing parenthesis", source: "class A { f(a) {} } A().f();", wantError: "1:27 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given a name that is neither a field nor a method, reports it as undefined", source: "class A {} A().f();", wantError: "1:16 Runtime error at 'f': Undefined property 'f'."},
		{name: "given a method read on the class itself, reports that only instances have properties", source: "class A { f() {} } A.f;", wantError: "1:22 Runtime error at 'f': Only instances have properties."},
	})
}

// Exercise 12.15 and 12.18. A method is a function that remembers the instance it
// was read from: reading it makes a bound method, a new function whose closure
// has "this" in it. The instance is fixed at the read, not at the call, so the
// method keeps it when it is stored, passed around or copied to another object.
func TestInterpretThis(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a method that prints a field of this, reads it from the instance", source: `class Person { sayName() { print this.name; } } var jane = Person(); jane.name = "Jane"; jane.sayName();`, wantOutput: "Jane\n"},
		{name: "given a method stored in a variable, still knows its instance", source: `class Person { sayName() { print this.name; } } var jane = Person(); jane.name = "Jane"; var m = jane.sayName; m();`, wantOutput: "Jane\n"},
		{
			name:       "given the book's example, a method copied to another object keeps its own instance",
			source:     `class Person { sayName() { print this.name; } } var jane = Person(); jane.name = "Jane"; var bill = Person(); bill.name = "Bill"; bill.sayName = jane.sayName; bill.sayName();`,
			wantOutput: "Jane\n",
		},
		{name: "given a method that returns this, gives back the instance it was called on", source: "class A { me() { return this; } } var a = A(); print a.me() == a;", wantOutput: "true\n"},
		{name: "given a method that prints this, shows the instance", source: "class A { me() { print this; } } A().me();", wantOutput: "A instance\n"},
		{name: "given a method that sets a field of this, the instance has it after the call", source: "class A { setX(v) { this.x = v; } } var a = A(); a.setX(3); print a.x;", wantOutput: "3\n"},
		{name: "given a method that calls another method through this, runs it on the same instance", source: `class A { f() { return this.g(); } g() { return "g"; } } print A().f();`, wantOutput: "g\n"},
		{name: "given two instances, each method call sees its own instance", source: "class A { show() { print this.n; } } var a = A(); var b = A(); a.n = 1; b.n = 2; a.show(); b.show();", wantOutput: "1\n2\n"},
		{name: "given a function inside a method, keeps this", source: "class A { make() { fun inner() { print this.n; } return inner; } } var a = A(); a.n = 5; var f = a.make(); f();", wantOutput: "5\n"},
		{name: "given a class inside a method, this in the inner method is the inner instance", source: "class Outer { make() { class Inner { who() { print this; } } Inner().who(); } } Outer().make();", wantOutput: "Inner instance\n"},
		{name: "given a method of a local class, reads a local around the class and this", source: `{ var x = "local"; class A { f() { print x; print this; } } A().f(); }`, wantOutput: "local\nA instance\n"},
		{name: "given a method with parameters, reads the parameter and this", source: "class A { add(n) { return this.base + n; } } var a = A(); a.base = 10; print a.add(5);", wantOutput: "15\n"},
		{name: "given the same method read twice, makes two different bound functions", source: "class A { f() {} } var a = A(); print a.f == a.f;", wantOutput: "false\n"},
		{name: "given a missing property read through this, reports it at the name", source: "class A { f() { return this.missing; } } A().f();", wantError: "1:29 Runtime error at 'missing': Undefined property 'missing'."},
	})
}

// Exercise 12.19. Making an object takes two steps: the class call allocates an
// instance, then runs the method called init on it, with the arguments of the
// call. The call still gives back the instance, and the class takes as many
// arguments as init does. A class without init takes none.
func TestInterpretInitializer(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an init, calling the class runs it", source: `class A { init() { print "init"; } } A();`, wantOutput: "init\n"},
		{name: "given an init with parameters, passes the arguments of the call", source: "class A { init(a, b) { print a + b; } } A(1, 2);", wantOutput: "3\n"},
		{name: "given an init that sets a field, the instance has it", source: "class A { init(n) { this.n = n; } } var a = A(5); print a.n;", wantOutput: "5\n"},
		{name: "given an init, the call runs it first and still gives back the instance", source: `class A { init() { print "init"; } } print A();`, wantOutput: "init\nA instance\n"},
		{name: "given two calls, runs init each time", source: `class A { init() { print "init"; } } A(); A();`, wantOutput: "init\ninit\n"},
		{name: "given an init with an early bare return, stops there", source: "class A { init() { print 1; return; print 2; } } A();", wantOutput: "1\n"},
		{name: "given an init that reads a local around a local class, finds it", source: `{ var x = "local"; class A { init() { print x; } } A(); }`, wantOutput: "local\n"},
		{name: "given too few arguments for init, reports the expected and actual count", source: "class A { init(a) {} } A();", wantError: "1:26 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given too many arguments for init, reports the expected and actual count", source: "class A { init(a) {} } A(1, 2);", wantError: "1:30 Runtime error at ')': Expected 1 arguments but got 2."},
		{name: "given an init that fails, the call fails with its error", source: "class A { init() { print missing; } } A();", wantError: "1:26 Runtime error at 'missing': Undefined variable 'missing'."},
		{name: "given an init that makes an instance of its own class, stops with a stack overflow", source: "class A { init() { A(); } } A();", wantError: "1:22 Runtime error at ')': Stack overflow."},
	})
}

// Exercise 12.20. init is a method like any other, so it can also be called
// directly on an instance. A call like that, and a bare "return;" in init, give
// back the instance (this) and not nil, as in the book. Only a method called init
// of a class is an initializer: the flag is set where the class is declared, not
// found by the name at every call, so a plain function named init is not one.
func TestInterpretInitializerGivesBackThis(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a direct call of init, runs it again and gives back the instance", source: `class A { init() { print "init"; } } var a = A(); print a.init();`, wantOutput: "init\ninit\nA instance\n"},
		{name: "given a direct call of init, the value is the same instance", source: "class A { init() {} } var a = A(); print a.init() == a;", wantOutput: "true\n"},
		{name: "given a bare return in init, a direct call still gives back the instance", source: "class A { init() { return; } } var a = A(); print a.init() == a;", wantOutput: "true\n"},
		{name: "given an early return in init, the call of the class still gives back the instance", source: "class A { init(x) { if (x) return; this.y = 1; } } print A(true);", wantOutput: "A instance\n"},
		{name: "given an early return in init, the rest of the body is skipped, and a later direct call runs it", source: "class A { init(x) { if (x) return; this.y = 1; } } var a = A(true); a.init(false); print a.y;", wantOutput: "1\n"},
		{name: "given init read into a variable, calling it later gives back its instance", source: "class A { init() {} } var a = A(); var m = a.init; print m() == a;", wantOutput: "true\n"},
		{name: "given a direct call of init with arguments, sets up the instance again", source: "class A { init(n) { this.n = n; } } var a = A(1); a.init(2); print a.n;", wantOutput: "2\n"},
		{name: "given init read without a call, shows it as a function", source: "class A { init() {} } print A().init;", wantOutput: "<fn init>\n"},
		{name: "given a method that is not init, a call without return gives nil", source: "class A { f() {} } print A().f();", wantOutput: "nil\n"},
		{name: "given a method that is not init, a bare return gives nil", source: "class A { f() { return; } } print A().f();", wantOutput: "nil\n"},
		{name: "given a function named init outside a class, it is an ordinary function", source: "fun init() { return 1; } print init();", wantOutput: "1\n"},
		{name: "given a function named init inside an init, it is an ordinary function", source: "class A { init() { fun init() { return 1; } print init(); } } A();", wantOutput: "1\n"},
	})
}

// Exercise 12.22. Whole programs that use classes the way a user would, through
// the real scanner, parser, resolver and interpreter. They pin how the pieces
// work together: classes and instances are ordinary values (passed, stored,
// returned, compared by identity), state lives in fields and is reached through
// this, and methods can recurse, chain and close over this.
func TestInterpretClassPrograms(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a class passed to a function, the function can call it", source: "fun make(c) { return c(); } class A {} print make(A);", wantOutput: "A instance\n"},
		{name: "given a class stored in a field, calls it through the field", source: "class A {} class B {} var b = B(); b.k = A; print b.k();", wantOutput: "A instance\n"},
		{name: "given a class declared in a function and returned, the caller can use it", source: "fun make() { class Local { hi() { print \"hi\"; } } return Local; } make()().hi();", wantOutput: "hi\n"},
		{name: "given a class that makes an instance of another class in init, keeps it in a field", source: "class A {} class B { init() { this.a = A(); } } print B().a;", wantOutput: "A instance\n"},
		{name: "given instances of two classes, they are not equal", source: "class A {} class B {} print A() == B();", wantOutput: "false\n"},
		{name: "given a global class name reused for a variable, the variable replaces it", source: "class A {} var A = 1; print A;", wantOutput: "1\n"},
		{name: "given a counter class, each instance counts on its own", source: "class Counter { init() { this.n = 0; } inc() { this.n = this.n + 1; return this.n; } } var c = Counter(); print c.inc(); print c.inc(); var d = Counter(); print d.inc();", wantOutput: "1\n2\n1\n"},
		{name: "given a method that returns a function over this, the function shares the instance state", source: "class A { init() { this.n = 0; } counter() { fun inc() { this.n = this.n + 1; return this.n; } return inc; } } var a = A(); var inc = a.counter(); print inc(); print inc(); print a.n;", wantOutput: "1\n2\n2\n"},
		{name: "given methods that return this, calls chain", source: "class A { init() { this.n = 0; } add(k) { this.n = this.n + k; return this; } } print A().add(1).add(2).n;", wantOutput: "3\n"},
		{name: "given an init that calls a method, the method runs on the new instance", source: "class A { init() { this.setup(); } setup() { this.x = 1; } } print A().x;", wantOutput: "1\n"},
		{name: "given a set as the value of a method, returns the stored value", source: "class A { f() { return this.x = 5; } } print A().f();", wantOutput: "5\n"},
		{name: "given an instance that holds itself, the field is the same instance", source: "class A {} var a = A(); a.self = a; print a.self.self == a;", wantOutput: "true\n"},
		{name: "given instances made in a loop, each is a new object", source: "class A {} for (var i = 0; i < 3; i = i + 1) { var a = A(); a.n = i; print a.n; }", wantOutput: "0\n1\n2\n"},
		{name: "given a recursive method, each call has its own parameters and the same this", source: "class A { fact(n) { if (n <= 1) return 1; return n * this.fact(n - 1); } } print A().fact(5);", wantOutput: "120\n"},
		{name: "given two methods that call each other through this, they find each other", source: "class A { even(n) { if (n == 0) return true; return this.odd(n - 1); } odd(n) { if (n == 0) return false; return this.even(n - 1); } } print A().even(10);", wantOutput: "true\n"},
		{name: "given a method that recurses for ever, stops with a stack overflow at the recursive call", source: "class A { f() { return this.f(); } } A().f();", wantError: "1:31 Runtime error at ')': Stack overflow."},
		{name: "given an error inside a method, reports it at its own position", source: "class A { f() { return -nil; } } A().f();", wantError: "1:24 Runtime error at '-': Operand must be a number."},
	})
}

// Exercise 13.6. Declaring a subclass evaluates its superclass name and keeps the
// class it finds; nothing in either body runs. Methods are not inherited yet (that
// is 13.7), so these cases only look at the class and its instances.
func TestInterpretSubclassDeclaration(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a subclass, shows its own name and not the superclass name", source: "class A {} class B < A {} print B;", wantOutput: "B\n"},
		{name: "given a subclass call, makes an instance of the subclass", source: "class A {} class B < A {} print B();", wantOutput: "B instance\n"},
		{name: "given a subclass and its superclass, they are different classes", source: "class A {} class B < A {} print A == B;", wantOutput: "false\n"},
		{name: "given a subclass declared in a block, is visible inside the block", source: "{ class A {} class B < A {} print B; }", wantOutput: "B\n"},
		{name: "given a superclass reached through a variable, accepts it because the value is a class", source: "class A {} var C = A; class B < C {} print B;", wantOutput: "B\n"},
		{name: "given a chain of three classes, declares each", source: "class A {} class B < A {} class C < B {} print C;", wantOutput: "C\n"},
		{name: "given methods in both classes, runs nothing at declaration", source: "class A { f() { print 1; } } class B < A { g() { print 2; } }", wantOutput: ""},
	})
}

// Exercise 13.6. The superclass name is an ordinary expression, so it can hold any
// value, and only a class is accepted. The error is at the superclass name, the
// same token the resolver uses for its own errors, and a name that does not exist
// is the usual undefined variable.
func TestInterpretSuperclassMustBeAClass(t *testing.T) {
	const notAClass = "Superclass must be a class."
	assertPrograms(t, []programCase{
		{name: "given a string, rejects it", source: `var NotAClass = "I am totally not a class"; class Subclass < NotAClass {}`, wantError: "1:62 Runtime error at 'NotAClass': " + notAClass},
		{name: "given a number, rejects it", source: "var n = 1; class A < n {}", wantError: "1:22 Runtime error at 'n': " + notAClass},
		{name: "given nil, rejects it", source: "var n; class A < n {}", wantError: "1:18 Runtime error at 'n': " + notAClass},
		{name: "given a function, rejects it", source: "fun f() {} class A < f {}", wantError: "1:22 Runtime error at 'f': " + notAClass},
		{name: "given an instance, rejects it because only the class can be inherited from", source: "class A {} var a = A(); class B < a {}", wantError: "1:35 Runtime error at 'a': " + notAClass},
		{name: "given a local that is not a class, rejects it", source: "{ var n = 1; class A < n {} }", wantError: "1:24 Runtime error at 'n': " + notAClass},
		{name: "given a name that does not exist, reports it as undefined", source: "class B < Missing {}", wantError: "1:11 Runtime error at 'Missing': Undefined variable 'Missing'."},
	})
}

// Exercise 13.7. A method is looked up on the class first and then on its
// superclass, and so on up the chain, so the nearest class that has the name
// wins. That is both inheriting (a subclass has the methods of its superclass)
// and overriding (a method of the subclass hides one of the same name above it).
func TestInterpretInheritedMethods(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a method of the superclass, a subclass instance can call it", source: `class A { f() { print "A.f"; } } class B < A {} B().f();`, wantOutput: "A.f\n"},
		{name: "given a method in both classes, the subclass method wins", source: `class A { f() { print "A"; } } class B < A { f() { print "B"; } } B().f();`, wantOutput: "B\n"},
		{name: "given an overridden method, the superclass keeps its own for its own instances", source: `class A { f() { print "A"; } } class B < A { f() { print "B"; } } A().f();`, wantOutput: "A\n"},
		{name: "given three classes, a method two levels up is found", source: `class A { f() { print "A"; } } class B < A {} class C < B {} C().f();`, wantOutput: "A\n"},
		{name: "given a method in the middle of the chain, the nearest one wins", source: `class A { f() { print "A"; } } class B < A { f() { print "B"; } } class C < B {} C().f();`, wantOutput: "B\n"},
		{name: "given methods in both classes, an instance can call both", source: `class A { f() { print "A.f"; } } class B < A { g() { print "B.g"; } } var b = B(); b.f(); b.g();`, wantOutput: "A.f\nB.g\n"},
		{name: "given an inherited method read without a call, shows it as a function", source: "class A { f() {} } class B < A {} print B().f;", wantOutput: "<fn f>\n"},
		{name: "given an inherited method stored in a variable, calls it later", source: `class A { f() { print "A.f"; } } class B < A {} var m = B().f; m();`, wantOutput: "A.f\n"},
		{name: "given an inherited method that returns a value, passes arguments and returns it", source: "class A { add(a, b) { return a + b; } } class B < A {} print B().add(1, 2);", wantOutput: "3\n"},
		{name: "given an inherited method that reads this, this is the subclass instance", source: `class A { name() { return this.n; } } class B < A {} var b = B(); b.n = "x"; print b.name();`, wantOutput: "x\n"},
		{name: "given a field and an inherited method of one name, the field shadows the method", source: `class A { f() { print "method"; } } class B < A {} var b = B(); b.f = 1; print b.f;`, wantOutput: "1\n"},
		{name: "given classes declared in a block, finds the inherited method", source: `{ class A { f() { print "A"; } } class B < A {} B().f(); }`, wantOutput: "A\n"},
		{name: "given an instance of the subclass, shows the subclass name", source: "class A {} class B < A {} print B();", wantOutput: "B instance\n"},
		{name: "given a method of the subclass, the superclass does not have it", source: "class A {} class B < A { g() {} } A().g();", wantError: "1:39 Runtime error at 'g': Undefined property 'g'."},
	})
}

// Exercise 13.7. The method "this.g()" is looked up on the instance, which is a
// subclass instance, so an inherited method that calls another method of the
// same object runs the override if there is one. This is dynamic dispatch, and it
// works with no extra code because "this" is the instance and not the class that
// wrote the method.
func TestInterpretInheritedMethodCallsAnOverride(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a method of the superclass that calls an overridden method, runs the override", source: `class A { f() { this.g(); } g() { print "A.g"; } } class B < A { g() { print "B.g"; } } B().f();`, wantOutput: "B.g\n"},
		{name: "given the same method on a superclass instance, runs the original", source: `class A { f() { this.g(); } g() { print "A.g"; } } class B < A { g() { print "B.g"; } } A().f();`, wantOutput: "A.g\n"},
	})
}

// Exercise 13.7. A class call runs the init it finds, and the lookup now goes up
// the chain, so a subclass without its own init takes the arguments of its
// superclass's init. A subclass init replaces it, as for any method.
func TestInterpretInheritedInitializer(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a subclass without init, runs the init of the superclass with the arguments", source: "class A { init(x) { this.x = x; } } class B < A {} print B(5).x;", wantOutput: "5\n"},
		{name: "given a subclass without init, takes the arity of the superclass init", source: "class A { init(x) {} } class B < A {} B();", wantError: "1:41 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given no init anywhere in the chain, takes no arguments", source: "class A {} class B < A {} B(1);", wantError: "1:30 Runtime error at ')': Expected 0 arguments but got 1."},
		{name: "given an init in both classes, runs only the one of the subclass", source: `class A { init() { print "A.init"; } } class B < A { init() { print "B.init"; } } B();`, wantOutput: "B.init\n"},
		{name: "given init called directly on a subclass instance, still gives back the instance", source: "class A { init() {} } class B < A {} var b = B(); print b.init() == b;", wantOutput: "true\n"},
	})
}

// Exercise 13.8 and 13.11. super.name starts the method lookup in the superclass
// of the class whose body contains the word, and runs the method on the current
// instance. That is a fact about where the word is written, not about the class of
// the instance: the superclass is fixed when the class is declared, while "this" is
// fixed when a method is read. The two cases that show it are the book's A, B, C
// classes (C().test() must reach A) and the redeclared superclass name.
func TestInterpretSuper(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given the book's example, calls the superclass method and then goes on",
			source:     `class Doughnut { cook() { print "Fry until golden brown."; } } class BostonCream < Doughnut { cook() { super.cook(); print "Pipe full of custard and coat with chocolate."; } } BostonCream().cook();`,
			wantOutput: "Fry until golden brown.\nPipe full of custard and coat with chocolate.\n",
		},
		{
			name:       "given the book's A, B, C classes, starts at the superclass of the class that wrote super",
			source:     `class A { method() { print "A method"; } } class B < A { method() { print "B method"; } test() { super.method(); } } class C < B {} C().test();`,
			wantOutput: "A method\n",
		},
		{name: "given three levels that each call super, runs them from the top down", source: `class A { f() { print "A"; } } class B < A { f() { super.f(); print "B"; } } class C < B { f() { super.f(); print "C"; } } C().f();`, wantOutput: "A\nB\nC\n"},
		{name: "given a method that exists only in the subclass, super does not find it", source: "class A {} class B < A { f() {} g() { super.f(); } } B().g();", wantError: "1:45 Runtime error at 'f': Undefined property 'f'."},
		{name: "given a name that no superclass has, reports it at the name", source: "class A {} class B < A { f() { super.missing(); } } B().f();", wantError: "1:38 Runtime error at 'missing': Undefined property 'missing'."},
		{name: "given a super method, runs it on the current instance", source: `class A { f() { print this.n; } } class B < A { g() { super.f(); } } var b = B(); b.n = "x"; b.g();`, wantOutput: "x\n"},
		{name: "given a super method read without a call, keeps this and runs later", source: `class A { f() { print this.n; } } class B < A { g() { return super.f; } } var b = B(); b.n = "x"; var m = b.g(); m();`, wantOutput: "x\n"},
		{name: "given a super method read without a call, shows it as a function", source: "class A { f() {} } class B < A { g() { print super.f; } } B().g();", wantOutput: "<fn f>\n"},
		{name: "given a field of the same name, super still finds the method and not the field", source: `class A { f() { print "A.f"; } } class B < A { g() { super.f(); } } var b = B(); b.f = "field"; b.g();`, wantOutput: "A.f\n"},
		{name: "given an override in the subclass of the class that wrote super, super skips it", source: `class A { f() { print "A.f"; } } class B < A { g() { super.f(); } f() { print "B.f"; } } class C < B { f() { print "C.f"; } } C().g();`, wantOutput: "A.f\n"},
		{name: "given a superclass method that calls this, finds the override of the subclass", source: `class A { f() { this.g(); } g() { print "A.g"; } } class B < A { f() { super.f(); } g() { print "B.g"; } } B().f();`, wantOutput: "B.g\n"},
		{name: "given arguments and a return value, passes them through and uses the result", source: "class A { add(a, b) { return a + b; } } class B < A { add(a, b) { return super.add(a, b) * 10; } } print B().add(1, 2);", wantOutput: "30\n"},
		{name: "given a function inside a method, the function keeps super and this", source: `class A { f() { print "A.f"; } } class B < A { g() { fun inner() { super.f(); } return inner; } } B().g()();`, wantOutput: "A.f\n"},
		{name: "given an initializer that calls super.init, the superclass sets its fields", source: "class A { init(x) { this.x = x; } } class B < A { init(x, y) { super.init(x); this.y = y; } } var b = B(1, 2); print b.x; print b.y;", wantOutput: "1\n2\n"},
		{name: "given a superclass name declared again later, super still means the class it had at declaration", source: `class A { f() { print "A"; } } class B < A { f() { super.f(); } } class A { f() { print "A2"; } } B().f();`, wantOutput: "A\n"},
		{name: "given local classes, super works inside the block", source: `{ class A { f() { print "A"; } } class B < A { f() { super.f(); print "B"; } } B().f(); }`, wantOutput: "A\nB\n"},
		{name: "given a local around a subclass, a method reads it and calls super", source: `{ var x = "local"; class A { f() { print "A"; } } class B < A { f() { super.f(); print x; } } B().f(); }`, wantOutput: "A\nlocal\n"},
		{name: "given a wrong number of arguments to a super method, reports it at the closing parenthesis", source: "class A { f(a) {} } class B < A { g() { super.f(); } } B().g();", wantError: "1:49 Runtime error at ')': Expected 1 arguments but got 0."},
	})
}

// Exercise 13.12. Whole programs that use inheritance the way a user would, through
// the real scanner, parser, resolver and interpreter. The cases of 13.7 and 13.8
// each pin one rule; these pin how the rules work together: an initializer chain,
// the template method pattern, subclasses inside functions and methods (where the
// scope that holds "super" shifts every depth by one), and a superclass name that
// stops being a class.
func TestInterpretInheritancePrograms(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a chain of three initializers that each call super.init, sets every field", source: "class A { init(x) { this.x = x; } } class B < A { init(x, y) { super.init(x); this.y = y; } } class C < B { init(x, y, z) { super.init(x, y); this.z = z; } } var c = C(1, 2, 3); print c.x + c.y + c.z;", wantOutput: "6\n"},
		{name: "given a template method, the superclass steps run and the subclass step replaces one", source: `class Report { render() { print this.header(); print this.body(); } header() { return "Report"; } body() { return "nothing"; } } class Sales < Report { body() { return "sales up"; } } Sales().render();`, wantOutput: "Report\nsales up\n"},
		{name: "given a subclass init that sets a field, a method of the superclass reads it", source: "class A { show() { print this.n; } } class B < A { init() { this.n = 7; } } B().show();", wantOutput: "7\n"},
		{name: "given an init of the superclass that calls an overridden method, the override runs", source: `class A { init() { this.hello(); } hello() { print "A.hello"; } } class B < A { init() { super.init(); } hello() { print "B.hello"; } } B();`, wantOutput: "B.hello\n"},
		{name: "given a decorating override, wraps the superclass method and keeps its state", source: "class Counter { init() { this.n = 0; } inc() { this.n = this.n + 1; return this.n; } } class Loud < Counter { inc() { var v = super.inc(); print v; return v; } } var l = Loud(); l.inc(); l.inc();", wantOutput: "1\n2\n"},
		{name: "given two subclasses of one class, their instances do not share fields", source: "class A { init() { this.n = 0; } } class B < A {} class C < A {} var b = B(); var c = C(); b.n = 1; print c.n;", wantOutput: "0\n"},
		{name: "given a method that makes an instance of its own subclass, finds the class (global)", source: "class A {} class B < A { make() { return B(); } } print B().make();", wantOutput: "B instance\n"},
		{name: "given a method that makes an instance of its own subclass, finds the class (local)", source: "{ class A {} class B < A { make() { return B(); } } print B().make(); }", wantOutput: "B instance\n"},
		{name: "given a superclass variable that is assigned something else later, the subclass keeps the class", source: `class A { f() { print "A"; } } class B < A {} A = nil; B().f();`, wantOutput: "A\n"},
		{name: "given a subclass declared inside a method of a subclass, super in it is the inner superclass", source: `class A { f() { print "A"; } } class B < A { make() { class C < A { f() { super.f(); print "C"; } } return C(); } } B().make().f();`, wantOutput: "A\nC\n"},
		{name: "given classes in a function, methods read a parameter of the function", source: "fun make(x) { class A { f() { return x; } } class B < A { g() { return x; } } return B(); } var b = make(5); print b.f(); print b.g();", wantOutput: "5\n5\n"},
		{name: "given super in a function's local subclass, reads the parameter and calls up", source: "fun make(x) { class A { f() { return x; } } class B < A { f() { return super.f() + 1; } } return B(); } print make(5).f();", wantOutput: "6\n"},
		{name: "given an error inside a superclass method reached through super, reports it at its own position", source: "class A { f() { return -nil; } } class B < A { f() { return super.f(); } } B().f();", wantError: "1:24 Runtime error at '-': Operand must be a number."},
		{name: "given a method that reaches itself through super and this for ever, stops with a stack overflow", source: "class A { f() { return this.f(); } } class B < A { f() { return super.f(); } } B().f();", wantError: "1:31 Runtime error at ')': Stack overflow."},
		{name: "given a local that shadows the superclass name, rejects it as not a class", source: "class A {} { var A = 1; class B < A {} }", wantError: "1:35 Runtime error at 'A': Superclass must be a class."},
		{name: "given a superclass name assigned a non-class before the subclass, rejects it", source: "class A {} A = 1; class B < A {}", wantError: "1:29 Runtime error at 'A': Superclass must be a class."},
	})
}
