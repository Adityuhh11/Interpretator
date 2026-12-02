package eval_test

import (
	"strconv"
	"testing"
)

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

func TestInterpretValueProperties(t *testing.T) {
	overflowSetup := "var x = value(1); var t = x / " + largeNumber + "; var a = t * " + largeNumber + "; var b = a * " + largeNumber + "; b.backward"

	assertPrograms(t, []programCase{
		{name: "given a value, data is its plain number", source: "print value(2.5).data;", wantOutput: "2.5\n"},
		{name: "given a plain number from data, it does arithmetic as a number", source: "print value(2).data + 1;", wantOutput: "3\n"},
		{name: "given a value before backward, grad is 0", source: "print value(2).grad;", wantOutput: "0\n"},
		{name: "given the result of an expression, data is the number it computed", source: "var x = value(3); print (x * x + 2 * x).data;", wantOutput: "15\n"},
		{
			name:       "given y = x * x + 2 * x at 3, backward gives x the gradient 2x + 2",
			source:     "var x = value(3); var y = x * x + 2 * x; y.backward(); print y.data; print x.grad; print y.grad;",
			wantOutput: "15\n8\n1\n",
		},
		{
			name:       "given a value used twice, backward accumulates both shares",
			source:     "var x = value(3); var y = x * x; y.backward(); print x.grad;",
			wantOutput: "6\n",
		},
		{
			name:       "given backward called twice, the gradients are the same as after once",
			source:     "var x = value(3); var y = x * x; y.backward(); y.backward(); print x.grad;",
			wantOutput: "6\n",
		},
		{
			name:       "given a constant promoted from a number, backward still reaches the value",
			source:     "var x = value(4); var y = 10 / x; y.backward(); print x.grad;",
			wantOutput: "-0.625\n",
		},
		{name: "given a call to backward, it returns nil", source: "print value(1).backward();", wantOutput: "nil\n"},
		{name: "given backward without a call, it is a native function", source: "print value(1).backward;", wantOutput: "<native fn>\n"},
		{
			name:       "given backward stored in a variable, it still belongs to its value",
			source:     "var x = value(3); var y = x * x; var run = y.backward; run(); print x.grad;",
			wantOutput: "6\n",
		},
		{
			name:      "given a name a value does not have, get fails with the ordinary message",
			source:    "value(1).size;",
			wantError: "1:10 Runtime error at 'size': Undefined property 'size'.",
		},
		{
			name:      "given an assignment to data, set fails because values have no fields",
			source:    "value(1).data = 2;",
			wantError: "1:10 Runtime error at 'data': Only instances have fields.",
		},
		{
			name:      "given backward on a plain number, get fails because numbers have no properties",
			source:    "var n = 3; n.backward();",
			wantError: "1:14 Runtime error at 'backward': Only instances have properties.",
		},
		{
			name:      "given a gradient beyond the float range, backward fails at the closing parenthesis",
			source:    overflowSetup + "();",
			wantError: "1:" + strconv.Itoa(len(overflowSetup)+2) + " Runtime error at ')': Number overflow.",
		},
	})
}

func TestInterpretTanhAndReLU(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a value of 0, tanh is 0", source: "print tanh(value(0));", wantOutput: "value(0)\n"},
		{name: "given a value of 1, tanh is the hyperbolic tangent", source: "print tanh(value(1)).data;", wantOutput: "0.7615941559557649\n"},
		{name: "given a positive value, relu passes it on", source: "print relu(value(2));", wantOutput: "value(2)\n"},
		{name: "given a negative value, relu gives 0", source: "print relu(value(-2));", wantOutput: "value(0)\n"},
		{name: "given the names alone, they print as native functions", source: "print tanh; print relu;", wantOutput: "<native fn>\n<native fn>\n"},
		{
			name:       "given tanh at 0, backward gives the gradient 1",
			source:     "var x = value(0); var y = tanh(x); y.backward(); print x.grad;",
			wantOutput: "1\n",
		},
		{
			name:       "given relu of a positive value, backward gives the gradient 1",
			source:     "var x = value(2); var y = relu(x); y.backward(); print x.grad;",
			wantOutput: "1\n",
		},
		{
			name:       "given relu of a negative value, backward gives the gradient 0",
			source:     "var x = value(-2); var y = relu(x); y.backward(); print x.grad;",
			wantOutput: "0\n",
		},
		{
			name:       "given tanh and relu inside arithmetic, the value flows through",
			source:     "print relu(tanh(value(0)) - 1) + 2;",
			wantOutput: "value(2)\n",
		},
		{
			name:      "given a plain number, tanh fails at the closing parenthesis",
			source:    "tanh(1);",
			wantError: "1:7 Runtime error at ')': Argument to tanh() must be a value or a tensor.",
		},
		{
			name:      "given nil, relu fails at the closing parenthesis",
			source:    "relu(nil);",
			wantError: "1:9 Runtime error at ')': Argument to relu() must be a value or a tensor.",
		},
		{
			name:      "given no argument, tanh fails with the arity check",
			source:    "tanh();",
			wantError: "1:6 Runtime error at ')': Expected 1 arguments but got 0.",
		},
	})
}
