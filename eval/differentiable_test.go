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

func TestInterpretValueArithmetic(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given two values, + adds them", source: "print value(2) + value(3);", wantOutput: "value(5)\n"},
		{name: "given two values, - subtracts them", source: "print value(2) - value(3);", wantOutput: "value(-1)\n"},
		{name: "given two values, * multiplies them", source: "print value(2) * value(3);", wantOutput: "value(6)\n"},
		{name: "given two values, / divides them", source: "print value(3) / value(2);", wantOutput: "value(1.5)\n"},
		{name: "given a value and a number, the number is promoted on the right", source: "print value(2) * 3;", wantOutput: "value(6)\n"},
		{name: "given a number and a value, the number is promoted on the left", source: "print 10 - value(4);", wantOutput: "value(6)\n"},
		{name: "given a number divided by a value, the number is promoted", source: "print 12 / value(4);", wantOutput: "value(3)\n"},
		{name: "given a value plus a number, the number is promoted", source: "print value(1) + 2;", wantOutput: "value(3)\n"},
		{name: "given mixed operators, precedence is the same as for numbers", source: "print value(2) + 3 * value(4);", wantOutput: "value(14)\n"},
		{name: "given a grouping, the value inside it is used", source: "print (value(2) + 1) * 2;", wantOutput: "value(6)\n"},
		{name: "given arithmetic on a variable, the variable still holds its own value", source: "var a = value(2); var b = a * 3; print a; print b;", wantOutput: "value(2)\nvalue(6)\n"},
		{name: "given a user function, values pass through it like any other value", source: "fun square(x) { return x * x; } print square(value(3));", wantOutput: "value(9)\n"},
		{
			name:      "given a divisor of zero, / fails at the operator",
			source:    "value(1) / value(0);",
			wantError: "1:10 Runtime error at '/': Division by zero.",
		},
		{
			name:      "given a plain zero divisor, / fails at the operator",
			source:    "value(1) / 0;",
			wantError: "1:10 Runtime error at '/': Division by zero.",
		},
		{
			name:      "given a product beyond the float range, * reports overflow",
			source:    "value(" + largeNumber + ") * " + largeNumber + ";",
			wantError: "1:210 Runtime error at '*': Number overflow.",
		},
		{
			name:      "given a value and a string, + keeps the ordinary type error",
			source:    `value(1) + "a";`,
			wantError: "1:10 Runtime error at '+': Operands must be two numbers or two strings.",
		},
		{
			name:      "given a string and a value, * keeps the ordinary type error",
			source:    `"a" * value(1);`,
			wantError: "1:5 Runtime error at '*': Operands must be numbers.",
		},
		{
			name:      "given a value and nil, - keeps the ordinary type error",
			source:    "value(1) - nil;",
			wantError: "1:10 Runtime error at '-': Operands must be numbers.",
		},
		{
			name:      "given two values, < is not defined",
			source:    "value(1) < value(2);",
			wantError: "1:10 Runtime error at '<': Operands must be numbers.",
		},
		{
			name:      "given a value and a number, >= is not defined",
			source:    "value(1) >= 2;",
			wantError: "1:10 Runtime error at '>=': Operands must be numbers.",
		},
		{
			name:      "given a value, unary minus is not defined",
			source:    "-value(1);",
			wantError: "1:1 Runtime error at '-': Operand must be a number.",
		},
		{name: "given a value and a number, != is true because they are different things", source: "print value(1) != 1;", wantOutput: "true\n"},
	})
}
