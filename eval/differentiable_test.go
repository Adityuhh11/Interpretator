package eval_test

import "testing"

func TestInterpretValue(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a number, value makes a differentiable value that prints with its number", source: "print value(3);", wantOutput: "value(3)\n"},
		{name: "given a fraction, value prints the shortest exact form", source: "print value(-0.5);", wantOutput: "value(-0.5)\n"},
		{name: "given the name alone, prints it as a native function", source: "print value;", wantOutput: "<native fn>\n"},
		{name: "given the same value twice, == is true because it is identity", source: "var v = value(1); print v == v;", wantOutput: "true\n"},
		{name: "given two values with the same number, == is false because it is identity", source: "print value(1) == value(1);", wantOutput: "false\n"},
		{name: "given a value and its number, == is false", source: "print value(1) == 1;", wantOutput: "false\n"},
		{name: "given a value, it is truthy", source: "if (value(0)) print 1;", wantOutput: "1\n"},
		{
			name:      "given a string, value fails at the closing parenthesis",
			source:    `value("a");`,
			wantError: "1:10 Runtime error at ')': Argument to value() must be a number.",
		},
		{
			name:      "given nil, value fails at the closing parenthesis",
			source:    "value(nil);",
			wantError: "1:10 Runtime error at ')': Argument to value() must be a number.",
		},
		{
			name:      "given a value, value fails: a value is already one",
			source:    "value(value(1));",
			wantError: "1:15 Runtime error at ')': Argument to value() must be a number.",
		},
		{
			name:      "given no argument, value fails with the arity check",
			source:    "value();",
			wantError: "1:7 Runtime error at ')': Expected 1 arguments but got 0.",
		},
	})
}
