package eval_test

import "testing"

func TestInterpretLen(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given three elements, gives 3", source: "print len([1, 2, 3]);", wantOutput: "3\n"},
		{name: "given an empty list, gives 0", source: "print len([]);", wantOutput: "0\n"},
		{name: "given a list holding a list, counts only the outer elements", source: "print len([[1, 2]]);", wantOutput: "1\n"},
		{name: "given a list built by append, counts the new element", source: "print len([1].append(2));", wantOutput: "2\n"},
		{name: "given len without a call, shows a native function", source: "print len;", wantOutput: "<native fn>\n"},
		{name: "given a number, reports that the argument must be a list", source: "print len(1);", wantError: "1:12 Runtime error at ')': Argument to len() must be a list."},
		{name: "given a string, reports that the argument must be a list", source: "print len(\"abc\");", wantError: "1:16 Runtime error at ')': Argument to len() must be a list."},
		{name: "given nil, reports that the argument must be a list", source: "print len(nil);", wantError: "1:14 Runtime error at ')': Argument to len() must be a list."},
		{name: "given no argument, reports the arity", source: "print len();", wantError: "1:11 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given two arguments, reports the arity", source: "print len([], 1);", wantError: "1:16 Runtime error at ')': Expected 1 arguments but got 2."},
	})
}

func TestInterpretRange(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given zero, gives an empty list", source: "print range(0);", wantOutput: "[]\n"},
		{name: "given one, gives the list holding 0", source: "print range(1);", wantOutput: "[0]\n"},
		{name: "given three, counts from zero up to two", source: "print range(3);", wantOutput: "[0, 1, 2]\n"},
		{name: "given a whole number written with a fraction part of zero, accepts it", source: "print range(2.0);", wantOutput: "[0, 1]\n"},
		{name: "given a position, the element equals the position", source: "print range(4)[3];", wantOutput: "3\n"},
		{name: "given the same numbers written out, is equal to the literal", source: "print range(3) == [0, 1, 2];", wantOutput: "true\n"},
		{name: "given the largest allowed size, builds a list of that length", source: "print len(range(1000000));", wantOutput: "1000000\n"},
		{name: "given a negative number, reports that it must be non-negative", source: "print range(-1);", wantError: "1:15 Runtime error at ')': Argument to range() must be a non-negative integer."},
		{name: "given a fraction, reports that it must be an integer", source: "print range(1.5);", wantError: "1:16 Runtime error at ')': Argument to range() must be a non-negative integer."},
		{name: "given a negative fraction, reports the same", source: "print range(-0.5);", wantError: "1:17 Runtime error at ')': Argument to range() must be a non-negative integer."},
		{name: "given a string, reports the same", source: "print range(\"a\");", wantError: "1:16 Runtime error at ')': Argument to range() must be a non-negative integer."},
		{name: "given nil, reports the same", source: "print range(nil);", wantError: "1:16 Runtime error at ')': Argument to range() must be a non-negative integer."},
		{name: "given one more than the limit, reports the limit", source: "print range(1000001);", wantError: "1:20 Runtime error at ')': Argument to range() must be at most 1000000."},
		{name: "given a number far beyond the limit, reports the limit and allocates nothing", source: "print range(1000000000000);", wantError: "1:26 Runtime error at ')': Argument to range() must be at most 1000000."},
		{name: "given no argument, reports the arity", source: "print range();", wantError: "1:13 Runtime error at ')': Expected 1 arguments but got 0."},
	})
}

func TestInterpretAppend(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a list and a number, gives a list with the number at the end", source: "print [1].append(2);", wantOutput: "[1, 2]\n"},
		{name: "given an empty list, gives a list of one", source: "print [].append(1);", wantOutput: "[1]\n"},
		{name: "given a list as the new element, nests it", source: "print [1].append([2]);", wantOutput: "[1, [2]]\n"},
		{name: "given nil, appends nil as an element", source: "print [1].append(nil);", wantOutput: "[1, nil]\n"},
		{name: "given two appends in a row, keeps the order", source: "print [].append(1).append(2);", wantOutput: "[1, 2]\n"},
		{name: "given a list in a variable, leaves it as it was", source: "var xs = [1]; var ys = xs.append(2); print xs; print ys;", wantOutput: "[1]\n[1, 2]\n"},
		{name: "given a method read into a variable, calls it later", source: "var add = [1].append; print add(2);", wantOutput: "[1, 2]\n"},
		{name: "given a method without a call, shows a native function", source: "print [1].append;", wantOutput: "<native fn>\n"},
		{name: "given a loop that replaces the variable with a longer list, builds the list step by step", source: "var xs = []; for (var i = 0; i < 3; i = i + 1) xs = xs.append(i * i); print xs;", wantOutput: "[0, 1, 4]\n"},
		{name: "given no argument, reports the arity", source: "print [1].append();", wantError: "1:18 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given two arguments, reports the arity", source: "print [1].append(2, 3);", wantError: "1:22 Runtime error at ')': Expected 1 arguments but got 2."},
	})
}

func TestInterpretConcat(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given two lists, gives the elements of the first and then the second", source: "print [1].concat([2, 3]);", wantOutput: "[1, 2, 3]\n"},
		{name: "given two empty lists, gives an empty list", source: "print [].concat([]);", wantOutput: "[]\n"},
		{name: "given an empty second list, gives the first elements", source: "print [1].concat([]);", wantOutput: "[1]\n"},
		{name: "given an empty first list, gives the second elements", source: "print [].concat([1]);", wantOutput: "[1]\n"},
		{name: "given the same list twice, repeats it", source: "var xs = [1]; print xs.concat(xs);", wantOutput: "[1, 1]\n"},
		{name: "given lists of lists, keeps the inner lists whole", source: "print [[1]].concat([[2]]);", wantOutput: "[[1], [2]]\n"},
		{name: "given two lists in variables, leaves both as they were", source: "var a = [1]; var b = [2]; var c = a.concat(b); print a; print b; print c;", wantOutput: "[1]\n[2]\n[1, 2]\n"},
		{name: "given a number, reports that the argument must be a list", source: "print [1].concat(2);", wantError: "1:19 Runtime error at ')': Argument to concat() must be a list."},
		{name: "given a string, reports the same", source: "print [1].concat(\"a\");", wantError: "1:21 Runtime error at ')': Argument to concat() must be a list."},
		{name: "given no argument, reports the arity", source: "print [1].concat();", wantError: "1:18 Runtime error at ')': Expected 1 arguments but got 0."},
	})
}

func TestInterpretListProperties(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a name a list does not have, reports it at the name", source: "print [1].foo;", wantError: "1:11 Runtime error at 'foo': Undefined property 'foo'."},
		{name: "given a name that belongs to an instance only, reports it as undefined", source: "print [1].length;", wantError: "1:11 Runtime error at 'length': Undefined property 'length'."},
		{name: "given a property on the result of an index, reports it as for any value", source: "print [1][0].append;", wantError: "1:14 Runtime error at 'append': Only instances have properties."},
	})
}

func TestInterpretListsBuiltWithLenAndAppend(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a list built by append and an equal literal, are equal", source: "print [1].append(2) == [1, 2];", wantOutput: "true\n"},
		{name: "given a loop over the length of a list, runs once for each element", source: "var xs = [1, 2, 3]; var i = 0; while (i < len(xs)) { print xs[i]; i = i + 1; }", wantOutput: "1\n2\n3\n"},
		{name: "given a function that receives a list, builds a new list without changing the argument", source: "fun withZero(xs) { return xs.append(0); } var a = [1]; var b = withZero(a); print a; print b;", wantOutput: "[1]\n[1, 0]\n"},
	})
}
