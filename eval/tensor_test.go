package eval_test

import "testing"

func TestInterpretTensorConstruction(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given two rows of three numbers, builds a 2x3 tensor and prints its shape and numbers", source: "print tensor([[1, 2, 3], [4, 5, 6]]);", wantOutput: "tensor(2x3) [[1, 2, 3], [4, 5, 6]]\n"},
		{name: "given one number, builds a 1x1 tensor", source: "print tensor([[7]]);", wantOutput: "tensor(1x1) [[7]]\n"},
		{name: "given fractions and a negative, prints them as print prints numbers", source: "print tensor([[0.5, -1]]);", wantOutput: "tensor(1x2) [[0.5, -1]]\n"},
		{name: "given a column of rows, builds an nx1 tensor", source: "print tensor([[1], [2]]);", wantOutput: "tensor(2x1) [[1], [2]]\n"},
		{name: "given exactly 64 numbers, prints them all", source: "print tensor(range(8).map(fun (i) { return range(8).map(fun (j) { return 0; }); }));", wantOutput: "tensor(8x8) [[0, 0, 0, 0, 0, 0, 0, 0], [0, 0, 0, 0, 0, 0, 0, 0], [0, 0, 0, 0, 0, 0, 0, 0], [0, 0, 0, 0, 0, 0, 0, 0], [0, 0, 0, 0, 0, 0, 0, 0], [0, 0, 0, 0, 0, 0, 0, 0], [0, 0, 0, 0, 0, 0, 0, 0], [0, 0, 0, 0, 0, 0, 0, 0]]\n"},
		{name: "given 65 numbers, prints only the shape", source: "print tensor(range(13).map(fun (i) { return range(5).map(fun (j) { return 0; }); }));", wantOutput: "tensor(13x5)\n"},
		{name: "given a tensor in a list, prints it with the list's rules", source: "print [tensor([[1]])];", wantOutput: "[tensor(1x1) [[1]]]\n"},
		{name: "given a number instead of a list, reports the expected argument", source: "print tensor(1);", wantError: "1:15 Runtime error at ')': Argument to tensor() must be a list of lists of numbers."},
		{name: "given a list of numbers instead of rows, reports the expected argument", source: "print tensor([1, 2]);", wantError: "1:20 Runtime error at ')': Argument to tensor() must be a list of lists of numbers."},
		{name: "given a row holding a string, reports the expected argument", source: "print tensor([[1, \"a\"]]);", wantError: "1:24 Runtime error at ')': Argument to tensor() must be a list of lists of numbers."},
		{name: "given rows of different lengths, reports that they must match", source: "print tensor([[1], [2, 3]]);", wantError: "1:27 Runtime error at ')': Rows of a tensor must all have the same length."},
		{name: "given an empty list of rows, reports that a tensor needs a row and a column", source: "print tensor([]);", wantError: "1:16 Runtime error at ')': A tensor needs at least one row and one column."},
		{name: "given one empty row, reports the same", source: "print tensor([[]]);", wantError: "1:18 Runtime error at ')': A tensor needs at least one row and one column."},
		{name: "given more than a million numbers, reports the ceiling", source: "print tensor(range(1000).map(fun (i) { return range(1001); }));", wantError: "1:62 Runtime error at ')': A tensor can hold at most 1000000 numbers."},
		{name: "given no argument, reports the arity", source: "print tensor();", wantError: "1:14 Runtime error at ')': Expected 1 arguments but got 0."},
	})
}

func TestInterpretColumn(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given three numbers, builds a 3x1 tensor", source: "print column([1, 2, 3]);", wantOutput: "tensor(3x1) [[1], [2], [3]]\n"},
		{name: "given one number, builds a 1x1 tensor", source: "print column([5]);", wantOutput: "tensor(1x1) [[5]]\n"},
		{name: "given a number instead of a list, reports the expected argument", source: "print column(1);", wantError: "1:15 Runtime error at ')': Argument to column() must be a list of numbers."},
		{name: "given a list holding a string, reports the expected argument", source: "print column([1, \"a\"]);", wantError: "1:22 Runtime error at ')': Argument to column() must be a list of numbers."},
		{name: "given a list of lists, reports the expected argument", source: "print column([[1]]);", wantError: "1:19 Runtime error at ')': Argument to column() must be a list of numbers."},
		{name: "given an empty list, reports that a tensor needs a row and a column", source: "print column([]);", wantError: "1:16 Runtime error at ')': A tensor needs at least one row and one column."},
		{name: "given no argument, reports the arity", source: "print column();", wantError: "1:14 Runtime error at ')': Expected 1 arguments but got 0."},
	})
}

func TestInterpretTensorReading(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a 2x3 tensor, rows is 2", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.rows;", wantOutput: "2\n"},
		{name: "given a 2x3 tensor, cols is 3", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.cols;", wantOutput: "3\n"},
		{name: "given row 1 and column 2, get gives the 6", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(1, 2);", wantOutput: "6\n"},
		{name: "given row 0 and column 0, get gives the 1", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(0, 0);", wantOutput: "1\n"},
		{name: "given a whole number written with a zero fraction, get accepts it", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(1.0, 0.0);", wantOutput: "4\n"},
		{name: "given a 2x3 tensor, toList gives a list of its rows", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.toList();", wantOutput: "[[1, 2, 3], [4, 5, 6]]\n"},
		{name: "given a tensor, toList equals the list of rows as a value", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.toList() == [[1, 2, 3], [4, 5, 6]];", wantOutput: "true\n"},
		{name: "given a tensor, toList gives rows that can be indexed", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.toList()[1][0];", wantOutput: "4\n"},
		{name: "given a method read into a variable, calls it later", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); var get = t.get; print get(0, 1);", wantOutput: "2\n"},
		{name: "given a method without a call, shows a native function", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get;", wantOutput: "<native fn>\n"},
		{name: "given a fractional row, reports that row and column must be whole numbers", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(0.5, 0);", wantError: "1:59 Runtime error at ')': Row and column must be whole numbers."},
		{name: "given a string column, reports the same", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(0, \"a\");", wantError: "1:59 Runtime error at ')': Row and column must be whole numbers."},
		{name: "given a row past the end, reports the row and the number of rows", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(2, 0);", wantError: "1:57 Runtime error at ')': Row 2 is out of range for a tensor with 2 rows."},
		{name: "given a negative row, reports it as out of range", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(-1, 0);", wantError: "1:58 Runtime error at ')': Row -1 is out of range for a tensor with 2 rows."},
		{name: "given a column past the end, reports the column and the number of columns", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(0, 3);", wantError: "1:57 Runtime error at ')': Column 3 is out of range for a tensor with 3 columns."},
		{name: "given a negative column, reports it as out of range", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(0, -1);", wantError: "1:58 Runtime error at ')': Column -1 is out of range for a tensor with 3 columns."},
		{name: "given one argument, reports the arity", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.get(0);", wantError: "1:54 Runtime error at ')': Expected 2 arguments but got 1."},
		{name: "given a name a tensor does not have, reports it at the name", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t.foo;", wantError: "1:49 Runtime error at 'foo': Undefined property 'foo'."},
		{name: "given an assignment to rows, reports that only instances have fields", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); t.rows = 1;", wantError: "1:43 Runtime error at 'rows': Only instances have fields."},
	})
}

func TestInterpretTensorIdentity(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given the same tensor twice, == is true", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t == t;", wantOutput: "true\n"},
		{name: "given two tensors with the same numbers, == is false because it is identity", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t == tensor([[1, 2, 3], [4, 5, 6]]);", wantOutput: "false\n"},
		{name: "given the same tensor twice, != is false", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t != t;", wantOutput: "false\n"},
		{name: "given a tensor and a number, == is false", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); print t == 1;", wantOutput: "false\n"},
		{name: "given a tensor in a condition, it is truthy", source: "var t = tensor([[1, 2, 3], [4, 5, 6]]); if (t) print \"yes\";", wantOutput: "yes\n"},
	})
}

func TestInterpretTensorElementwise(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given two tensors of the same shape, + adds element by element", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + b;", wantOutput: "tensor(2x2) [[11, 22], [33, 44]]\n"},
		{name: "given two tensors of the same shape, - subtracts element by element", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a - b;", wantOutput: "tensor(2x2) [[-9, -18], [-27, -36]]\n"},
		{name: "given two tensors of the same shape, * multiplies element by element, not as matrices", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a * b;", wantOutput: "tensor(2x2) [[10, 40], [90, 160]]\n"},
		{name: "given a matrix and a row on the right, the row is applied to every row", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + row;", wantOutput: "tensor(2x2) [[101, 202], [103, 204]]\n"},
		{name: "given a row on the left and a matrix, the row is applied to every row", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print row + a;", wantOutput: "tensor(2x2) [[101, 202], [103, 204]]\n"},
		{name: "given a row on the left in a subtraction, the order of the operands is kept", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print row - a;", wantOutput: "tensor(2x2) [[99, 198], [97, 196]]\n"},
		{name: "given a matrix times a row, multiplies each row by it", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a * row;", wantOutput: "tensor(2x2) [[100, 400], [300, 800]]\n"},
		{name: "given a 1x1 tensor on the right, it is applied to every element", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + s;", wantOutput: "tensor(2x2) [[6, 7], [8, 9]]\n"},
		{name: "given a 1x1 tensor on the left in a subtraction, it is applied to every element", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print s - a;", wantOutput: "tensor(2x2) [[4, 3], [2, 1]]\n"},
		{name: "given a number on the right, it is a 1x1 constant", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + 1;", wantOutput: "tensor(2x2) [[2, 3], [4, 5]]\n"},
		{name: "given a number on the left in a subtraction, it is a 1x1 constant", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print 10 - a;", wantOutput: "tensor(2x2) [[9, 8], [7, 6]]\n"},
		{name: "given a number times a tensor, scales it", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print 2 * a;", wantOutput: "tensor(2x2) [[2, 4], [6, 8]]\n"},
		{name: "given a tensor times a number, scales it", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a * 2;", wantOutput: "tensor(2x2) [[2, 4], [6, 8]]\n"},
		{name: "given a 1x1 tensor and a row, gives the row's shape", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print s + row;", wantOutput: "tensor(1x2) [[105, 205]]\n"},
		{name: "given a sum used twice in one expression, evaluates each side once", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print (a + b) * (a - b);", wantOutput: "tensor(2x2) [[-99, -396], [-891, -1584]]\n"},
		{name: "given the same result twice, == is false because tensors compare by identity", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + b == a + b;", wantOutput: "false\n"},
		{name: "given shapes that do not match, reports both at the operator", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + tensor([[1, 2, 3]]);", wantError: "1:136 Runtime error at '+': Shapes 2x2 and 1x3 do not match."},
		{name: "given a column against a matrix, reports a mismatch because only a row broadcasts", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print tensor([[1], [2]]) + a;", wantError: "1:153 Runtime error at '+': Shapes 2x1 and 2x2 do not match."},
		{name: "given a mismatch in a subtraction, reports the left shape first", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print tensor([[1, 2, 3]]) - a;", wantError: "1:154 Runtime error at '-': Shapes 1x3 and 2x2 do not match."},
		{name: "given a mismatch in a product, reports it at the *", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a * tensor([[1, 2, 3]]);", wantError: "1:136 Runtime error at '*': Shapes 2x2 and 1x3 do not match."},
		{name: "given a tensor and a differentiable value, reports that they can't be mixed", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + value(1);", wantError: "1:136 Runtime error at '+': Tensors and values can't be mixed."},
		{name: "given a differentiable value and a tensor, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print value(1) * a;", wantError: "1:143 Runtime error at '*': Tensors and values can't be mixed."},
		{name: "given a tensor and a string, reports that operands must be tensors or numbers", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + \"x\";", wantError: "1:136 Runtime error at '+': Operands must be tensors or numbers."},
		{name: "given nil and a tensor, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print nil - a;", wantError: "1:138 Runtime error at '-': Operands must be tensors or numbers."},
		{name: "given a tensor times a boolean, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a * true;", wantError: "1:136 Runtime error at '*': Operands must be tensors or numbers."},
		{name: "given a tensor and a list, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + [1];", wantError: "1:136 Runtime error at '+': Operands must be tensors or numbers."},
		{name: "given a result too large for a number, reports an overflow at the operator", source: "var x = tensor([[10000000000]]); var y = x * x; var z = y * y; var w = z * z; var v = w * w; print v * v;", wantError: "1:102 Runtime error at '*': Number overflow."},
	})
}

func TestInterpretTensorOperationsThatAreNotDefined(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a division, reports that operands must be numbers", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a / b;", wantError: "1:136 Runtime error at '/': Operands must be numbers."},
		{name: "given a remainder, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a % b;", wantError: "1:136 Runtime error at '%': Operands must be numbers."},
		{name: "given a comparison, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a < b;", wantError: "1:136 Runtime error at '<': Operands must be numbers."},
		{name: "given a comparison with a number, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a > 1;", wantError: "1:136 Runtime error at '>': Operands must be numbers."},
		{name: "given a negation, reports that the operand must be a number", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print -a;", wantError: "1:134 Runtime error at '-': Operand must be a number."},
	})
}

func TestInterpretMatMul(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given two 2x2 tensors, @ is the matrix product", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a @ b;", wantOutput: "tensor(2x2) [[70, 100], [150, 220]]\n"},
		{name: "given a row and a column, @ gives a 1x1 dot product", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print tensor([[1, 2, 3]]) @ tensor([[1], [2], [3]]);", wantOutput: "tensor(1x1) [[14]]\n"},
		{name: "given a column and a row, @ gives an outer product", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print column([1, 2]) @ tensor([[3, 4, 5]]);", wantOutput: "tensor(2x3) [[3, 4, 5], [6, 8, 10]]\n"},
		{name: "given a 3x2 and a 2x1, @ gives 3x1", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print tensor([[1, 2], [3, 4], [5, 6]]) @ column([1, 1]);", wantOutput: "tensor(3x1) [[3], [7], [11]]\n"},
		{name: "given three tensors, @ groups from the left", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a @ a @ a;", wantOutput: "tensor(2x2) [[37, 54], [81, 118]]\n"},
		{name: "given a sum with a product, @ binds tighter than +", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a + a @ a;", wantOutput: "tensor(2x2) [[8, 12], [18, 26]]\n"},
		{name: "given a number times a tensor then @, * and @ group from the left", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print 2 * a @ a;", wantOutput: "tensor(2x2) [[14, 20], [30, 44]]\n"},
		{name: "given parentheses, they override the grouping", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a @ (a + a);", wantOutput: "tensor(2x2) [[14, 20], [30, 44]]\n"},
		{name: "given a layer, x @ w + b applies the bias row to every sample", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a @ b + row;", wantOutput: "tensor(2x2) [[170, 300], [250, 420]]\n"},
		{name: "given columns that do not equal the rows, reports both shapes at the operator", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print tensor([[1, 2, 3], [4, 5, 6]]) @ tensor([[1, 2, 3], [4, 5, 6]]);", wantError: "1:165 Runtime error at '@': Shapes 2x3 and 2x3 can't be multiplied."},
		{name: "given a number on the right, reports that operands must be tensors", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a @ 1;", wantError: "1:136 Runtime error at '@': Operands must be tensors."},
		{name: "given a number on the left, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print 1 @ a;", wantError: "1:136 Runtime error at '@': Operands must be tensors."},
		{name: "given two numbers, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print 1 @ 2;", wantError: "1:136 Runtime error at '@': Operands must be tensors."},
		{name: "given a string, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a @ \"x\";", wantError: "1:136 Runtime error at '@': Operands must be tensors."},
		{name: "given a differentiable value, reports the same", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print a @ value(1);", wantError: "1:136 Runtime error at '@': Operands must be tensors."},
		{name: "given a product larger than the ceiling, reports it at the operator", source: "var a = tensor([[1, 2], [3, 4]]); var b = tensor([[10, 20], [30, 40]]); var row = tensor([[100, 200]]); var s = tensor([[5]]); print column(range(1000)) @ tensor([range(1001)]);", wantError: "1:154 Runtime error at '@': A tensor can hold at most 1000000 numbers."},
	})
}

func TestInterpretTensorFunctions(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a tensor, relu keeps the positive numbers and zeroes the others", source: "var t = tensor([[1, -2], [3, 4]]); print relu(t);", wantOutput: "tensor(2x2) [[1, 0], [3, 4]]\n"},
		{name: "given zero, relu gives zero", source: "var t = tensor([[1, -2], [3, 4]]); print relu(tensor([[0]]));", wantOutput: "tensor(1x1) [[0]]\n"},
		{name: "given a tensor, tanh keeps the shape", source: "var t = tensor([[1, -2], [3, 4]]); print tanh(t).rows * 10 + tanh(t).cols;", wantOutput: "22\n"},
		{name: "given zero, tanh gives zero", source: "var t = tensor([[1, -2], [3, 4]]); print tanh(tensor([[0]]));", wantOutput: "tensor(1x1) [[0]]\n"},
		{name: "given 1, tanh is about 0.76", source: "var t = tensor([[1, -2], [3, 4]]); print tanh(t).get(0, 0) > 0.76 and tanh(t).get(0, 0) < 0.77;", wantOutput: "true\n"},
		{name: "given -2, tanh is negative and above -1", source: "var t = tensor([[1, -2], [3, 4]]); print tanh(t).get(0, 1) > -1 and tanh(t).get(0, 1) < -0.96;", wantOutput: "true\n"},
		{name: "given a tensor, tanh does not change it", source: "var t = tensor([[1, -2], [3, 4]]); print tanh(t) == t;", wantOutput: "false\n"},
		{name: "given a tensor, sum gives a 1x1 tensor holding the total", source: "var t = tensor([[1, -2], [3, 4]]); print sum(t);", wantOutput: "tensor(1x1) [[6]]\n"},
		{name: "given a tensor, mean gives a 1x1 tensor holding the average", source: "var t = tensor([[1, -2], [3, 4]]); print mean(t);", wantOutput: "tensor(1x1) [[1.5]]\n"},
		{name: "given a single number, sum and mean give that number", source: "var t = tensor([[1, -2], [3, 4]]); print sum(tensor([[7]])).get(0, 0) + mean(tensor([[7]])).get(0, 0);", wantOutput: "14\n"},
		{name: "given a reduction inside arithmetic, the result is a tensor", source: "var t = tensor([[1, -2], [3, 4]]); print sum(t) * 2 + 1;", wantOutput: "tensor(1x1) [[13]]\n"},
		{name: "given a differentiable value, tanh still works as before", source: "var t = tensor([[1, -2], [3, 4]]); print tanh(value(0));", wantOutput: "value(0)\n"},
		{name: "given a plain number, tanh reports that it needs a value or a tensor", source: "var t = tensor([[1, -2], [3, 4]]); print tanh(1);", wantError: "1:48 Runtime error at ')': Argument to tanh() must be a value or a tensor."},
		{name: "given nil, relu reports the same", source: "var t = tensor([[1, -2], [3, 4]]); print relu(nil);", wantError: "1:50 Runtime error at ')': Argument to relu() must be a value or a tensor."},
		{name: "given a list, tanh reports the same", source: "var t = tensor([[1, -2], [3, 4]]); print tanh([1]);", wantError: "1:50 Runtime error at ')': Argument to tanh() must be a value or a tensor."},
		{name: "given a number, sum reports that the argument must be a tensor", source: "var t = tensor([[1, -2], [3, 4]]); print sum(1);", wantError: "1:47 Runtime error at ')': Argument to sum() must be a tensor."},
		{name: "given a list, mean reports the same", source: "var t = tensor([[1, -2], [3, 4]]); print mean([1, 2]);", wantError: "1:53 Runtime error at ')': Argument to mean() must be a tensor."},
		{name: "given a differentiable value, sum reports the same", source: "var t = tensor([[1, -2], [3, 4]]); print sum(value(1));", wantError: "1:54 Runtime error at ')': Argument to sum() must be a tensor."},
		{name: "given no argument, sum reports the arity", source: "var t = tensor([[1, -2], [3, 4]]); print sum();", wantError: "1:46 Runtime error at ')': Expected 1 arguments but got 0."},
		{name: "given a total too large for a number, sum reports an overflow", source: "var t = tensor([[1, -2], [3, 4]]); print sum(tensor([[100000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000, 100000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000]]));", wantError: "1:678 Runtime error at ')': Number overflow."},
		{name: "given a total too large for a number, mean reports an overflow", source: "var t = tensor([[1, -2], [3, 4]]); print mean(tensor([[100000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000, 100000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000]]));", wantError: "1:679 Runtime error at ')': Number overflow."},
	})
}

func TestInterpretTensorBackward(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a tensor that no backward has reached, grad is zeros", source: "var w = tensor([[1, 2]]); print w.grad;", wantOutput: "tensor(1x2) [[0, 0]]\n"},
		{name: "given a sum of squares, backward leaves twice the numbers in grad", source: "var w = tensor([[1, 2]]); var loss = sum(w * w); loss.backward(); print w.grad;", wantOutput: "tensor(1x2) [[2, 4]]\n"},
		{name: "given a call to backward, it returns nil", source: "var w = tensor([[1, 2]]); var loss = sum(w * w); print loss.backward();", wantOutput: "nil\n"},
		{name: "given backward called twice, the gradient is the same, not doubled", source: "var w = tensor([[1, 2]]); var loss = sum(w * w); loss.backward(); loss.backward(); print w.grad;", wantOutput: "tensor(1x2) [[2, 4]]\n"},
		{name: "given a second graph, backward starts from zero again", source: "var w = tensor([[1, 2]]); sum(w * w).backward(); sum(w * 3).backward(); print w.grad;", wantOutput: "tensor(1x2) [[3, 3]]\n"},
		{name: "given a tensor used twice, both shares are added", source: "var w = tensor([[1, 2]]); sum(w * w + w).backward(); print w.grad;", wantOutput: "tensor(1x2) [[3, 5]]\n"},
		{name: "given a grad read earlier, a later backward does not change it", source: "var w = tensor([[1, 2]]); sum(w * w).backward(); var g = w.grad; sum(w * 3).backward(); print g; print w.grad;", wantOutput: "tensor(1x2) [[2, 4]]\ntensor(1x2) [[3, 3]]\n"},
		{name: "given a grad, it has no history and backward on a result of it does not reach w", source: "var w = tensor([[1, 2]]); sum(w * w).backward(); var g = w.grad; sum(g * g).backward(); print w.grad;", wantOutput: "tensor(1x2) [[2, 4]]\n"},
		{name: "given a detached tensor, it has the same numbers", source: "var w = tensor([[1, 2]]); print w.detach();", wantOutput: "tensor(1x2) [[1, 2]]\n"},
		{name: "given a detached tensor, it is a different tensor", source: "var w = tensor([[1, 2]]); print w.detach() == w;", wantOutput: "false\n"},
		{name: "given a detached tensor, its grad is zeros even after backward on the original", source: "var w = tensor([[1, 2]]); sum(w * w).backward(); print w.detach().grad;", wantOutput: "tensor(1x2) [[0, 0]]\n"},
		{name: "given a detached copy used in a product, only the direct path counts", source: "var w = tensor([[1, 2]]); var d = (w * 2).detach(); sum(d * w).backward(); print w.grad;", wantOutput: "tensor(1x2) [[2, 4]]\n"},
		{name: "given a detached tensor, backward on its result does not reach the original", source: "var w = tensor([[1, 2]]); var d = w.detach(); sum(d * d).backward(); print w.grad;", wantOutput: "tensor(1x2) [[0, 0]]\n"},
		{name: "given a method read into a variable, calls it later", source: "var w = tensor([[1, 2]]); var loss = sum(w * w); var go = loss.backward; go(); print w.grad;", wantOutput: "tensor(1x2) [[2, 4]]\n"},
		{name: "given a method without a call, shows a native function", source: "var w = tensor([[1, 2]]); print w.backward;", wantOutput: "<native fn>\n"},
		{name: "given a gradient step written functionally, w moves against the gradient", source: "var w = tensor([[1, 2]]); var w2 = w; sum(w2 * w2).backward(); w2 = (w2 - 0.25 * w2.grad).detach(); print w2;", wantOutput: "tensor(1x2) [[0.5, 1]]\n"},
		{name: "given a result that is not 1x1, backward reports its shape", source: "var w = tensor([[1, 2]]); tensor([[1, 2], [3, 4]]).backward();", wantError: "1:61 Runtime error at ')': backward() needs a 1x1 tensor, not 2x2."},
		{name: "given a row, backward reports its shape", source: "var w = tensor([[1, 2]]); w.backward();", wantError: "1:38 Runtime error at ')': backward() needs a 1x1 tensor, not 1x2."},
		{name: "given an argument, backward reports the arity", source: "var w = tensor([[1, 2]]); sum(w).backward(1);", wantError: "1:44 Runtime error at ')': Expected 0 arguments but got 1."},
		{name: "given a gradient too large for a number, backward reports an overflow", source: "var x = tensor([[0.00000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000001]]); sum(x * 100000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000 * 100000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000).backward();", wantError: "1:649 Runtime error at ')': Number overflow."},
	})
}

func TestInterpretLinspace(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given 0, 1 and 5, gives five evenly spaced numbers including both ends", source: "print linspace(0, 1, 5);", wantOutput: "[0, 0.25, 0.5, 0.75, 1]\n"},
		{name: "given a count of 1, gives only the lower bound", source: "print linspace(3, 9, 1);", wantOutput: "[3]\n"},
		{name: "given a count of 0, gives an empty list", source: "print linspace(2, 5, 0);", wantOutput: "[]\n"},
		{name: "given a count of 2, gives both bounds", source: "print linspace(0, 1, 2);", wantOutput: "[0, 1]\n"},
		{name: "given descending bounds, counts down", source: "print linspace(1, 0, 3);", wantOutput: "[1, 0.5, 0]\n"},
		{name: "given bounds around zero, the middle is exactly zero", source: "print linspace(-1, 1, 3);", wantOutput: "[-1, 0, 1]\n"},
		{name: "given bounds that are not exact in binary, the last element is exactly the upper bound", source: "print linspace(0.1, 0.3, 3)[2] == 0.3;", wantOutput: "true\n"},
		{name: "given a count written with a zero fraction, accepts it", source: "print len(linspace(0, 1, 4.0));", wantOutput: "4\n"},
		{name: "given the largest allowed count, builds that many numbers", source: "print len(linspace(0, 1, 1000000));", wantOutput: "1000000\n"},
		{name: "given a linspace, column turns it into a tensor", source: "print column(linspace(0, 1, 3));", wantOutput: "tensor(3x1) [[0], [0.5], [1]]\n"},
		{name: "given a string bound, reports that bounds must be numbers", source: "print linspace(\"a\", 1, 2);", wantError: "1:25 Runtime error at ')': The bounds of linspace() must be numbers."},
		{name: "given a nil bound, reports the same", source: "print linspace(0, nil, 2);", wantError: "1:25 Runtime error at ')': The bounds of linspace() must be numbers."},
		{name: "given a fractional count, reports the count rule", source: "print linspace(0, 1, 2.5);", wantError: "1:25 Runtime error at ')': The count of linspace() must be a whole number from 0 to 1000000."},
		{name: "given a negative count, reports the same", source: "print linspace(0, 1, -1);", wantError: "1:24 Runtime error at ')': The count of linspace() must be a whole number from 0 to 1000000."},
		{name: "given a string count, reports the same", source: "print linspace(0, 1, \"x\");", wantError: "1:25 Runtime error at ')': The count of linspace() must be a whole number from 0 to 1000000."},
		{name: "given a count above the limit, reports the same", source: "print linspace(0, 1, 1000001);", wantError: "1:29 Runtime error at ')': The count of linspace() must be a whole number from 0 to 1000000."},
		{name: "given one argument, reports the arity", source: "print linspace(1);", wantError: "1:17 Runtime error at ')': Expected 3 arguments but got 1."},
	})
}

func TestInterpretRandn(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given 2, 3 and a seed, gives a 2x3 tensor", source: "print randn(2, 3, 42).rows * 10 + randn(2, 3, 42).cols;", wantOutput: "23\n"},
		{name: "given the same arguments twice, gives the same numbers", source: "print randn(2, 3, 7).toList() == randn(2, 3, 7).toList();", wantOutput: "true\n"},
		{name: "given two seeds, gives different numbers", source: "print randn(2, 3, 7).toList() == randn(2, 3, 8).toList();", wantOutput: "false\n"},
		{name: "given the seed 42, the first number is pinned", source: "print randn(1, 1, 42).get(0, 0);", wantOutput: "1.6407940891549908\n"},
		{name: "given the seed 0, it is accepted", source: "print randn(1, 1, 0).rows;", wantOutput: "1\n"},
		{name: "given the largest allowed seed, it is accepted", source: "print randn(1, 1, 9007199254740992).rows;", wantOutput: "1\n"},
		{name: "given an odd number of elements, every one is filled", source: "print randn(1, 3, 1).toList()[0][2] != 0;", wantOutput: "true\n"},
		{name: "given two calls in one program, they do not share a generator", source: "print randn(1, 1, 5).get(0, 0) == randn(1, 1, 5).get(0, 0);", wantOutput: "true\n"},
		{name: "given zero rows, reports the shape rule", source: "print randn(0, 3, 1);", wantError: "1:20 Runtime error at ')': The shape of randn() must be whole numbers of at least 1."},
		{name: "given a fractional row count, reports the same", source: "print randn(1.5, 3, 1);", wantError: "1:22 Runtime error at ')': The shape of randn() must be whole numbers of at least 1."},
		{name: "given a string row count, reports the same", source: "print randn(\"a\", 3, 1);", wantError: "1:22 Runtime error at ')': The shape of randn() must be whole numbers of at least 1."},
		{name: "given a negative column count, reports the same", source: "print randn(2, -1, 1);", wantError: "1:21 Runtime error at ')': The shape of randn() must be whole numbers of at least 1."},
		{name: "given a negative seed, reports the seed rule", source: "print randn(2, 3, -1);", wantError: "1:21 Runtime error at ')': The seed of randn() must be a whole number from 0 to 9007199254740992."},
		{name: "given a fractional seed, reports the same", source: "print randn(2, 3, 1.5);", wantError: "1:22 Runtime error at ')': The seed of randn() must be a whole number from 0 to 9007199254740992."},
		{name: "given a string seed, reports the same", source: "print randn(2, 3, \"a\");", wantError: "1:22 Runtime error at ')': The seed of randn() must be a whole number from 0 to 9007199254740992."},
		{name: "given a seed above 2^53, reports the same", source: "print randn(2, 3, 9007199254740994);", wantError: "1:35 Runtime error at ')': The seed of randn() must be a whole number from 0 to 9007199254740992."},
		{name: "given more numbers than the ceiling, reports the ceiling", source: "print randn(1001, 1000, 1);", wantError: "1:26 Runtime error at ')': A tensor can hold at most 1000000 numbers."},
		{name: "given a row count beyond any integer, reports the ceiling and allocates nothing", source: "print randn(1000000000000, 1000000000000, 1);", wantError: "1:44 Runtime error at ')': A tensor can hold at most 1000000 numbers."},
		{name: "given one argument, reports the arity", source: "print randn(1);", wantError: "1:14 Runtime error at ')': Expected 3 arguments but got 1."},
	})
}

func TestInterpretTensorBoundaries(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an empty first row and a longer second row, reports that rows must match", source: "print tensor([[], [1]]);", wantError: "1:23 Runtime error at ')': Rows of a tensor must all have the same length."},
		{name: "given a first row and then an empty row, reports that rows must match", source: "print tensor([[1], []]);", wantError: "1:23 Runtime error at ')': Rows of a tensor must all have the same length."},
		{name: "given exactly the ceiling as a row count, builds the tensor", source: "print randn(1000000, 1, 1).rows;", wantOutput: "1000000\n"},
		{name: "given exactly the ceiling as a column count, builds the tensor", source: "print randn(1, 1000000, 1).cols;", wantOutput: "1000000\n"},
		{name: "given one more than the ceiling as a row count, reports the ceiling", source: "print randn(1000001, 1, 1);", wantError: "1:26 Runtime error at ')': A tensor can hold at most 1000000 numbers."},
		{name: "given one more than the ceiling as a column count, reports the ceiling", source: "print randn(1, 1000001, 1);", wantError: "1:26 Runtime error at ')': A tensor can hold at most 1000000 numbers."},
	})
}
