package eval_test

import "testing"

func TestInterpretListLiterals(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given empty brackets, prints an empty list", source: "print [];", wantOutput: "[]\n"},
		{name: "given numbers, prints them separated by comma and space", source: "print [1, 2, 3];", wantOutput: "[1, 2, 3]\n"},
		{name: "given elements of several types, prints strings without quotes and nil as nil", source: "print [1, \"a\", nil, [2, 3]];", wantOutput: "[1, a, nil, [2, 3]]\n"},
		{name: "given booleans, prints true and false", source: "print [true, false];", wantOutput: "[true, false]\n"},
		{name: "given a fraction, prints it without an exponent", source: "print [7 / 2];", wantOutput: "[3.5]\n"},
		{name: "given expressions, prints their values", source: "print [1 + 2, 3 * 4];", wantOutput: "[3, 12]\n"},
		{name: "given a list of lists, prints the inner lists in brackets", source: "print [[], [[]]];", wantOutput: "[[], [[]]]\n"},
		{name: "given a lambda, prints it as <fn>", source: "print [fun () {}];", wantOutput: "[<fn>]\n"},
		{name: "given a named function, prints its name", source: "fun f() {} print [f];", wantOutput: "[<fn f>]\n"},
		{name: "given a native function, prints it as a native", source: "print [clock];", wantOutput: "[<native fn>]\n"},
		{name: "given a differentiable value, prints it as value(n)", source: "print [value(1)];", wantOutput: "[value(1)]\n"},
		{name: "given an instance, prints it as the class says", source: "class A {} print [A()];", wantOutput: "[A instance]\n"},
		{name: "given elements with side effects, evaluates them left to right", source: "fun f(n) { print n; return n; } var xs = [f(1), f(2), f(3)];", wantOutput: "1\n2\n3\n"},
		{name: "given a variable read in a literal, keeps the value it had then", source: "var a = 1; var xs = [a]; a = 2; print xs;", wantOutput: "[1]\n"},
		{name: "given a list stored in a variable, prints it through the variable", source: "var xs = [1, 2]; print xs;", wantOutput: "[1, 2]\n"},
		{name: "given an error in an element, reports it and makes no list", source: "print [1, -\"a\"];", wantError: "1:11 Runtime error at '-': Operand must be a number."},
		{name: "given a list called like a function, reports it at the closing parenthesis", source: "[1]();", wantError: "1:5 Runtime error at ')': Can only call functions and classes."},
	})
}

func TestInterpretIndex(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a position, reads that element", source: "print [10, 20, 30][1];", wantOutput: "20\n"},
		{name: "given the first position, reads the first element", source: "print [10, 20, 30][0];", wantOutput: "10\n"},
		{name: "given the last position, reads the last element", source: "print [10, 20, 30][2];", wantOutput: "30\n"},
		{name: "given a variable and two subscripts, adds two elements", source: "var xs = [10, 20]; print xs[0] + xs[1];", wantOutput: "30\n"},
		{name: "given a list of lists, reads an inner element", source: "print [[1, 2], [3, 4]][1][0];", wantOutput: "3\n"},
		{name: "given a whole number written with a fraction part of zero, reads that element", source: "print [1, 2][1.0];", wantOutput: "2\n"},
		{name: "given an expression as the subscript, evaluates it first", source: "print [5, 6, 7][1 + 1];", wantOutput: "7\n"},
		{name: "given negative zero, reads the first element", source: "print [7][-0];", wantOutput: "7\n"},
		{name: "given a function in the list, calls the element", source: "print [fun (x) { return x + 1; }][0](1);", wantOutput: "2\n"},
		{name: "given a property holding a list, reads an element of it", source: "class A {} var a = A(); a.items = [4, 5]; print a.items[1];", wantOutput: "5\n"},
		{name: "given a list returned by a call, reads an element of it", source: "fun f() { return [8, 9]; } print f()[1];", wantOutput: "9\n"},
		{name: "given the object and then the subscript, evaluates them left to right", source: "fun f() { print \"object\"; return [1]; } fun g() { print \"subscript\"; return 0; } f()[g()];", wantOutput: "object\nsubscript\n"},
		{name: "given a position equal to the length, reports it at the bracket", source: "print [][0];", wantError: "1:9 Runtime error at '[': Index 0 is out of range for a list of length 0."},
		{name: "given a position past the end, reports the position and the length", source: "print [1, 2][2];", wantError: "1:13 Runtime error at '[': Index 2 is out of range for a list of length 2."},
		{name: "given a negative position, reports it as out of range", source: "print [1][-1];", wantError: "1:10 Runtime error at '[': Index -1 is out of range for a list of length 1."},
		{name: "given a large position, reports the number without an exponent", source: "print [1][1000000];", wantError: "1:10 Runtime error at '[': Index 1000000 is out of range for a list of length 1."},
		{name: "given a fraction, reports that the index must be an integer", source: "print [1][0.5];", wantError: "1:10 Runtime error at '[': Index must be an integer."},
		{name: "given a string, reports that the index must be an integer", source: "print [1][\"0\"];", wantError: "1:10 Runtime error at '[': Index must be an integer."},
		{name: "given nil, reports that the index must be an integer", source: "print [1][nil];", wantError: "1:10 Runtime error at '[': Index must be an integer."},
		{name: "given true, reports that the index must be an integer", source: "print [1][true];", wantError: "1:10 Runtime error at '[': Index must be an integer."},
		{name: "given a list as the subscript, reports that the index must be an integer", source: "print [1][[0]];", wantError: "1:10 Runtime error at '[': Index must be an integer."},
		{name: "given a string as the object, reports that only lists can be indexed", source: "print \"abc\"[0];", wantError: "1:12 Runtime error at '[': Only lists can be indexed."},
		{name: "given a number as the object, reports it", source: "print 1[0];", wantError: "1:8 Runtime error at '[': Only lists can be indexed."},
		{name: "given nil as the object, reports it", source: "print nil[0];", wantError: "1:10 Runtime error at '[': Only lists can be indexed."},
		{name: "given an instance as the object, reports it", source: "class A {} print A()[0];", wantError: "1:21 Runtime error at '[': Only lists can be indexed."},
		{name: "given a function as the object, reports it", source: "print clock[0];", wantError: "1:12 Runtime error at '[': Only lists can be indexed."},
		{name: "given a mistake in the subscript of a non-list, reports the subscript first", source: "print 1[-\"a\"];", wantError: "1:9 Runtime error at '-': Operand must be a number."},
		{name: "given a non-list and a bad subscript, evaluates both before checking the object", source: "fun f() { print \"object\"; return 1; } fun g() { print \"subscript\"; return 0; } f()[g()];", wantOutput: "object\nsubscript\n", wantError: "1:83 Runtime error at '[': Only lists can be indexed."},
		{name: "given an error in the object, reports it and does not look at the subscript", source: "print missing[0];", wantError: "1:7 Runtime error at 'missing': Undefined variable 'missing'."},
		{name: "given an error after output, keeps the output printed so far", source: "print 1; print [2][1];", wantOutput: "1\n", wantError: "1:19 Runtime error at '[': Index 1 is out of range for a list of length 1."},
	})
}

func TestInterpretListEquality(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given two lists with equal elements, are equal", source: "print [1, 2] == [1, 2];", wantOutput: "true\n"},
		{name: "given two empty lists, are equal", source: "print [] == [];", wantOutput: "true\n"},
		{name: "given lists that differ in one element, are not equal", source: "print [1, 2] == [1, 3];", wantOutput: "false\n"},
		{name: "given lists of different lengths, are not equal", source: "print [1] == [1, 2];", wantOutput: "false\n"},
		{name: "given the same elements in another order, are not equal", source: "print [1, 2] == [2, 1];", wantOutput: "false\n"},
		{name: "given nested lists with equal elements, are equal", source: "print [[1], [2, [3]]] == [[1], [2, [3]]];", wantOutput: "true\n"},
		{name: "given nested lists that differ deep inside, are not equal", source: "print [[1], [2, [3]]] == [[1], [2, [4]]];", wantOutput: "false\n"},
		{name: "given strings as elements, compares them by text", source: "print [\"a\", \"b\"] == [\"a\", \"b\"];", wantOutput: "true\n"},
		{name: "given nil as elements, are equal", source: "print [nil] == [nil];", wantOutput: "true\n"},
		{name: "given a list and a number, are not equal", source: "print [1] == 1;", wantOutput: "false\n"},
		{name: "given a number and a list, are not equal", source: "print 1 == [1];", wantOutput: "false\n"},
		{name: "given a list and a string with the same print form, are not equal", source: "print [1] == \"[1]\";", wantOutput: "false\n"},
		{name: "given a list compared with itself, is equal", source: "var xs = [1]; print xs == xs;", wantOutput: "true\n"},
		{name: "given not-equal on equal lists, is false", source: "print [1] != [1];", wantOutput: "false\n"},
		{name: "given not-equal on different lists, is true", source: "print [1] != [2];", wantOutput: "true\n"},
		{name: "given the same function in both lists, are equal because functions compare by identity", source: "fun f() {} print [f] == [f];", wantOutput: "true\n"},
		{name: "given two different lambdas, are not equal", source: "print [fun () {}] == [fun () {}];", wantOutput: "false\n"},
		{name: "given two differentiable values with the same number, are not equal because they compare by identity", source: "print [value(1)] == [value(1)];", wantOutput: "false\n"},
		{name: "given the same differentiable value in both lists, are equal", source: "var v = value(1); print [v] == [v];", wantOutput: "true\n"},
		{name: "given a comparison with less-than, reports that operands must be numbers", source: "print [1] < [2];", wantError: "1:11 Runtime error at '<': Operands must be numbers."},
		{name: "given a sum of two lists, reports that + needs numbers or strings", source: "print [1] + [2];", wantError: "1:11 Runtime error at '+': Operands must be two numbers or two strings."},
		{name: "given a minus on a list, reports that operands must be numbers", source: "print [1] - 1;", wantError: "1:11 Runtime error at '-': Operands must be numbers."},
		{name: "given a unary minus on a list, reports that the operand must be a number", source: "print -[1];", wantError: "1:7 Runtime error at '-': Operand must be a number."},
	})
}

func TestInterpretListTruthiness(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a non-empty list in a condition, takes the then branch", source: "if ([1]) print 1; else print 2;", wantOutput: "1\n"},
		{name: "given an empty list in a condition, still takes the then branch", source: "if ([]) print 1; else print 2;", wantOutput: "1\n"},
		{name: "given bang on an empty list, is false", source: "print ![];", wantOutput: "false\n"},
		{name: "given and with an empty list on the left, gives the right operand", source: "print [] and 1;", wantOutput: "1\n"},
		{name: "given or with an empty list on the left, gives the list itself", source: "print [] or 2;", wantOutput: "[]\n"},
	})
}

func TestInterpretListsAreImmutableValues(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a list in a variable, a second name for it sees the same elements", source: "var a = [1, 2]; var b = a; print b == a; print b;", wantOutput: "true\n[1, 2]\n"},
		{name: "given a property set on a list, reports it as the existing field error", source: "var xs = [1]; xs.n = 2;", wantError: "1:18 Runtime error at 'n': Only instances have fields."},
	})
}
