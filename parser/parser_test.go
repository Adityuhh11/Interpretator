package parser_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/parser"
	"github.com/Adityuhh11/Interpretator/scanner"
	"github.com/Adityuhh11/Interpretator/token"
)

type parseCase struct {
	name   string
	source string
	want   string
}

func parseSource(t *testing.T, source string) ([]ast.Stmt, error) {
	t.Helper()
	tokens, err := scanner.Scan(source)
	if err != nil {
		t.Fatalf("Scan(%q) failed: %v", source, err)
	}
	return parser.Parse(tokens)
}

func parseExpression(t *testing.T, source string) ast.Expr {
	t.Helper()
	statements, err := parseSource(t, source+";")
	if err != nil {
		t.Fatalf("Parse(%q) error: %v", source, err)
	}
	if len(statements) != 1 {
		t.Fatalf("Parse(%q) = %d statements, want 1", source, len(statements))
	}
	statement, ok := statements[0].(*ast.ExpressionStmt)
	if !ok {
		t.Fatalf("Parse(%q) = %T, want *ast.ExpressionStmt", source, statements[0])
	}
	return statement.Expression
}

func assertTrees(t *testing.T, tests []parseCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ast.Print(parseExpression(t, tt.source)); got != tt.want {
				t.Errorf("Parse(%q) = %q, want %q", tt.source, got, tt.want)
			}
		})
	}
}

func assertPrograms(t *testing.T, tests []parseCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statements, err := parseSource(t, tt.source)
			if err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.source, err)
			}
			printed := make([]string, 0, len(statements))
			for _, statement := range statements {
				printed = append(printed, ast.PrintStatement(statement))
			}
			if got := strings.Join(printed, " "); got != tt.want {
				t.Errorf("Parse(%q) = %q, want %q", tt.source, got, tt.want)
			}
		})
	}
}

func assertErrors(t *testing.T, tests []parseCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statements, err := parseSource(t, tt.source)
			if err == nil {
				t.Fatalf("Parse(%q) = %v, want error %q", tt.source, statements, tt.want)
			}
			if got := err.Error(); got != tt.want {
				t.Errorf("Parse(%q) error = %q, want %q", tt.source, got, tt.want)
			}
		})
	}
}

func TestErrorMessage(t *testing.T) {
	tests := []struct {
		name string
		err  *parser.Error
		want string
	}{
		{
			name: "given an operator token, names its lexeme in single quotes",
			err: &parser.Error{
				Token:   token.Token{Type: token.Plus, Lexeme: "+", Line: 1, Column: 5},
				Message: "Expect expression.",
			},
			want: "1:5 Error at '+': Expect expression.",
		},
		{
			name: "given a multi-character lexeme, quotes the whole lexeme",
			err: &parser.Error{
				Token:   token.Token{Type: token.Identifier, Lexeme: "foo", Line: 2, Column: 3},
				Message: "Expect ')' after expression.",
			},
			want: "2:3 Error at 'foo': Expect ')' after expression.",
		},
		{
			name: "given the EOF token, says at end instead of an empty lexeme",
			err: &parser.Error{
				Token:   token.Token{Type: token.EOF, Lexeme: "", Line: 3, Column: 1},
				Message: "Expect expression.",
			},
			want: "3:1 Error at end: Expect expression.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseLiterals(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given an integer, returns a number literal", source: "123", want: "123"},
		{name: "given a decimal, returns a number literal", source: "45.67", want: "45.67"},
		{name: "given a string, returns its text without quotes", source: `"hi"`, want: "hi"},
		{name: "given true, returns a true literal", source: "true", want: "true"},
		{name: "given false, returns a false literal", source: "false", want: "false"},
		{name: "given nil, returns a nil literal", source: "nil", want: "nil"},
	})
}

func TestParseGrouping(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a parenthesised literal, wraps it in a group", source: "(1)", want: "(group 1)"},
		{name: "given nested parentheses, nests the groups", source: "((1))", want: "(group (group 1))"},
	})
}

func TestParseSyntaxErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a lone closing paren, reports expected expression at it", source: ")", want: "1:1 Error at ')': Expect expression."},
		{name: "given empty parentheses, reports expected expression at the closer", source: "()", want: "1:2 Error at ')': Expect expression."},
		{name: "given an unclosed paren, reports the missing closer at end", source: "(1", want: "1:3 Error at end: Expect ')' after expression."},
		{name: "given a second operand in parentheses, reports the missing closer at it", source: "(1 2)", want: "1:4 Error at '2': Expect ')' after expression."},
	})
}

func TestParseUnary(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given minus before a number, builds a negation", source: "-1", want: "(- 1)"},
		{name: "given bang before a boolean, builds a logical not", source: "!true", want: "(! true)"},
		{name: "given two bangs, nests to the right", source: "!!true", want: "(! (! true))"},
		{name: "given two minuses, nests to the right", source: "--1", want: "(- (- 1))"},
		{name: "given minus before a group, negates the group", source: "-(1)", want: "(- (group 1))"},
	})
}

func TestParseUnaryErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a minus with no operand, reports expected expression at end", source: "-", want: "1:2 Error at end: Expect expression."},
	})
}

func TestParseFactor(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a product, builds a multiplication", source: "1 * 2", want: "(* 1 2)"},
		{name: "given a quotient, builds a division", source: "6 / 3", want: "(/ 6 3)"},
		{name: "given a remainder, builds a remainder node", source: "5 % 3", want: "(% 5 3)"},
		{name: "given a matrix product, builds an @ node", source: "a @ b", want: "(@ a b)"},
		{name: "given two matrix products, groups from the left", source: "a @ b @ c", want: "(@ (@ a b) c)"},
		{name: "given a matrix product after a product, groups from the left", source: "a * b @ c", want: "(@ (* a b) c)"},
		{name: "given a product after a matrix product, groups from the left", source: "a @ b * c", want: "(* (@ a b) c)"},
		{name: "given a negation then a matrix product, binds the unary tighter", source: "-a @ b", want: "(@ (- a) b)"},
		{name: "given a remainder after a quotient, groups from the left", source: "8 / 4 % 3", want: "(% (/ 8 4) 3)"},
		{name: "given a quotient after a remainder, groups from the left", source: "8 % 4 / 2", want: "(/ (% 8 4) 2)"},
		{name: "given a negation then a remainder, binds the unary tighter", source: "-7 % 3", want: "(% (- 7) 3)"},
		{name: "given two multiplications, groups from the left", source: "1 * 2 * 3", want: "(* (* 1 2) 3)"},
		{name: "given two divisions, groups from the left", source: "8 / 4 / 2", want: "(/ (/ 8 4) 2)"},
		{name: "given a negation then a product, binds the unary tighter", source: "-1 * 2", want: "(* (- 1) 2)"},
		{name: "given a parenthesised quotient as operand, keeps the group", source: "2 * (3 / 4)", want: "(* 2 (group (/ 3 4)))"},
	})
}

func TestParseFactorErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a missing right operand, reports expected expression at end", source: "1 *", want: "1:4 Error at end: Expect expression."},
		{name: "given a matrix product with no right operand, reports expected expression at end", source: "a @", want: "1:4 Error at end: Expect expression."},
		{name: "given a remainder with no right operand, reports expected expression at end", source: "1 %", want: "1:4 Error at end: Expect expression."},
	})
}

func TestParseTerm(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a sum, builds an addition", source: "1 + 2", want: "(+ 1 2)"},
		{name: "given a difference, builds a subtraction", source: "5 - 3", want: "(- 5 3)"},
		{name: "given two subtractions, groups from the left", source: "10 - 4 - 3", want: "(- (- 10 4) 3)"},
		{name: "given a sum with a product, binds the product tighter", source: "1 + 2 * 3", want: "(+ 1 (* 2 3))"},
	})
}

func TestParseTermErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a missing right operand, reports expected expression at end", source: "1 +", want: "1:4 Error at end: Expect expression."},
	})
}

func TestParseComparison(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given greater, builds a comparison", source: "2 > 1", want: "(> 2 1)"},
		{name: "given greater-or-equal, builds a comparison", source: "2 >= 1", want: "(>= 2 1)"},
		{name: "given less, builds a comparison", source: "1 < 2", want: "(< 1 2)"},
		{name: "given less-or-equal, builds a comparison", source: "1 <= 2", want: "(<= 1 2)"},
		{name: "given two comparisons, groups from the left", source: "1 < 2 < 3", want: "(< (< 1 2) 3)"},
		{name: "given a sum as operand, binds the sum tighter", source: "1 + 2 < 4", want: "(< (+ 1 2) 4)"},
	})
}

func TestParseEquality(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given equal-equal, builds an equality", source: "1 == 1", want: "(== 1 1)"},
		{name: "given bang-equal, builds an inequality", source: "1 != 2", want: "(!= 1 2)"},
		{name: "given two equalities, groups from the left", source: "1 == 1 == true", want: "(== (== 1 1) true)"},
		{name: "given a comparison as operand, binds the comparison tighter", source: "1 < 2 == true", want: "(== (< 1 2) true)"},
	})
}

func TestParseEqualityErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a missing right operand, reports expected expression at end", source: "1 ==", want: "1:5 Error at end: Expect expression."},
	})
}

func TestParsePrecedence(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a quotient then a difference, divides first", source: "6 / 3 - 1", want: "(- (/ 6 3) 1)"},
		{name: "given a difference then a quotient, divides first", source: "1 - 6 / 3", want: "(- 1 (/ 6 3))"},
		{name: "given a sum then a matrix product, multiplies first", source: "a + b @ c", want: "(+ a (@ b c))"},
		{name: "given a matrix product then a sum, multiplies first", source: "a @ b + c", want: "(+ (@ a b) c)"},
		{name: "given a sum then a remainder, takes the remainder first", source: "1 + 5 % 3", want: "(+ 1 (% 5 3))"},
		{name: "given a remainder then a difference, takes the remainder first", source: "5 % 3 - 1", want: "(- (% 5 3) 1)"},
		{name: "given a negation then a sum, negates first", source: "-2 + 3", want: "(+ (- 2) 3)"},
		{name: "given a bang then an equality, negates first", source: "!true == false", want: "(== (! true) false)"},
		{name: "given sums and products around a comparison, compares last", source: "1 + 2 < 3 * 4", want: "(< (+ 1 2) (* 3 4))"},
		{name: "given comparisons around an equality, compares first", source: "1 < 2 == 3 > 4", want: "(== (< 1 2) (> 3 4))"},
		{name: "given parentheses around a sum, overrides precedence", source: "(1 + 2) * 3", want: "(* (group (+ 1 2)) 3)"},
		{name: "given every level in one expression, nests by precedence", source: "1 == 2 < 3 + 4 * -5", want: "(== 1 (< 2 (+ 3 (* 4 (- 5)))))"},
	})
}

func TestParseAssociativity(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a chain of differences, groups from the left", source: "1 - 2 - 3", want: "(- (- 1 2) 3)"},
		{name: "given a sum and difference, groups from the left", source: "1 + 2 - 3", want: "(- (+ 1 2) 3)"},
		{name: "given a quotient and product, groups from the left", source: "1 / 2 * 3", want: "(* (/ 1 2) 3)"},
		{name: "given an equality and inequality, groups from the left", source: "1 == 2 != 3", want: "(!= (== 1 2) 3)"},
	})
}

func TestParseComparisonErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a missing right operand, reports expected expression at end", source: "1 <", want: "1:4 Error at end: Expect expression."},
	})
}

func TestParseTrailingTokens(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given two expressions in a row, reports the missing semicolon at the second", source: "1 2", want: "1:3 Error at '2': Expect ';' after expression."},
		{name: "given an extra closing paren, reports the missing semicolon at it", source: "(1))", want: "1:4 Error at ')': Expect ';' after expression."},
		{name: "given an identifier after a valid expression, reports the missing semicolon at it", source: "1 foo", want: "1:3 Error at 'foo': Expect ';' after expression."},
	})
}

func TestParseExpressionStatement(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given an expression and a semicolon, builds an expression statement", source: "1 + 2;", want: "(expr (+ 1 2))"},
		{name: "given a literal and a semicolon, builds an expression statement", source: "nil;", want: "(expr nil)"},
	})
}

func TestParsePrintStatement(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given print and a number, builds a print statement", source: "print 1;", want: "(print 1)"},
		{name: "given print and a sum, prints the whole expression", source: "print 1 + 2;", want: "(print (+ 1 2))"},
		{name: "given print and a string, builds a print statement", source: `print "hi";`, want: "(print hi)"},
	})
}

func TestParseProgram(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given empty source, returns no statements", source: "", want: ""},
		{name: "given only a comment, returns no statements", source: "// nothing here", want: ""},
		{name: "given two statements, returns them in source order", source: "print 1; 2;", want: "(print 1) (expr 2)"},
		{name: "given statements on separate lines, returns them in source order", source: "print 1;\nprint 2;\nprint 3;", want: "(print 1) (print 2) (print 3)"},
	})
}

func TestParseVariableExpression(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given an identifier, builds a variable read", source: "a", want: "a"},
		{name: "given an identifier in a sum, uses it as an operand", source: "a + 1", want: "(+ a 1)"},
		{name: "given an identifier with a longer name, keeps the whole name", source: "total_2", want: "total_2"},
	})
}

func TestParseVarDeclaration(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given var with an initializer, builds a declaration holding it", source: "var a = 1;", want: "(var a 1)"},
		{name: "given var without an initializer, builds a declaration without one", source: "var a;", want: "(var a)"},
		{name: "given an expression initializer, keeps the whole expression", source: "var a = 1 + 2;", want: "(var a (+ 1 2))"},
		{name: "given an initializer that reads another variable, builds a variable read", source: "var a; var b = a;", want: "(var a) (var b a)"},
		{name: "given a declaration between statements, keeps the source order", source: "print 1; var a = 2; print a;", want: "(print 1) (var a 2) (print a)"},
	})
}

func TestParseVarDeclarationErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given var without a name, reports expected variable name at the semicolon", source: "var;", want: "1:4 Error at ';': Expect variable name."},
		{name: "given var with a number as name, reports expected variable name at it", source: "var 1;", want: "1:5 Error at '1': Expect variable name."},
		{name: "given var with a keyword as name, reports expected variable name at it", source: "var print;", want: "1:5 Error at 'print': Expect variable name."},
		{name: "given an equals sign without a value, reports expected expression at the semicolon", source: "var a = ;", want: "1:9 Error at ';': Expect expression."},
		{name: "given a declaration without a semicolon at end of input, reports it at end", source: "var a = 1", want: "1:10 Error at end: Expect ';' after variable declaration."},
		{name: "given a name followed by a number, reports the missing semicolon at the number", source: "var a 1;", want: "1:7 Error at '1': Expect ';' after variable declaration."},
	})
}

func TestParseAssignment(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a variable, an equals sign and a value, builds an assignment", source: "a = 1", want: "(= a 1)"},
		{name: "given an expression as value, assigns the whole expression", source: "a = 1 + 2", want: "(= a (+ 1 2))"},
		{name: "given a chain of assignments, nests to the right", source: "a = b = 2", want: "(= a (= b 2))"},
		{name: "given a variable on the right, assigns a variable read", source: "a = b", want: "(= a b)"},
		{name: "given a double equals sign, builds an equality and not an assignment", source: "a == b", want: "(== a b)"},
		{name: "given an assignment inside parentheses, keeps the group", source: "(a = 1)", want: "(group (= a 1))"},
		{name: "given an assignment as an operand, groups it explicitly", source: "1 + (a = 2)", want: "(+ 1 (group (= a 2)))"},
	})
}

func TestParseAssignmentErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a number as target, reports invalid target at the equals sign", source: "1 = 2;", want: "1:3 Error at '=': Invalid assignment target."},
		{name: "given a sum as target, reports invalid target at the equals sign", source: "a + b = c;", want: "1:7 Error at '=': Invalid assignment target."},
		{name: "given a parenthesised variable as target, reports invalid target", source: "(a) = 3;", want: "1:5 Error at '=': Invalid assignment target."},
		{name: "given a negated variable as target, reports invalid target", source: "-a = 1;", want: "1:4 Error at '=': Invalid assignment target."},
		{name: "given an assignment without a value, reports expected expression at the semicolon", source: "a = ;", want: "1:5 Error at ';': Expect expression."},
		{name: "given an assignment after a missing value in a chain, reports the missing value", source: "a = b = ;", want: "1:9 Error at ';': Expect expression."},
	})
}

func TestParseBlock(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given empty braces, builds an empty block", source: "{}", want: "(block)"},
		{name: "given a statement in braces, builds a block holding it", source: "{ print 1; }", want: "(block (print 1))"},
		{name: "given a declaration and a use, keeps them in order", source: "{ var a = 1; print a; }", want: "(block (var a 1) (print a))"},
		{name: "given a block in a block, nests the inner block", source: "{ { print 1; } }", want: "(block (block (print 1)))"},
		{name: "given a statement after a block, keeps it outside the block", source: "{ print 1; } print 2;", want: "(block (print 1)) (print 2)"},
		{name: "given two blocks, builds two statements", source: "{ print 1; } { print 2; }", want: "(block (print 1)) (block (print 2))"},
		{name: "given a block over several lines, builds the same block", source: "{\n  var a = 1;\n  print a;\n}", want: "(block (var a 1) (print a))"},
	})
}

func TestParseBlockErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given an unclosed block at end of input, reports the missing brace at end", source: "{", want: "1:2 Error at end: Expect '}' after block."},
		{name: "given a statement and no closing brace, reports the missing brace at end", source: "{ print 1;", want: "1:11 Error at end: Expect '}' after block."},
		{name: "given an error inside a block, recovers per statement and reports the next one", source: "{ print; print 1; var; }", want: "1:8 Error at ';': Expect expression.\n1:22 Error at ';': Expect variable name."},
		{name: "given a closing brace alone, reports expected expression at it", source: "}", want: "1:1 Error at '}': Expect expression."},
		{name: "given an error inside a nested block, reports the inner error", source: "{ { print; } }", want: "1:10 Error at ';': Expect expression."},
	})
}

func TestParseReportsEveryError(t *testing.T) {
	assertErrors(t, []parseCase{
		{
			name:   "given two bad statements, reports both",
			source: "print;\nprint;",
			want:   "1:6 Error at ';': Expect expression.\n2:6 Error at ';': Expect expression.",
		},
		{
			name:   "given a good statement between two bad ones, reports only the bad ones",
			source: "var;\nprint 1;\nvar 2;",
			want:   "1:4 Error at ';': Expect variable name.\n3:5 Error at '2': Expect variable name.",
		},
		{
			name:   "given an error before a statement keyword, resumes at that keyword",
			source: "print 1 2 print;",
			want:   "1:9 Error at '2': Expect ';' after value.\n1:16 Error at ';': Expect expression.",
		},
		{
			name:   "given an error in the middle of a line, skips to the next semicolon",
			source: "print 1 + * 2 3; print;",
			want:   "1:11 Error at '*': Expect expression.\n1:23 Error at ';': Expect expression.",
		},
		{
			name:   "given an invalid assignment target, reports it and carries on",
			source: "1 = 2; print;",
			want:   "1:3 Error at '=': Invalid assignment target.\n1:13 Error at ';': Expect expression.",
		},
		{
			name:   "given a single error, reports just that one",
			source: "print;",
			want:   "1:6 Error at ';': Expect expression.",
		},
	})
}

func TestParseReportsTheKnownFollowUpErrorOfPanicMode(t *testing.T) {
	assertErrors(t, []parseCase{
		{
			name:   "given a missing semicolon right before a closing brace, also reports the unclosed block",
			source: "{ print 1 }",
			want:   "1:11 Error at '}': Expect ';' after value.\n1:12 Error at end: Expect '}' after block.",
		},
	})
}

func TestParseStatementErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given print without a semicolon at end of input, reports it at end", source: "print 1", want: "1:8 Error at end: Expect ';' after value."},
		{name: "given an expression without a semicolon at end of input, reports it at end", source: "1 + 2", want: "1:6 Error at end: Expect ';' after expression."},
		{name: "given two prints on one line without a semicolon, reports the second print", source: "print 1 print 2;", want: "1:9 Error at 'print': Expect ';' after value."},
		{name: "given print without an expression, reports expected expression at the semicolon", source: "print;", want: "1:6 Error at ';': Expect expression."},
	})
}

func FuzzParse(f *testing.F) {
	seeds := []string{
		"", "1;", "1 + 2 * 3;", "-1;", "!!true;", "((1));", "(1 + 2) * 3;",
		"(1", ")", "()", "-", "1 +", "1 ==", "1 2", "1 < 2 == 3 > 4;",
		`"abc`, "$", "var x = 1;", "print 1;", "print;", "print 1", "print 1; 2;",
		"a or b and c;", "a or;", "or a;", "a or b = c;",
		"if (a) print 1; else print 2;", "if (a) if (b) print 1; else print 2;", "if (", "if (a)", "else", "if (a) var b;",
		"while (true) print 1;", "while (a) { print 1; }", "while (", "while (a)", "while (a) var b;",
		"for (;;) print 1;", "for (var i = 0; i < 3; i = i + 1) print i;", "for (i = 0; ; ) {}", "for (", "for (;;", "for (var", "for (;;) var a;",
		"f();", "f(1, 2)(3);", "f(", "f(1,", "f(,)", "f(1 2)", "-f(1) * g(2);", "f(1) = 2;",
		"fun f() {}", "fun f(a, b) { return a + b; }", "fun", "fun f", "fun f(", "fun f(a,", "fun f(a,)", "fun f() {", "fun f() print 1;",
		"fun outer() { fun inner() { return 1; } return inner; }", "if (a) fun f() {}",
		"return;", "return 1;", "return", "return 1", "return 1 2;", "fun f() { return f(f); }",
		"class A {}", "class A { f() {} g(a, b) { return a; } }", "class", "class A", "class A {", "class A { f() }", "class A { fun f() {} }",
		"class A { init(x) { this.x = x; } }", "class A { f() { class B { g() { return this; } } } }", "if (a) class A {}",
		"a.b;", "a.b.c();", "a().b = 1;", "a.b = c.d = 1;", "a.", "a..b;", "a.1;", "a.b() = 1;", "(a.b) = 1;", "this;", "this.x = this;", "this = 1;",
		"class A < B {}", "class A < B { f() { super.f(); } }", "class A < A {}", "class A <", "class A < {}", "class A < 1 {}", "class A < B.C {}", "class A < B < C {}", "class A < B",
		"super;", "super.", "super.f", "super.f();", "super.1;", "super..f;", "super = 1;", "super.f = 1;", "print super;", "-super.f(super.g());", "class A < B { init() { super.init(1)(2).x; } }",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		tokens, _ := scanner.Scan(source)

		statements, err := parser.Parse(tokens)

		var syntaxError *parser.Error
		if err != nil {
			if !errors.As(err, &syntaxError) || statements != nil {
				t.Fatalf("Parse(%q) = %v, %v: want no statements and a *parser.Error", source, statements, err)
			}
			return
		}
		for _, statement := range statements {
			ast.PrintStatement(statement)
		}
	})
}

func TestParseErrorPositions(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a missing operand at end of a later line, reports that line", source: "1 +\n", want: "2:1 Error at end: Expect expression."},
		{name: "given a bad token mid-line on a later line, reports its column", source: "1 +\n  * 2", want: "2:3 Error at '*': Expect expression."},
		{name: "given a missing closer after a line break, reports the token on the next line", source: "(1\n2)", want: "2:1 Error at '2': Expect ')' after expression."},
	})
}

func TestParseLogical(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given two operands and or, builds an or node", source: "a or b", want: "(or a b)"},
		{name: "given two operands and and, builds an and node", source: "a and b", want: "(and a b)"},
		{name: "given literals, accepts any expression as operand", source: "1 or 2", want: "(or 1 2)"},
		{name: "given a unary operand, negates before combining", source: "!a or b", want: "(or (! a) b)"},
		{name: "given a comparison operand, compares before combining", source: "a == 1 and b != 2", want: "(and (== a 1) (!= b 2))"},
		{name: "given a grouping, keeps it as an operand", source: "(a or b) and c", want: "(and (group (or a b)) c)"},
	})
}

func TestParseLogicalPrecedence(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given or then and, and binds tighter", source: "a or b and c", want: "(or a (and b c))"},
		{name: "given and then or, and binds tighter", source: "a and b or c", want: "(or (and a b) c)"},
		{name: "given an assignment of an or, assigns the whole or", source: "a = b or c", want: "(= a (or b c))"},
		{name: "given an assignment of an and, assigns the whole and", source: "a = b and c", want: "(= a (and b c))"},
		{name: "given a chained assignment of an or, stays right associative", source: "a = b = c or d", want: "(= a (= b (or c d)))"},
		{name: "given parentheses around an or, overrides precedence", source: "a and (b or c)", want: "(and a (group (or b c)))"},
	})
}

func TestParseLogicalAssociativity(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a chain of ors, groups from the left", source: "a or b or c", want: "(or (or a b) c)"},
		{name: "given a chain of ands, groups from the left", source: "a and b and c", want: "(and (and a b) c)"},
		{name: "given a mixed chain, groups each level from the left", source: "a or b or c and d and e", want: "(or (or a b) (and (and c d) e))"},
	})
}

func TestParseLogicalErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given or without a right operand, reports expected expression at the semicolon", source: "a or;", want: "1:5 Error at ';': Expect expression."},
		{name: "given and without a right operand, reports expected expression at the semicolon", source: "a and;", want: "1:6 Error at ';': Expect expression."},
		{name: "given or without a left operand, reports expected expression at the keyword", source: "or a;", want: "1:1 Error at 'or': Expect expression."},
		{name: "given an or as assignment target, reports invalid target", source: "a or b = c;", want: "1:8 Error at '=': Invalid assignment target."},
	})
}

func TestParseIf(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given an if without else, builds an if with no else branch", source: "if (a) print 1;", want: "(if a (print 1))"},
		{name: "given an if with else, builds both branches", source: "if (a) print 1; else print 2;", want: "(if a (print 1) (print 2))"},
		{name: "given a compound condition, keeps the whole expression", source: "if (a == 1) print 1;", want: "(if (== a 1) (print 1))"},
		{name: "given a logical condition, keeps the whole expression", source: "if (a or b and c) print 1;", want: "(if (or a (and b c)) (print 1))"},
		{name: "given a block as then branch, keeps the block", source: "if (a) { print 1; print 2; }", want: "(if a (block (print 1) (print 2)))"},
		{name: "given blocks in both branches, keeps both blocks", source: "if (a) { print 1; } else { print 2; }", want: "(if a (block (print 1)) (block (print 2)))"},
		{name: "given an expression statement as then branch, keeps it", source: "if (a) b = 1;", want: "(if a (expr (= b 1)))"},
		{name: "given an else if chain, nests each if in the else position", source: "if (a) print 1; else if (b) print 2; else print 3;", want: "(if a (print 1) (if b (print 2) (print 3)))"},
		{name: "given a statement after an if, keeps it outside the if", source: "if (a) print 1; print 2;", want: "(if a (print 1)) (print 2)"},
		{name: "given an if over several lines, builds the same tree", source: "if (a)\n  print 1;\nelse\n  print 2;", want: "(if a (print 1) (print 2))"},
		{name: "given an if inside a block, builds it as a block statement", source: "{ if (a) print 1; }", want: "(block (if a (print 1)))"},
	})
}

func TestParseDanglingElse(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given an else after two nested ifs, binds it to the inner if", source: "if (a) if (b) print 1; else print 2;", want: "(if a (if b (print 1) (print 2)))"},
		{name: "given braces around the inner if, binds the else to the outer if", source: "if (a) { if (b) print 1; } else print 2;", want: "(if a (block (if b (print 1))) (print 2))"},
		{name: "given an else for each of three nested ifs, binds each to the nearest free if", source: "if (a) if (b) print 1; else print 2; else print 3;", want: "(if a (if b (print 1) (print 2)) (print 3))"},
	})
}

func TestParseIfErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given no opening parenthesis, reports it at the condition", source: "if a) print 1;", want: "1:4 Error at 'a': Expect '(' after 'if'."},
		{name: "given no closing parenthesis, reports it at the next token", source: "if (a print 1;", want: "1:7 Error at 'print': Expect ')' after if condition."},
		{name: "given an empty condition, reports expected expression at the parenthesis", source: "if () print 1;", want: "1:5 Error at ')': Expect expression."},
		{name: "given no then branch, reports expected expression at end", source: "if (a)", want: "1:7 Error at end: Expect expression."},
		{name: "given else without a branch, reports expected expression at end", source: "if (a) print 1; else", want: "1:21 Error at end: Expect expression."},
		{name: "given a declaration as then branch, reports it because only statements are allowed", source: "if (a) var b = 1;", want: "1:8 Error at 'var': Expect expression."},
		{name: "given else without an if, reports expected expression at the else", source: "else print 1;", want: "1:1 Error at 'else': Expect expression."},
	})
}

func TestParseWhile(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given a while with a statement body, builds a while node", source: "while (a) print 1;", want: "(while a (print 1))"},
		{name: "given a comparison as condition, keeps the whole expression", source: "while (a < 3) print a;", want: "(while (< a 3) (print a))"},
		{name: "given a logical condition, keeps the whole expression", source: "while (a and b) print 1;", want: "(while (and a b) (print 1))"},
		{name: "given a block body, keeps the block", source: "while (a) { print 1; a = 2; }", want: "(while a (block (print 1) (expr (= a 2))))"},
		{name: "given an empty block body, builds an empty block", source: "while (a) {}", want: "(while a (block))"},
		{name: "given a while in a while, nests the inner loop in the body", source: "while (a) while (b) print 1;", want: "(while a (while b (print 1)))"},
		{name: "given an if with else as body, keeps both branches", source: "while (a) if (b) print 1; else print 2;", want: "(while a (if b (print 1) (print 2)))"},
		{name: "given a while in an if branch, nests the loop in the branch", source: "if (a) while (b) print 1;", want: "(if a (while b (print 1)))"},
		{name: "given a statement after a while, keeps it outside the loop", source: "while (a) print 1; print 2;", want: "(while a (print 1)) (print 2)"},
		{name: "given a while over several lines, builds the same tree", source: "while (a)\n  print 1;", want: "(while a (print 1))"},
	})
}

func TestParseWhileErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given no opening parenthesis, reports it at the condition", source: "while a) print 1;", want: "1:7 Error at 'a': Expect '(' after 'while'."},
		{name: "given no closing parenthesis, reports it at the next token", source: "while (a print 1;", want: "1:10 Error at 'print': Expect ')' after while condition."},
		{name: "given an empty condition, reports expected expression at the parenthesis", source: "while () print 1;", want: "1:8 Error at ')': Expect expression."},
		{name: "given no body, reports expected expression at end", source: "while (a)", want: "1:10 Error at end: Expect expression."},
		{name: "given a declaration as body, reports it because only statements are allowed", source: "while (a) var b = 1;", want: "1:11 Error at 'var': Expect expression."},
	})
}

func TestParseFor(t *testing.T) {
	assertPrograms(t, []parseCase{
		{
			name:   "given all three clauses, builds a block with the initializer and a while whose body ends with the increment",
			source: "for (var i = 0; i < 3; i = i + 1) print i;",
			want:   "(block (var i 0) (while (< i 3) (block (print i) (expr (= i (+ i 1))))))",
		},
		{
			name:   "given an expression as initializer, wraps it in an expression statement",
			source: "for (i = 0; i < 3; i = i + 1) print i;",
			want:   "(block (expr (= i 0)) (while (< i 3) (block (print i) (expr (= i (+ i 1))))))",
		},
		{
			name:   "given no initializer, builds the while without the outer block",
			source: "for (; i < 3; i = i + 1) print i;",
			want:   "(while (< i 3) (block (print i) (expr (= i (+ i 1)))))",
		},
		{
			name:   "given no condition, loops on true",
			source: "for (var i = 0; ; i = i + 1) print i;",
			want:   "(block (var i 0) (while true (block (print i) (expr (= i (+ i 1))))))",
		},
		{
			name:   "given no increment, leaves the body unwrapped",
			source: "for (var i = 0; i < 3;) print i;",
			want:   "(block (var i 0) (while (< i 3) (print i)))",
		},
		{name: "given every clause omitted, builds an endless while on true", source: "for (;;) print 1;", want: "(while true (print 1))"},
		{
			name:   "given a block body, nests the whole block before the increment",
			source: "for (var i = 0; i < 2; i = i + 1) { print i; }",
			want:   "(block (var i 0) (while (< i 2) (block (block (print i)) (expr (= i (+ i 1))))))",
		},
		{
			name:   "given the book's fibonacci loop, builds the book's desugared form",
			source: "for (var b = 1; a < 10000; b = temp + b) { print a; temp = a; a = b; }",
			want:   "(block (var b 1) (while (< a 10000) (block (block (print a) (expr (= temp a)) (expr (= a b))) (expr (= b (+ temp b))))))",
		},
		{name: "given a for in a for, nests the inner loop in the body", source: "for (;;) for (;;) print 1;", want: "(while true (while true (print 1)))"},
		{name: "given a statement after a for, keeps it outside the loop", source: "for (;;) print 1; print 2;", want: "(while true (print 1)) (print 2)"},
		{
			name:   "given an if as body, keeps it as the loop body",
			source: "for (;;) if (a) print 1;",
			want:   "(while true (if a (print 1)))",
		},
	})
}

func TestParseForErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given no opening parenthesis, reports it at the next token", source: "for x;", want: "1:5 Error at 'x': Expect '(' after 'for'."},
		{name: "given an empty parenthesis pair, reports expected expression at the closing one", source: "for ()", want: "1:6 Error at ')': Expect expression."},
		{name: "given an initializer declaration without semicolon, reports it at the next token", source: "for (var i = 0 1", want: "1:16 Error at '1': Expect ';' after variable declaration."},
		{name: "given an initializer expression without semicolon, reports it at the next token", source: "for (i = 0 1", want: "1:12 Error at '1': Expect ';' after expression."},
		{name: "given a broken condition, reports the error of the expression", source: "for (; +", want: "1:8 Error at '+': Expect expression."},
		{name: "given a broken increment, reports the error of the expression", source: "for (;; +", want: "1:9 Error at '+': Expect expression."},
		{name: "given a condition without semicolon, reports it at the next token", source: "for (; i < 3 4", want: "1:14 Error at '4': Expect ';' after loop condition."},
		{name: "given clauses without a closing parenthesis, reports it at the next token", source: "for (;; i = 1 2", want: "1:15 Error at '2': Expect ')' after for clauses."},
		{name: "given no body, reports expected expression at end", source: "for (;;)", want: "1:9 Error at end: Expect expression."},
		{name: "given a declaration as body, reports it because only statements are allowed", source: "for (;;) var a = 1;", want: "1:10 Error at 'var': Expect expression."},
	})
}

func TestParseCall(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a call without arguments, builds a call with only the callee", source: "f()", want: "(call f)"},
		{name: "given one argument, builds a call with it", source: "f(1)", want: "(call f 1)"},
		{name: "given several arguments, keeps them in source order", source: "f(1, 2, 3)", want: "(call f 1 2 3)"},
		{name: "given a compound argument, parses it as a full expression", source: "f(1 + 2 * 3)", want: "(call f (+ 1 (* 2 3)))"},
		{name: "given an assignment as argument, parses it as an argument", source: "f(a = 1)", want: "(call f (= a 1))"},
		{name: "given a call as argument, nests it", source: "f(g(1))", want: "(call f (call g 1))"},
		{name: "given two call suffixes, makes the first call the callee of the second", source: "f(1)(2)", want: "(call (call f 1) 2)"},
		{name: "given three call suffixes, nests to the left", source: "f(1)(2)(3)", want: "(call (call (call f 1) 2) 3)"},
		{name: "given a call with no arguments after a call, nests it", source: "f()()", want: "(call (call f))"},
		{name: "given a grouping as callee, keeps the grouping", source: "(f)(1)", want: "(call (group f) 1)"},
		{name: "given a literal as callee, parses it (the interpreter rejects it later)", source: `"text"(1)`, want: "(call text 1)"},
		{name: "given a call after unary minus, applies the minus to the call result", source: "-f(1)", want: "(- (call f 1))"},
		{name: "given a call in a product, binds tighter than the operator", source: "f(1) * g(2)", want: "(* (call f 1) (call g 2))"},
		{name: "given a call on the right of and, parses it as an operand", source: "a and f(1)", want: "(and a (call f 1))"},
		{name: "given a call on the right of an assignment, assigns the call result", source: "a = f(1)", want: "(= a (call f 1))"},
	})
}

func TestParseCallStatements(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given a call as expression statement, wraps it", source: "f(1);", want: "(expr (call f 1))"},
		{name: "given a call in print, prints its value", source: "print f(1);", want: "(print (call f 1))"},
		{name: "given a call as variable initializer, keeps it", source: "var a = f();", want: "(var a (call f))"},
		{name: "given a call as if condition, keeps it", source: "if (f()) print 1;", want: "(if (call f) (print 1))"},
	})
}

func TestParseCallKeepsTheClosingParenthesis(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		wantLine   int
		wantColumn int
	}{
		{name: "given a call on one line, keeps the column of the closing parenthesis", source: "f(1, 2);", wantLine: 1, wantColumn: 7},
		{name: "given a call over several lines, keeps the line of the closing parenthesis", source: "f(\n1\n);", wantLine: 3, wantColumn: 1},
		{name: "given a chained call, keeps the parenthesis of the outer call", source: "f(1)(2);", wantLine: 1, wantColumn: 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call, ok := parseExpression(t, strings.TrimSuffix(tt.source, ";")).(*ast.Call)
			if !ok {
				t.Fatalf("Parse(%q) is not an *ast.Call", tt.source)
			}
			if call.Paren.Type != token.RightParen || call.Paren.Line != tt.wantLine || call.Paren.Column != tt.wantColumn {
				t.Errorf("Paren = %v at %d:%d, want ')' at %d:%d", call.Paren.Type, call.Paren.Line, call.Paren.Column, tt.wantLine, tt.wantColumn)
			}
		})
	}
}

func TestParseCallErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given an unclosed argument list at end, reports the missing parenthesis at end", source: "f(1", want: "1:4 Error at end: Expect ')' after arguments."},
		{name: "given two arguments without a comma, reports the missing parenthesis at the second", source: "f(1 2)", want: "1:5 Error at '2': Expect ')' after arguments."},
		{name: "given a trailing comma, reports the closing parenthesis as a missing expression", source: "f(1,)", want: "1:5 Error at ')': Expect expression."},
		{name: "given a leading comma, reports the comma as a missing expression", source: "f(,)", want: "1:3 Error at ',': Expect expression."},
		{name: "given an opening parenthesis at end, reports a missing expression at end", source: "f(", want: "1:3 Error at end: Expect expression."},
		{name: "given a broken argument, reports the error of the expression", source: "f(1 +)", want: "1:6 Error at ')': Expect expression."},
		{name: "given a call as assignment target, rejects it", source: "f(a, b) = 1;", want: "1:9 Error at '=': Invalid assignment target."},
	})
}

func callWithArguments(count int) string {
	return "f(" + strings.TrimSuffix(strings.Repeat("1, ", count), ", ") + ")"
}

func TestParseCallArgumentLimit(t *testing.T) {
	assertErrors(t, []parseCase{
		{
			name:   "given 256 arguments, reports the 256th",
			source: callWithArguments(256) + ";",
			want:   "1:768 Error at '1': Can't have more than 255 arguments.",
		},
		{
			name:   "given 257 arguments, reports every argument over the limit",
			source: callWithArguments(257) + ";",
			want:   "1:768 Error at '1': Can't have more than 255 arguments.\n1:771 Error at '1': Can't have more than 255 arguments.",
		},
		{
			name:   "given too many arguments and a later mistake, reports both",
			source: callWithArguments(256) + ";\nprint;",
			want:   "1:768 Error at '1': Can't have more than 255 arguments.\n2:6 Error at ';': Expect expression.",
		},
	})
}

func TestParseCallAtTheArgumentLimit(t *testing.T) {
	statements, err := parseSource(t, callWithArguments(255)+";")
	if err != nil {
		t.Fatalf("Parse with 255 arguments error: %v", err)
	}
	call := statements[0].(*ast.ExpressionStmt).Expression.(*ast.Call)
	if got := len(call.Arguments); got != 255 {
		t.Errorf("len(Arguments) = %d, want 255", got)
	}
}

func TestParseFunction(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given no parameters and an empty body, builds an empty function", source: "fun f() {}", want: "(fun f ())"},
		{name: "given one parameter, keeps its name", source: "fun f(a) {}", want: "(fun f (a))"},
		{name: "given several parameters, keeps them in source order", source: "fun add(a, b, c) {}", want: "(fun add (a b c))"},
		{name: "given a body, keeps its statements as the body", source: "fun f() { print 1; print 2; }", want: "(fun f () (print 1) (print 2))"},
		{name: "given a body with a variable and an expression, keeps both", source: "fun f(a) { var b = a; b = 2; }", want: "(fun f (a) (var b a) (expr (= b 2)))"},
		{name: "given a function inside a function, nests it in the body", source: "fun outer() { fun inner() {} }", want: "(fun outer () (fun inner ()))"},
		{name: "given a function inside a block, nests it in the block", source: "{ fun f() {} }", want: "(block (fun f ()))"},
		{name: "given a statement after the function, keeps it outside the body", source: "fun f() {} print 1;", want: "(fun f ()) (print 1)"},
		{name: "given two functions, keeps both in order", source: "fun f() {} fun g() {}", want: "(fun f ()) (fun g ())"},
		{name: "given a call in the body, parses it as an expression", source: "fun f(a) { print a; } f(1);", want: "(fun f (a) (print a)) (expr (call f 1))"},
		{name: "given a loop in the body, keeps it", source: "fun f() { while (true) print 1; }", want: "(fun f () (while true (print 1)))"},
	})
}

func TestParseFunctionErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given no name at end, reports the missing name at end", source: "fun", want: "1:4 Error at end: Expect function name."},
		{name: "given a number as name, reports it", source: "fun 1() {}", want: "1:5 Error at '1': Expect function name."},
		{name: "given no opening parenthesis, reports the next token", source: "fun f {}", want: "1:7 Error at '{': Expect '(' after function name."},
		{name: "given a parameter list that ends the source, reports a missing parameter name at end", source: "fun f(", want: "1:7 Error at end: Expect parameter name."},
		{name: "given a number as parameter, reports it", source: "fun f(1) {}", want: "1:7 Error at '1': Expect parameter name."},
		{name: "given a trailing comma, reports the closing parenthesis as a missing parameter name", source: "fun f(a,) {}", want: "1:9 Error at ')': Expect parameter name."},
		{name: "given two parameters without a comma, reports the second", source: "fun f(a b) {}", want: "1:9 Error at 'b': Expect ')' after parameters."},
		{name: "given no body at end, reports the missing brace at end", source: "fun f()", want: "1:8 Error at end: Expect '{' before function body."},
		{name: "given a statement instead of a body, reports the statement", source: "fun f() print 1;", want: "1:9 Error at 'print': Expect '{' before function body."},
		{name: "given an unclosed body, reports the missing brace at end", source: "fun f() { print 1;", want: "1:19 Error at end: Expect '}' after block."},
		{name: "given a mistake inside the body, reports it and still closes the function", source: "fun f() { print; }", want: "1:16 Error at ';': Expect expression."},
		{name: "given a function as the body of an if, rejects it because only statements are allowed", source: "if (a) fun f() {}", want: "1:8 Error at 'fun': Expect expression."},
	})
}

func functionWithParameters(count int) string {
	return "fun f(" + strings.TrimSuffix(strings.Repeat("a, ", count), ", ") + ") {}"
}

func TestParseFunctionParameterLimit(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given 256 parameters, reports the 256th", source: functionWithParameters(256), want: "1:772 Error at 'a': Can't have more than 255 parameters."},
		{
			name:   "given 257 parameters, reports every parameter over the limit",
			source: functionWithParameters(257),
			want:   "1:772 Error at 'a': Can't have more than 255 parameters.\n1:775 Error at 'a': Can't have more than 255 parameters.",
		},
		{
			name:   "given too many parameters and a later mistake, reports both",
			source: functionWithParameters(256) + "\nprint;",
			want:   "1:772 Error at 'a': Can't have more than 255 parameters.\n2:6 Error at ';': Expect expression.",
		},
	})
}

func TestParseFunctionAtTheParameterLimit(t *testing.T) {
	statements, err := parseSource(t, functionWithParameters(255))
	if err != nil {
		t.Fatalf("Parse with 255 parameters error: %v", err)
	}
	function := statements[0].(*ast.FunctionStmt)
	if got := len(function.Params); got != 255 {
		t.Errorf("len(Params) = %d, want 255", got)
	}
}

func TestParseReturn(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given no value, builds a return without an operand", source: "return;", want: "(return)"},
		{name: "given a value, builds a return with it", source: "return 1;", want: "(return 1)"},
		{name: "given nil as value, keeps the nil (it is not the same as no value)", source: "return nil;", want: "(return nil)"},
		{name: "given a compound value, parses a full expression", source: "return a + b * 2;", want: "(return (+ a (* b 2)))"},
		{name: "given a call as value, keeps the call", source: "return f(1);", want: "(return (call f 1))"},
		{name: "given an assignment as value, keeps it", source: "return a = 1;", want: "(return (= a 1))"},
		{name: "given a return in a function body, nests it", source: "fun f() { return 1; }", want: "(fun f () (return 1))"},
		{name: "given a return after other statements, keeps the order", source: "fun f() { print 1; return; }", want: "(fun f () (print 1) (return))"},
		{name: "given a return as the branch of an if, accepts it as a statement", source: "if (a) return 1;", want: "(if a (return 1))"},
		{name: "given a return as a loop body, accepts it as a statement", source: "while (a) return;", want: "(while a (return))"},
		{name: "given a statement after a return, keeps it as a separate statement", source: "return 1; print 2;", want: "(return 1) (print 2)"},
	})
}

func TestParseReturnErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a value without semicolon at end, reports it at end", source: "return 1", want: "1:9 Error at end: Expect ';' after return value."},
		{name: "given two values, reports the second as a missing semicolon", source: "return 1 2;", want: "1:10 Error at '2': Expect ';' after return value."},
		{name: "given nothing after return at end, reports a missing expression at end", source: "return", want: "1:7 Error at end: Expect expression."},
		{name: "given a broken value, reports the error of the expression", source: "return +;", want: "1:8 Error at '+': Expect expression."},
	})
}

func TestParseClass(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given an empty class, builds a class without methods", source: "class A {}", want: "(class A)"},
		{name: "given one method, keeps it", source: "class A { f() {} }", want: "(class A (fun f ()))"},
		{name: "given a method with parameters and a body, keeps both", source: "class A { f(a, b) { print a; } }", want: "(class A (fun f (a b) (print a)))"},
		{name: "given several methods, keeps them in source order", source: "class A { f() {} g() {} h() {} }", want: "(class A (fun f ()) (fun g ()) (fun h ()))"},
		{name: "given a class in a block, nests it in the block", source: "{ class A {} }", want: "(block (class A))"},
		{name: "given a statement after the class, keeps it outside the class", source: "class A {} print 1;", want: "(class A) (print 1)"},
		{name: "given two classes, keeps both in order", source: "class A {} class B {}", want: "(class A) (class B)"},
		{name: "given a function inside a method, nests it in the method body", source: "class A { f() { fun g() {} } }", want: "(class A (fun f () (fun g ())))"},
		{name: "given a class inside a method, nests it in the method body", source: "class A { f() { class B {} } }", want: "(class A (fun f () (class B)))"},
		{name: "given a method named like a method of another class, keeps each with its own class", source: "class A { f() {} } class B { f() {} }", want: "(class A (fun f ())) (class B (fun f ()))"},
	})
}

func TestParseClassErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given no name at end, reports the missing name at end", source: "class", want: "1:6 Error at end: Expect class name."},
		{name: "given a number as name, reports it", source: "class 1 {}", want: "1:7 Error at '1': Expect class name."},
		{name: "given no body at end, reports the missing brace at end", source: "class A", want: "1:8 Error at end: Expect '{' before class body."},
		{name: "given a method instead of a body, reports the method name", source: "class A f() {}", want: "1:9 Error at 'f': Expect '{' before class body."},
		{name: "given an unclosed body, reports the missing class brace and not a missing method name", source: "class A {", want: "1:10 Error at end: Expect '}' after class body."},
		{name: "given an unclosed body after a method, reports the missing brace at end", source: "class A { f() {} ", want: "1:18 Error at end: Expect '}' after class body."},
		{name: "given the fun keyword before a method, reports it as a missing method name", source: "class A { fun f() {} }", want: "1:11 Error at 'fun': Expect method name."},
		{name: "given a number as method name, reports it", source: "class A { 1() {} }", want: "1:11 Error at '1': Expect method name."},
		{name: "given a method without parameter list, reports the next token", source: "class A { f }", want: "1:13 Error at '}': Expect '(' after method name."},
		{name: "given a bad parameter, reports it", source: "class A { f(1) {} }", want: "1:13 Error at '1': Expect parameter name."},
		{name: "given a method without body, reports the next token", source: "class A { f() }", want: "1:15 Error at '}': Expect '{' before method body."},
		{name: "given an unclosed method body, reports the missing brace at end", source: "class A { f() {", want: "1:16 Error at end: Expect '}' after block."},
		{name: "given a class as the body of an if, rejects it because only statements are allowed", source: "if (a) class A {}", want: "1:8 Error at 'class': Expect expression."},
	})
}

func TestParseReportsTheErrorBeforeAClassAndTheOneInsideIt(t *testing.T) {
	assertErrors(t, []parseCase{
		{
			name:   "given a mistake before a class and another inside it, reports both",
			source: "print;\nclass A { 1() {} }",
			want:   "1:6 Error at ';': Expect expression.\n2:11 Error at '1': Expect method name.",
		},
	})
}

func TestParseReportsTheClosingBraceOfAClassWithAStatementInIt(t *testing.T) {
	assertErrors(t, []parseCase{
		{
			name:   "given a statement in the class body, reports the missing method name and the stray brace",
			source: "class A { print 1; }",
			want:   "1:11 Error at 'print': Expect method name.\n1:20 Error at '}': Expect expression.",
		},
	})
}

func TestParseGet(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a property, builds a get of the object", source: "a.b", want: "(get a b)"},
		{name: "given two dots, nests the first get as the object of the second", source: "a.b.c", want: "(get (get a b) c)"},
		{name: "given three dots, keeps nesting to the left", source: "a.b.c.d", want: "(get (get (get a b) c) d)"},
		{name: "given a call on a property, makes the get the callee", source: "a.b()", want: "(call (get a b))"},
		{name: "given arguments to a method call, keeps them after the callee", source: "a.b(1, 2)", want: "(call (get a b) 1 2)"},
		{name: "given a property of a call result, makes the call the object", source: "a().b", want: "(get (call a) b)"},
		{name: "given a property of a method call, nests the call inside the get", source: "a.b(1).c", want: "(get (call (get a b) 1) c)"},
		{name: "given a call after two properties, calls the last one", source: "a.b.c()", want: "(call (get (get a b) c))"},
		{name: "given a property of a grouping, keeps the grouping as the object", source: "(a).b", want: "(get (group a) b)"},
		{name: "given a property of nil, parses it (it fails when it runs)", source: "nil.b", want: "(get nil b)"},
		{name: "given a minus before a property, applies the minus to the whole get", source: "-a.b", want: "(- (get a b))"},
		{name: "given a not before a property, applies the not to the whole get", source: "!a.b", want: "(! (get a b))"},
		{name: "given gets as operands, groups each get before the operator", source: "a.b + c.d * 2", want: "(+ (get a b) (* (get c d) 2))"},
		{name: "given a comparison of a property, keeps the get as an operand", source: "a.b == c", want: "(== (get a b) c)"},
	})
}

func TestParseGetErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a dot at the end, reports the missing name at end", source: "a.", want: "1:3 Error at end: Expect property name after '.'."},
		{name: "given a dot and a semicolon, reports the semicolon", source: "a.;", want: "1:3 Error at ';': Expect property name after '.'."},
		{name: "given a number after the dot, reports it", source: "a.1;", want: "1:3 Error at '1': Expect property name after '.'."},
		{name: "given two dots in a row, reports the second", source: "a..b;", want: "1:3 Error at '.': Expect property name after '.'."},
		{name: "given a parenthesis after the dot, reports it", source: "a.(b);", want: "1:3 Error at '(': Expect property name after '.'."},
		{name: "given a keyword after the dot, reports it because a property name is an identifier", source: "a.nil;", want: "1:3 Error at 'nil': Expect property name after '.'."},
	})
}

func TestParseSet(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given a property, an equals sign and a value, builds a set", source: "a.b = 1", want: "(set a b 1)"},
		{name: "given a variable as value, sets a variable read", source: "a.b = c", want: "(set a b c)"},
		{name: "given an expression as value, sets the whole expression", source: "a.b = 1 + 2", want: "(set a b (+ 1 2))"},
		{name: "given two dots, keeps the first get as the object", source: "a.b.c = 1", want: "(set (get a b) c 1)"},
		{name: "given a call as the object, keeps the call", source: "f().x = 1", want: "(set (call f) x 1)"},
		{name: "given a method call as the object, keeps it", source: "a.b(1).c = 2", want: "(set (call (get a b) 1) c 2)"},
		{name: "given a chain of sets, nests to the right", source: "a.b = c.d = 1", want: "(set a b (set c d 1))"},
		{name: "given a variable assignment as value, nests it", source: "a.b = c = 1", want: "(set a b (= c 1))"},
		{name: "given a set as the value of a variable assignment, nests it", source: "a = b.c = 1", want: "(= a (set b c 1))"},
		{name: "given a set inside parentheses, keeps the group", source: "(a.b = 1)", want: "(group (set a b 1))"},
		{name: "given a double equals sign after a property, builds an equality and not a set", source: "a.b == c", want: "(== (get a b) c)"},
	})
}

func TestParseSetErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a method call as target, reports invalid target at the equals sign", source: "a.b() = 1;", want: "1:7 Error at '=': Invalid assignment target."},
		{name: "given a parenthesised property as target, reports invalid target", source: "(a.b) = 1;", want: "1:7 Error at '=': Invalid assignment target."},
		{name: "given a sum with a property as target, reports invalid target", source: "a.b + 1 = 2;", want: "1:9 Error at '=': Invalid assignment target."},
		{name: "given a negated property as target, reports invalid target", source: "-a.b = 1;", want: "1:6 Error at '=': Invalid assignment target."},
		{name: "given a set without a value, reports expected expression at the semicolon", source: "a.b = ;", want: "1:7 Error at ';': Expect expression."},
		{name: "given a chain with a missing value, reports the missing value", source: "a.b = c.d = ;", want: "1:13 Error at ';': Expect expression."},
	})
}

func TestParseThis(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given this alone, builds a this", source: "this", want: "this"},
		{name: "given a property of this, makes this the object", source: "this.x", want: "(get this x)"},
		{name: "given a property set on this, makes this the object", source: "this.x = 1", want: "(set this x 1)"},
		{name: "given a method call on this, makes the get the callee", source: "this.f(1)", want: "(call (get this f) 1)"},
		{name: "given this called like a function, builds a call of this", source: "this()", want: "(call this)"},
		{name: "given this in a grouping, keeps the group", source: "(this)", want: "(group this)"},
		{name: "given this as an operand, groups it like any primary", source: "this.a + this.b", want: "(+ (get this a) (get this b))"},
		{name: "given a minus before this, applies it to this", source: "-this", want: "(- this)"},
	})
}

func TestParseThisErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given an assignment to this, reports invalid target at the equals sign", source: "this = 1;", want: "1:6 Error at '=': Invalid assignment target."},
		{name: "given a dot after this and no name, reports the missing property name", source: "this.;", want: "1:6 Error at ';': Expect property name after '.'."},
	})
}

func TestParseThisInAMethod(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given a print of this, builds a print statement", source: "print this;", want: "(print this)"},
		{name: "given a method that returns this, keeps it in the method body", source: "class A { me() { return this; } }", want: "(class A (fun me () (return this)))"},
		{name: "given a method that sets a field of this, keeps the set", source: "class A { f(v) { this.x = v; } }", want: "(class A (fun f (v) (expr (set this x v))))"},
	})
}

func TestParseSubclass(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given a superclass and an empty body, builds a class with that superclass", source: "class A < B {}", want: "(class A < B)"},
		{name: "given a superclass and a method, keeps the method after the superclass", source: "class A < B { f() {} }", want: "(class A < B (fun f ()))"},
		{name: "given a superclass and several methods, keeps them in source order", source: "class A < B { f() {} g() {} }", want: "(class A < B (fun f ()) (fun g ()))"},
		{name: "given no spaces around the less-than sign, reads the same class", source: "class A<B{}", want: "(class A < B)"},
		{name: "given a chain of classes, gives each its own superclass", source: "class B < A {} class C < B {}", want: "(class B < A) (class C < B)"},
		{name: "given a class and a subclass of it, keeps the first without a superclass", source: "class A {} class B < A {}", want: "(class A) (class B < A)"},
		{name: "given a subclass in a block, nests it in the block", source: "{ class A < B {} }", want: "(block (class A < B))"},
		{name: "given a subclass in a method, nests it in the method body", source: "class A { f() { class B < C {} } }", want: "(class A (fun f () (class B < C)))"},
		{name: "given a class that names itself, accepts it because the resolver decides", source: "class A < A {}", want: "(class A < A)"},
	})
}

func TestParseSubclassErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given nothing after the less-than sign, reports the missing name at end", source: "class A <", want: "1:10 Error at end: Expect superclass name."},
		{name: "given a number as superclass, reports it", source: "class A < 1 {}", want: "1:11 Error at '1': Expect superclass name."},
		{name: "given the body right after the less-than sign, reports the brace as the missing name", source: "class A < {}", want: "1:11 Error at '{': Expect superclass name."},
		{name: "given a keyword as superclass, reports it", source: "class A < this {}", want: "1:11 Error at 'this': Expect superclass name."},
		{name: "given no body after the superclass, reports the missing brace at end", source: "class A < B", want: "1:12 Error at end: Expect '{' before class body."},
		{name: "given a property as superclass, reports the dot as a missing class body", source: "class A < B.C {}", want: "1:12 Error at '.': Expect '{' before class body."},
		{name: "given two superclasses, reports the second less-than sign as a missing class body", source: "class A < B < C {}", want: "1:13 Error at '<': Expect '{' before class body."},
		{name: "given an unclosed body after the superclass, reports the missing brace at end", source: "class A < B {", want: "1:14 Error at end: Expect '}' after class body."},
	})
}

func TestParseSuper(t *testing.T) {
	assertTrees(t, []parseCase{
		{name: "given super and a method name, builds a super", source: "super.cook", want: "(super cook)"},
		{name: "given a call of a super method, makes the super the callee", source: "super.cook()", want: "(call (super cook))"},
		{name: "given arguments, keeps them in the call", source: "super.cook(1, 2)", want: "(call (super cook) 1 2)"},
		{name: "given a property of a super method, makes the super the object", source: "super.a.b", want: "(get (super a) b)"},
		{name: "given a property of a call result, nests the call in the get", source: "super.cook().x", want: "(get (call (super cook)) x)"},
		{name: "given a super call as an argument, nests it in the outer call", source: "super.f(super.g())", want: "(call (super f) (call (super g)))"},
		{name: "given supers as operands, groups each like any primary", source: "super.a + super.b", want: "(+ (super a) (super b))"},
		{name: "given a minus before super, applies it to the super", source: "-super.f", want: "(- (super f))"},
		{name: "given super in a grouping, keeps the group", source: "(super.f)", want: "(group (super f))"},
	})
}

func TestParseSuperInStatements(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given a super stored in a variable, keeps it as the initializer", source: "var m = super.cook;", want: "(var m (super cook))"},
		{name: "given a print of a super call, builds a print statement", source: "print super.f();", want: "(print (call (super f)))"},
		{name: "given a super call in a subclass method, keeps it in the body", source: "class A < B { cook() { super.cook(); } }", want: "(class A < B (fun cook () (expr (call (super cook)))))"},
		{name: "given a return of a super call, keeps it in the return", source: "class A < B { cook() { return super.cook(); } }", want: "(class A < B (fun cook () (return (call (super cook)))))"},
		{name: "given a super in a class without superclass, accepts it because the resolver decides", source: "class A { f() { super.f(); } }", want: "(class A (fun f () (expr (call (super f)))))"},
		{name: "given a super at top level, accepts it because the resolver decides", source: "super.f();", want: "(expr (call (super f)))"},
	})
}

func TestParseSuperErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a bare super at end, reports the missing dot at end", source: "super", want: "1:6 Error at end: Expect '.' after 'super'."},
		{name: "given a bare super in an expression statement, reports the semicolon", source: "super;", want: "1:6 Error at ';': Expect '.' after 'super'."},
		{name: "given a print of a bare super, reports the semicolon", source: "print super;", want: "1:12 Error at ';': Expect '.' after 'super'."},
		{name: "given an assignment to super, reports the equals sign as the missing dot", source: "super = 1;", want: "1:7 Error at '=': Expect '.' after 'super'."},
		{name: "given a dot and no name, reports the semicolon", source: "super.;", want: "1:7 Error at ';': Expect superclass method name."},
		{name: "given a number as method name, reports it", source: "super.1;", want: "1:7 Error at '1': Expect superclass method name."},
		{name: "given two dots, reports the second one", source: "super..f;", want: "1:7 Error at '.': Expect superclass method name."},
		{name: "given an assignment to a super method, reports invalid target at the equals sign", source: "super.f = 1;", want: "1:9 Error at '=': Invalid assignment target."},
	})
}

func TestParseLambda(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given fun and parentheses at the start of a statement, parses an expression statement", source: "fun () {};", want: "(expr (lambda ()))"},
		{name: "given parameters, keeps their names in source order", source: "fun (a, b) {};", want: "(expr (lambda (a b)))"},
		{name: "given a body, keeps its statements", source: "fun (a) { print a; return a; };", want: "(expr (lambda (a) (print a) (return a)))"},
		{name: "given a lambda as an initializer, stores it in the variable", source: "var f = fun (x) { return x; };", want: "(var f (lambda (x) (return x)))"},
		{name: "given a lambda as an assignment value, assigns it", source: "f = fun () {};", want: "(expr (= f (lambda ())))"},
		{name: "given a lambda as an argument, passes it with the other arguments", source: "apply(fun (x) { print x; }, 1);", want: "(expr (call apply (lambda (x) (print x)) 1))"},
		{name: "given a lambda called at once, makes the lambda the callee", source: "fun (x) { return x; }(3);", want: "(expr (call (lambda (x) (return x)) 3))"},
		{name: "given a lambda returned from a lambda, nests it in the body", source: "fun () { return fun () {}; };", want: "(expr (lambda () (return (lambda ()))))"},
		{name: "given a lambda in an operand of or, parses it as an expression", source: "a or fun () {};", want: "(expr (or a (lambda ())))"},
		{name: "given a lambda in a print statement, prints it", source: "print fun () {};", want: "(print (lambda ()))"},
		{name: "given a named function, still declares it", source: "fun f() {}", want: "(fun f ())"},
		{name: "given a named function then a lambda, keeps both", source: "fun f() {} var g = fun () {};", want: "(fun f ()) (var g (lambda ()))"},
		{name: "given a lambda in a method, nests it in the method body", source: "class A { m() { return fun () {}; } }", want: "(class A (fun m () (return (lambda ()))))"},
	})
}

func TestParseLambdaErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given a parameter list that ends the source, reports a missing parameter name at end", source: "fun (", want: "1:6 Error at end: Expect parameter name."},
		{name: "given a number as parameter, reports it", source: "var f = fun (1) {};", want: "1:14 Error at '1': Expect parameter name."},
		{name: "given two parameters without a comma, reports the second", source: "var f = fun (a b) {};", want: "1:16 Error at 'b': Expect ')' after parameters."},
		{name: "given a statement instead of a body, reports the statement", source: "fun () print 1;", want: "1:8 Error at 'print': Expect '{' before function body."},
		{name: "given an unclosed body, reports the missing brace at end", source: "var f = fun () { print 1;", want: "1:26 Error at end: Expect '}' after block."},
		{name: "given a lambda statement without a semicolon, reports the missing semicolon at end", source: "fun () {}", want: "1:10 Error at end: Expect ';' after expression."},
		{name: "given fun and a name inside an expression, still reports the missing expression", source: "var f = fun g() {};", want: "1:9 Error at 'fun': Expect expression."},
		{name: "given a lambda in a position of a mistake, reports it and keeps parsing", source: "var f = fun () { print; }; print;", want: "1:23 Error at ';': Expect expression.\n1:33 Error at ';': Expect expression."},
	})
}

func TestParseLambdaParameterLimit(t *testing.T) {
	source := "var f = fun (" + strings.TrimSuffix(strings.Repeat("a, ", 256), ", ") + ") {};"
	assertErrors(t, []parseCase{
		{name: "given 256 parameters, reports the 256th", source: source, want: "1:779 Error at 'a': Can't have more than 255 parameters."},
	})
}

func TestParseListLiteral(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given empty brackets, builds an empty list", source: "[];", want: "(expr (list))"},
		{name: "given one element, keeps it", source: "[1];", want: "(expr (list 1))"},
		{name: "given several elements, keeps them in source order", source: "[1, 2, 3];", want: "(expr (list 1 2 3))"},
		{name: "given elements of different types, keeps them all", source: `[1, "a", nil, true];`, want: "(expr (list 1 a nil true))"},
		{name: "given a list inside a list, nests it", source: "[1, [2, 3]];", want: "(expr (list 1 (list 2 3)))"},
		{name: "given expressions as elements, parses each as a whole expression", source: "[1 + 2, f(3), -4];", want: "(expr (list (+ 1 2) (call f 3) (- 4)))"},
		{name: "given a list as an initializer, stores it", source: "var xs = [1];", want: "(var xs (list 1))"},
		{name: "given a list in a print statement, prints it", source: "print [1];", want: "(print (list 1))"},
		{name: "given a list as an argument, passes it", source: "f([1], 2);", want: "(expr (call f (list 1) 2))"},
		{name: "given a list in a return statement, returns it", source: "fun f() { return [1]; }", want: "(fun f () (return (list 1)))"},
		{name: "given a list assigned to a variable, assigns it", source: "xs = [1];", want: "(expr (= xs (list 1)))"},
		{name: "given a lambda as an element, keeps it", source: "[fun (x) { return x; }];", want: "(expr (list (lambda (x) (return x))))"},
	})
}

func TestParseIndex(t *testing.T) {
	assertPrograms(t, []parseCase{
		{name: "given a variable and a number, builds an index", source: "xs[0];", want: "(expr (index xs 0))"},
		{name: "given an expression as the subscript, parses all of it", source: "xs[1 + 1];", want: "(expr (index xs (+ 1 1)))"},
		{name: "given two subscripts, indexes the result of the first", source: "xs[0][1];", want: "(expr (index (index xs 0) 1))"},
		{name: "given an index of a call, indexes its result", source: "f()[0];", want: "(expr (index (call f) 0))"},
		{name: "given a call of an index, calls the element", source: "xs[0](1);", want: "(expr (call (index xs 0) 1))"},
		{name: "given an index of a property, indexes the property", source: "xs.items[0];", want: "(expr (index (get xs items) 0))"},
		{name: "given a property of an index, reads it from the element", source: "xs[0].name;", want: "(expr (get (index xs 0) name))"},
		{name: "given an index of a list literal, indexes the literal", source: "[1, 2][0];", want: "(expr (index (list 1 2) 0))"},
		{name: "given an index after a unary minus, binds the index first", source: "-xs[0];", want: "(expr (- (index xs 0)))"},
		{name: "given an index in a sum, binds the index tighter", source: "xs[0] + xs[1];", want: "(expr (+ (index xs 0) (index xs 1)))"},
		{name: "given a method call on an index, calls it on the element", source: "xs[0].map(f);", want: "(expr (call (get (index xs 0) map) f))"},
	})
}

func TestParseListErrors(t *testing.T) {
	assertErrors(t, []parseCase{
		{name: "given an opening bracket at the end, reports the missing element at end", source: "[", want: "1:2 Error at end: Expect expression."},
		{name: "given an unclosed list, reports the missing bracket at end", source: "[1, 2", want: "1:6 Error at end: Expect ']' after list elements."},
		{name: "given two elements without a comma, reports the second", source: "[1 2];", want: "1:4 Error at '2': Expect ']' after list elements."},
		{name: "given a trailing comma, reports the closing bracket as a missing element", source: "[1,];", want: "1:4 Error at ']': Expect expression."},
		{name: "given a comma alone, reports it", source: "[,];", want: "1:2 Error at ',': Expect expression."},
		{name: "given a closing bracket alone, reports it", source: "];", want: "1:1 Error at ']': Expect expression."},
		{name: "given an index without a subscript, reports the closing bracket", source: "xs[];", want: "1:4 Error at ']': Expect expression."},
		{name: "given an unclosed index, reports the next token", source: "xs[0;", want: "1:5 Error at ';': Expect ']' after index."},
		{name: "given an unclosed index at the end, reports the end", source: "xs[0", want: "1:5 Error at end: Expect ']' after index."},
	})
}

func TestParseIndexAssignmentIsRejected(t *testing.T) {
	const message = "Lists are immutable."
	assertErrors(t, []parseCase{
		{name: "given an assignment to an element, reports it at the equals sign", source: "xs[0] = 1;", want: "1:7 Error at '=': " + message},
		{name: "given an assignment to an element of an element, reports it at the equals sign", source: "xs[0][1] = 1;", want: "1:10 Error at '=': " + message},
		{name: "given an assignment to an element of a call result, reports it", source: "f()[0] = 1;", want: "1:8 Error at '=': " + message},
		{name: "given an assignment to an element of a property, reports it", source: "xs.a[0] = 1;", want: "1:9 Error at '=': " + message},
		{name: "given an assignment that is not to an element, keeps the old message", source: "1 = 2;", want: "1:3 Error at '=': Invalid assignment target."},
	})
}
