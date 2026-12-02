package eval_test

import "testing"

func TestInterpretMap(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a lambda, gives a list of its results in order", source: "print [1, 2, 3].map(fun (x) { return x * 2; });", wantOutput: "[2, 4, 6]\n"},
		{name: "given an empty list, gives an empty list and never calls the function", source: "print [].map(fun (x) { print \"called\"; return x; });", wantOutput: "[]\n"},
		{name: "given a named function, calls it for each element", source: "fun inc(x) { return x + 1; } print [1, 2].map(inc);", wantOutput: "[2, 3]\n"},
		{name: "given a native function, calls it for each element", source: "print [[1], [2, 3]].map(len);", wantOutput: "[1, 2]\n"},
		{name: "given a bound method, calls it with the instance kept", source: "class A { init(n) { this.n = n; } add(x) { return x + this.n; } } print [1, 2].map(A(10).add);", wantOutput: "[11, 12]\n"},
		{name: "given a class, makes one instance for each element", source: "class P { init(x) { this.x = x; } } print [1, 2].map(P)[1].x;", wantOutput: "2\n"},
		{name: "given a function with side effects, calls it once per element from first to last", source: "[1, 2, 3].map(fun (x) { print x; return x; });", wantOutput: "1\n2\n3\n"},
		{name: "given a lambda that reads a variable of its surroundings, uses it", source: "var k = 10; print [1, 2].map(fun (x) { return x + k; });", wantOutput: "[11, 12]\n"},
		{name: "given a lambda that returns nothing, collects nil", source: "print [1, 2].map(fun (x) {});", wantOutput: "[nil, nil]\n"},
		{name: "given a lambda that returns lists, gives a list of lists", source: "print [1, 2].map(fun (x) { return [x]; });", wantOutput: "[[1], [2]]\n"},
		{name: "given a list in a variable, leaves it as it was", source: "var xs = [1, 2]; var ys = xs.map(fun (x) { return x * 10; }); print xs; print ys;", wantOutput: "[1, 2]\n[10, 20]\n"},
		{name: "given a map inside a map, maps each inner list", source: "print [[1, 2], [3]].map(fun (row) { return row.map(fun (x) { return x * 2; }); });", wantOutput: "[[2, 4], [6]]\n"},
		{name: "given a return inside the lambda, leaves only the lambda", source: "fun f() { var ys = [1, 2].map(fun (x) { return x + 1; }); return ys; } print f();", wantOutput: "[2, 3]\n"},
		{name: "given a number instead of a function, reports it at the closing parenthesis", source: "print [1].map(1);", wantError: "1:16 Runtime error at ')': Can only call functions and classes."},
		{name: "given no argument, reports the arity of map", source: "print [1].map();", wantError: "1:15 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given a function that takes two parameters, reports the arity it was called with", source: "print [1].map(fun (a, b) {});", wantError: "1:28 Runtime error at ')': Expected 2 arguments but got 1."},
		{name: "given a function that takes two parameters and an empty list, still reports the arity", source: "print [].map(fun (a, b) {});", wantError: "1:27 Runtime error at ')': Expected 2 arguments but got 1."},
		{name: "given a class that takes no arguments, reports the arity", source: "class A {} print [1].map(A);", wantError: "1:27 Runtime error at ')': Expected 0 arguments but got 1."},
		{name: "given a mistake inside the function, reports it where it happens", source: "print [1].map(fun (x) { return -\"a\"; });", wantError: "1:32 Runtime error at '-': Operand must be a number."},
		{name: "given a native function that fails, reports it at the closing parenthesis of the map call", source: "print [1].map(len);", wantError: "1:18 Runtime error at ')': Argument to len() must be a list."},
		{name: "given a mistake in the second call, keeps the output of the first", source: "print [1, 0].map(fun (x) { print x; return 1 / x; });", wantOutput: "1\n0\n", wantError: "1:46 Runtime error at '/': Division by zero."},
		{name: "given a function that maps through itself without end, ends with the stack overflow error", source: "fun f(x) { return [x].map(f); } f(1);", wantError: "1:28 Runtime error at ')': Stack overflow."},
	})
}

func TestInterpretFilter(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a test for even numbers, keeps the even ones in order", source: "print [1, 2, 3, 4].filter(fun (x) { return x % 2 == 0; });", wantOutput: "[2, 4]\n"},
		{name: "given a test that no element passes, gives an empty list", source: "print [1, 3].filter(fun (x) { return x % 2 == 0; });", wantOutput: "[]\n"},
		{name: "given a test that every element passes, gives an equal list", source: "print [1, 2].filter(fun (x) { return true; }) == [1, 2];", wantOutput: "true\n"},
		{name: "given an empty list, gives an empty list", source: "print [].filter(fun (x) { return true; });", wantOutput: "[]\n"},
		{name: "given results that are not booleans, keeps an element when the result is truthy", source: "print [0, nil, false, 1, []].filter(fun (x) { return x; });", wantOutput: "[0, 1, []]\n"},
		{name: "given a named function, uses it as the test", source: "fun big(x) { return x > 1; } print [1, 2, 3].filter(big);", wantOutput: "[2, 3]\n"},
		{name: "given a function with side effects, calls it once per element from first to last", source: "[1, 2].filter(fun (x) { print x; return true; });", wantOutput: "1\n2\n"},
		{name: "given a list in a variable, leaves it as it was", source: "var xs = [1, 2, 3]; var ys = xs.filter(fun (x) { return x > 1; }); print xs; print ys;", wantOutput: "[1, 2, 3]\n[2, 3]\n"},
		{name: "given elements that are lists, keeps those that pass", source: "print [[], [1], [2, 3]].filter(fun (row) { return len(row) > 0; });", wantOutput: "[[1], [2, 3]]\n"},
		{name: "given a number instead of a function, reports it at the closing parenthesis", source: "print [1].filter(1);", wantError: "1:19 Runtime error at ')': Can only call functions and classes."},
		{name: "given a function that takes no parameters, reports the arity it was called with", source: "print [1].filter(fun () {});", wantError: "1:27 Runtime error at ')': Expected 0 arguments but got 1."},
		{name: "given no argument, reports the arity of filter", source: "print [1].filter();", wantError: "1:18 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given a mistake inside the test, reports it where it happens", source: "print [1].filter(fun (x) { return -\"a\"; });", wantError: "1:35 Runtime error at '-': Operand must be a number."},
	})
}

func TestInterpretReduce(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a sum, adds the elements to the start value", source: "print [1, 2, 3].reduce(fun (a, b) { return a + b; }, 0);", wantOutput: "6\n"},
		{name: "given an empty list, gives the start value", source: "print [].reduce(fun (a, b) { return a + b; }, 7);", wantOutput: "7\n"},
		{name: "given a function that is not commutative, folds from the left with the accumulator first", source: "print [1, 2, 3].reduce(fun (a, b) { return a - b; }, 10);", wantOutput: "4\n"},
		{name: "given strings, joins them in order", source: "print [\"a\", \"b\", \"c\"].reduce(fun (a, b) { return a + b; }, \"\");", wantOutput: "abc\n"},
		{name: "given a function that appends, builds a new list", source: "print [1, 2, 3].reduce(fun (acc, x) { return acc.append(x * x); }, []);", wantOutput: "[1, 4, 9]\n"},
		{name: "given a named function, uses it as the step", source: "fun add(a, b) { return a + b; } print [1, 2].reduce(add, 0);", wantOutput: "3\n"},
		{name: "given nil as the start value, passes nil to the first call", source: "print [1].reduce(fun (a, b) { return a; }, nil);", wantOutput: "nil\n"},
		{name: "given a start value that is a list, does not change it", source: "var start = []; var out = [1].reduce(fun (acc, x) { return acc.append(x); }, start); print start; print out;", wantOutput: "[]\n[1]\n"},
		{name: "given the largest of several numbers, finds it by comparing two at a time", source: "print [3, 9, 4].reduce(fun (a, b) { if (b > a) return b; return a; }, 0);", wantOutput: "9\n"},
		{name: "given a function with side effects, calls it once per element from first to last", source: "[1, 2].reduce(fun (a, b) { print b; return a; }, 0);", wantOutput: "1\n2\n"},
		{name: "given a number instead of a function, reports it at the closing parenthesis", source: "print [1].reduce(1, 0);", wantError: "1:22 Runtime error at ')': Can only call functions and classes."},
		{name: "given a function that takes one parameter, reports the arity it was called with", source: "print [1].reduce(fun (a) {}, 0);", wantError: "1:31 Runtime error at ')': Expected 1 arguments but got 2."},
		{name: "given a missing start value, reports the arity of reduce", source: "print [1].reduce(fun (a, b) {});", wantError: "1:31 Runtime error at ')': Expected 2 arguments but got 1."},
		{name: "given a mistake inside the function, reports it where it happens", source: "print [1].reduce(fun (a, b) { return -\"a\"; }, 0);", wantError: "1:38 Runtime error at '-': Operand must be a number."},
	})
}

func TestInterpretListPipelines(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given range, filter, map and reduce in a chain, sums the squares of the even numbers below six", source: "print range(6).filter(fun (x) { return x % 2 == 0; }).map(fun (x) { return x * x; }).reduce(fun (a, b) { return a + b; }, 0);", wantOutput: "20\n"},
		{name: "given map written with reduce, builds the same list", source: "var xs = [1, 2, 3]; var viaReduce = xs.reduce(fun (acc, x) { return acc.append(x * 2); }, []); print viaReduce == xs.map(fun (x) { return x * 2; });", wantOutput: "true\n"},
		{name: "given a function that takes a list and a function, applies it like a method does", source: "fun twice(f, xs) { return xs.map(fun (x) { return f(f(x)); }); } print twice(fun (n) { return n + 1; }, [1, 2]);", wantOutput: "[3, 4]\n"},
	})
}
