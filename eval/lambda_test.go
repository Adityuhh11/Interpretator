package eval_test

import "testing"

func TestInterpretLambdaCall(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a lambda stored in a variable, calls it through the variable", source: "var double = fun (x) { return x * 2; }; print double(4);", wantOutput: "8\n"},
		{name: "given a lambda called at once, uses its result", source: "print fun (x) { return x + 1; }(1);", wantOutput: "2\n"},
		{name: "given a lambda without a return, gives back nil", source: "print fun () {}();", wantOutput: "nil\n"},
		{name: "given several parameters, binds them in order", source: "print fun (a, b) { return a - b; }(5, 3);", wantOutput: "2\n"},
		{name: "given a lambda in a block, keeps it in the variable of the block", source: "{ var f = fun () { return 1; }; print f(); }", wantOutput: "1\n"},
		{name: "given a lambda stored in a field, calls it as a field", source: "class A {} var a = A(); a.f = fun (x) { return x; }; print a.f(2);", wantOutput: "2\n"},
		{name: "given a lambda that calls itself through its variable, recurses", source: "var fact = fun (n) { if (n <= 1) return 1; return n * fact(n - 1); }; print fact(5);", wantOutput: "120\n"},
	})
}

func TestInterpretLambdaAsAValue(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a lambda, prints without a name", source: "print fun () {};", wantOutput: "<fn>\n"},
		{name: "given a named function, still prints its name", source: "fun f() {} print f;", wantOutput: "<fn f>\n"},
		{name: "given a lambda compared with itself, is equal", source: "var f = fun () {}; print f == f;", wantOutput: "true\n"},
		{name: "given two lambdas with the same text, are different values", source: "print (fun () {}) == (fun () {});", wantOutput: "false\n"},
		{name: "given a lambda in a condition, is truthy", source: "if (fun () {}) print 1; else print 2;", wantOutput: "1\n"},
	})
}

func TestInterpretLambdaAsArgumentAndResult(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given a lambda passed to a function, the function calls it",
			source:     "fun apply(f, x) { return f(x); } print apply(fun (n) { return n * n; }, 5);",
			wantOutput: "25\n",
		},
		{
			name:       "given a function that returns a lambda, calls the result at once",
			source:     "fun adder(n) { return fun (x) { return x + n; }; } print adder(3)(4);",
			wantOutput: "7\n",
		},
		{
			name:       "given a function composing two lambdas, applies them in order",
			source:     "fun compose(f, g) { return fun (x) { return f(g(x)); }; } print compose(fun (a) { return a + 1; }, fun (a) { return a * 2; })(5);",
			wantOutput: "11\n",
		},
		{
			name:       "given a lambda that returns a lambda, curries two arguments",
			source:     "var add = fun (a) { return fun (b) { return a + b; }; }; print add(1)(2);",
			wantOutput: "3\n",
		},
	})
}

func TestInterpretLambdaClosures(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given a lambda that changes a variable of the enclosing call, keeps counting after the call returned",
			source:     "fun counter() { var i = 0; return fun () { i = i + 1; return i; }; } var c = counter(); print c(); print c();",
			wantOutput: "1\n2\n",
		},
		{
			name:       "given two counters, keeps one variable for each",
			source:     "fun counter() { var i = 0; return fun () { i = i + 1; return i; }; } var a = counter(); var b = counter(); a(); a(); print b();",
			wantOutput: "1\n",
		},
		{
			name:       "given a variable that changes after the lambda was made, sees the new value",
			source:     "{ var a = 1; var f = fun () { return a; }; a = 2; print f(); }",
			wantOutput: "2\n",
		},
		{
			name:       "given a variable declared inside a loop body, each lambda keeps the one of its own iteration",
			source:     "var a; var b; for (var i = 0; i < 2; i = i + 1) { var j = i; if (i == 0) a = fun () { return j; }; else b = fun () { return j; }; } print a(); print b();",
			wantOutput: "0\n1\n",
		},
		{
			name:       "given the loop variable itself, both lambdas share the one variable and see its last value",
			source:     "var a; var b; for (var i = 0; i < 2; i = i + 1) { if (i == 0) a = fun () { return i; }; else b = fun () { return i; }; } print a(); print b();",
			wantOutput: "2\n2\n",
		},
		{
			name:       "given a parameter with the name of an outer variable, reads the parameter",
			source:     "var x = 1; var f = fun (x) { return x; }; print f(2);",
			wantOutput: "2\n",
		},
		{
			name:       "given a lambda in a method, reads this after the method returned",
			source:     "class A { init(n) { this.n = n; } getter() { return fun () { return this.n; }; } } print A(7).getter()();",
			wantOutput: "7\n",
		},
	})
}

func TestInterpretLambdaErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given too few arguments, reports the arity at the closing parenthesis", source: "var f = fun (a) {}; f();", wantError: "1:24 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given too many arguments, reports the count", source: "var f = fun () {}; f(1, 2);", wantError: "1:27 Runtime error at ')': Expected 0 arguments but got 2."},
		{name: "given an error inside the lambda, reports it at its own position", source: "var f = fun () { return -\"a\"; }; f();", wantError: "1:26 Runtime error at '-': Operand must be a number."},
		{name: "given a lambda result that is not callable, reports the second call", source: "var f = fun () { return 1; }; f()();", wantError: "1:36 Runtime error at ')': Can only call functions and classes."},
	})
}
