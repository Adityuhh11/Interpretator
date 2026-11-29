package eval_test

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/eval"
	"github.com/Adityuhh11/Interpretator/parser"
	"github.com/Adityuhh11/Interpretator/resolver"
	"github.com/Adityuhh11/Interpretator/scanner"
	"github.com/Adityuhh11/Interpretator/token"
)

// The Interpreter tests are sociable like the parser tests (D15): a source string
// goes through the real scanner and parser, then Interpret runs it. Stdout is a
// fake: an in-memory bytes.Buffer that records what the program printed.

// stubClock is a stub, a test double that gives the same canned answer every
// time: a clock that always reads at. It is what lets a test check clock() with
// an exact number (D42).
func stubClock(at time.Time) func() time.Time {
	return func() time.Time { return at }
}

// newInterpreter is the interpreter under test: output to stdout, clock stopped
// at the Unix epoch. Tests that care about the clock build their own.
func newInterpreter(stdout io.Writer) *eval.Interpreter {
	return eval.NewInterpreter(stdout, stubClock(time.Unix(0, 0)))
}

func parseProgram(t *testing.T, source string) []ast.Stmt {
	t.Helper()
	tokens, err := scanner.Scan(source)
	if err != nil {
		t.Fatalf("Scan(%q) failed: %v", source, err)
	}
	statements, err := parser.Parse(tokens)
	if err != nil {
		t.Fatalf("Parse(%q) failed: %v", source, err)
	}
	return statements
}

// resolveProgram runs the real resolver on statements and returns the depths the
// interpreter needs. A program the resolver rejects is a bad input for these
// tests: the cases about resolution errors live in the resolver tests.
func resolveProgram(t *testing.T, statements []ast.Stmt) map[ast.Expr]int {
	t.Helper()
	locals, err := resolver.Resolve(statements)
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	return locals
}

// interpret runs source on interpreter through the whole pipeline: scan, parse,
// resolve, interpret.
func interpret(t *testing.T, interpreter *eval.Interpreter, source string) error {
	t.Helper()
	statements := parseProgram(t, source)
	return interpreter.Interpret(statements, resolveProgram(t, statements))
}

// interpretSource runs source and returns what it printed and the error.
func interpretSource(t *testing.T, source string) (string, error) {
	t.Helper()
	var stdout bytes.Buffer
	err := interpret(t, newInterpreter(&stdout), source)
	return stdout.String(), err
}

// programCase is a program with the exact output it should print. wantError is
// empty when the program should succeed, else the exact runtime error text.
type programCase struct {
	name       string
	source     string
	wantOutput string
	wantError  string
}

func assertPrograms(t *testing.T, tests []programCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := interpretSource(t, tt.source)

			if output != tt.wantOutput {
				t.Errorf("Interpret(%q) printed %q, want %q", tt.source, output, tt.wantOutput)
			}
			gotError := ""
			if err != nil {
				gotError = err.Error()
			}
			if gotError != tt.wantError {
				t.Errorf("Interpret(%q) error = %q, want %q", tt.source, gotError, tt.wantError)
			}
		})
	}
}

// Exercise 8.4
func TestInterpretPrint(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a number, prints it on its own line", source: "print 1;", wantOutput: "1\n"},
		{name: "given a string, prints its text without quotes", source: `print "hi";`, wantOutput: "hi\n"},
		{name: "given true, prints true", source: "print true;", wantOutput: "true\n"},
		{name: "given nil, prints nil", source: "print nil;", wantOutput: "nil\n"},
		{name: "given an expression, prints its value", source: "print 1 + 2 * 3;", wantOutput: "7\n"},
		{name: "given a fraction, prints it without an exponent", source: "print 7 / 2;", wantOutput: "3.5\n"},
		{name: "given two prints, prints them in source order", source: "print 1; print 2;", wantOutput: "1\n2\n"},
	})
}

// Exercise 8.4
func TestInterpretStatementsWithoutOutput(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an empty program, prints nothing", source: "", wantOutput: ""},
		{name: "given an expression statement, evaluates it and prints nothing", source: "1 + 2;", wantOutput: ""},
		{name: "given an expression statement between prints, prints only the prints", source: "print 1; 2 + 3; print 4;", wantOutput: "1\n4\n"},
	})
}

// Exercise 8.4. A runtime error stops the program at that statement. What was
// printed before it stays printed, and nothing after it runs.
func TestInterpretRuntimeErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:      "given a failing print, prints nothing and reports the error",
			source:    `print -"a";`,
			wantError: "1:7 Runtime error at '-': Operand must be a number.",
		},
		{
			name:      "given a failing expression statement, reports the error",
			source:    `-"a";`,
			wantError: "1:1 Runtime error at '-': Operand must be a number.",
		},
		{
			name:       "given a failure in the middle, keeps the earlier output and skips the later statements",
			source:     `print 1; print -"a"; print 3;`,
			wantOutput: "1\n",
			wantError:  "1:16 Runtime error at '-': Operand must be a number.",
		},
	})
}

// Exercise 8.8
func TestInterpretVariables(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a variable with an initializer, reads that value", source: "var a = 1; print a;", wantOutput: "1\n"},
		{name: "given a variable without an initializer, reads nil", source: "var a; print a;", wantOutput: "nil\n"},
		{name: "given a string variable, reads the string", source: `var a = "hi"; print a;`, wantOutput: "hi\n"},
		{name: "given a variable used in an expression, uses its value", source: "var a = 1; print a + 2;", wantOutput: "3\n"},
		{name: "given an initializer that reads another variable, copies its value", source: "var a = 1; var b = a + 2; print b;", wantOutput: "3\n"},
		{name: "given a variable read in an expression statement, prints nothing", source: "var a = 1; a;", wantOutput: ""},
		{name: "given a redeclared variable, reads the latest value", source: "var a = 1; var a = 2; print a;", wantOutput: "2\n"},
		{name: "given a redeclaration that reads the old value, uses it", source: "var a = 1; var a = a + 1; print a;", wantOutput: "2\n"},
		{name: "given two variables, keeps them apart", source: "var a = 1; var b = 2; print a; print b;", wantOutput: "1\n2\n"},
	})
}

// Exercise 8.8
func TestInterpretVariableErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:      "given a read of a variable that was never declared, reports it at the name",
			source:    "print a;",
			wantError: "1:7 Runtime error at 'a': Undefined variable 'a'.",
		},
		{
			name:      "given an initializer that reads an undeclared variable, reports that variable",
			source:    "var a = b;",
			wantError: "1:9 Runtime error at 'b': Undefined variable 'b'.",
		},
		{
			name:      "given an initializer that fails, does not declare the variable",
			source:    `var a = -"x"; print a;`,
			wantError: "1:9 Runtime error at '-': Operand must be a number.",
		},
		{
			name:       "given a failing initializer after output, keeps the output",
			source:     `print 1; var a = -"x";`,
			wantOutput: "1\n",
			wantError:  "1:18 Runtime error at '-': Operand must be a number.",
		},
	})
}

// errDiskFull is what the stub writer fails with, so the test can recognise it.
var errDiskFull = errors.New("disk full")

// failingWriter is a stub: whatever is written, it answers with errDiskFull.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errDiskFull
}

// Exercise 8.4 (D31). A failed write is not the user's mistake, so it must not
// be a *RuntimeError, but the cause must stay reachable with errors.Is.
func TestInterpretReportsWriteFailure(t *testing.T) {
	statements := parseProgram(t, "print 1;")

	err := newInterpreter(failingWriter{}).Interpret(statements, resolveProgram(t, statements))

	if !errors.Is(err, errDiskFull) {
		t.Errorf("Interpret error = %v, want it to wrap errDiskFull", err)
	}
	var runtimeError *eval.RuntimeError
	if errors.As(err, &runtimeError) {
		t.Errorf("Interpret error = %v, want a write error, not a *eval.RuntimeError", err)
	}
}

// Exercise 8.4. A statement type the interpreter does not know is a bug in our
// code, never the user's program (ADR-005), so Interpret must fail loudly.
func TestInterpretPanicsOnNilStatement(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Interpret with a nil statement did not panic")
		}
	}()

	_ = newInterpreter(&bytes.Buffer{}).Interpret([]ast.Stmt{nil}, nil)
}

// Exercise 8.10
func TestInterpretAssignment(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an assignment, changes the variable", source: "var a = 1; a = 2; print a;", wantOutput: "2\n"},
		{name: "given an assignment used as a value, evaluates to the assigned value", source: "var a = 1; print a = 2;", wantOutput: "2\n"},
		{name: "given a chain of assignments, gives every variable the value", source: "var a; var b; a = b = 3; print a; print b;", wantOutput: "3\n3\n"},
		{name: "given an assignment that reads the old value, uses it", source: "var a = 1; a = a + 1; print a;", wantOutput: "2\n"},
		{name: "given an assignment of nil, makes the variable nil", source: "var a = 1; a = nil; print a;", wantOutput: "nil\n"},
		{name: "given an assignment to a variable declared without a value, fills it", source: "var a; a = 5; print a;", wantOutput: "5\n"},
		{name: "given an assignment that changes the type, allows it (dynamic typing)", source: `var a = 1; a = "text"; print a;`, wantOutput: "text\n"},
	})
}

// Exercise 8.10
func TestInterpretAssignmentErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:      "given an assignment to an undeclared variable, reports it at the name",
			source:    "a = 1;",
			wantError: "1:1 Runtime error at 'a': Undefined variable 'a'.",
		},
		{
			name:      "given an assignment to an undeclared variable, does not create it",
			source:    "a = 1; print a;",
			wantError: "1:1 Runtime error at 'a': Undefined variable 'a'.",
		},
		{
			name:      "given a value that fails, reports the failure and keeps the old value",
			source:    `var a = 1; a = -"x";`,
			wantError: "1:16 Runtime error at '-': Operand must be a number.",
		},
		{
			name:      "given an undeclared variable in a chain, reports the first name that fails",
			source:    "var a; a = b = 1;",
			wantError: "1:12 Runtime error at 'b': Undefined variable 'b'.",
		},
	})
}

// Exercise 8.13. The book's closing program: three levels of scope, each
// shadowing the names of the level around it.
const shadowingProgram = `
var a = "global a";
var b = "global b";
var c = "global c";
{
  var a = "outer a";
  var b = "outer b";
  {
    var a = "inner a";
    print a;
    print b;
    print c;
  }
  print a;
  print b;
  print c;
}
print a;
print b;
print c;
`

// Exercise 8.13
func TestInterpretBlocks(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an empty block, prints nothing", source: "{}", wantOutput: ""},
		{name: "given a print in a block, prints it", source: "{ print 1; }", wantOutput: "1\n"},
		{name: "given a block that reads an outer variable, sees its value", source: "var a = 1; { print a; }", wantOutput: "1\n"},
		{name: "given a block that assigns an outer variable, changes it for later code", source: "var a = 1; { a = 2; } print a;", wantOutput: "2\n"},
		{name: "given a block that declares a variable, reads it inside the block", source: "{ var a = 1; print a; }", wantOutput: "1\n"},
		{name: "given a shadowing declaration, the inner value wins inside and the outer one returns after", source: "var a = 1; { var a = 2; print a; } print a;", wantOutput: "2\n1\n"},
		{name: "given an assignment to a shadowing variable, changes only the inner one", source: "var a = 1; { var a = 2; a = 3; print a; } print a;", wantOutput: "3\n1\n"},
		{name: "given blocks in blocks, an inner block sees every outer scope", source: "var a = 1; { var b = 2; { var c = 3; print a + b + c; } }", wantOutput: "6\n"},
		{name: "given two blocks in a row, the second does not see the first one's variables", source: "{ var a = 1; } { var a = 2; print a; }", wantOutput: "2\n"},
		{
			name:       "given the book's shadowing program, prints each name from its own scope",
			source:     shadowingProgram,
			wantOutput: "inner a\nouter b\nglobal c\nouter a\nouter b\nglobal c\nglobal a\nglobal b\nglobal c\n",
		},
	})
}

// Exercise 8.13
func TestInterpretBlockErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:      "given a variable declared in a block, reading it after the block is an error",
			source:    "{ var a = 1; } print a;",
			wantError: "1:22 Runtime error at 'a': Undefined variable 'a'.",
		},
		{
			name:      "given an assignment to a name only an earlier block declared, reports it undefined",
			source:    "{ var a = 1; } a = 2;",
			wantError: "1:16 Runtime error at 'a': Undefined variable 'a'.",
		},
		{
			name:       "given a failure inside a block, keeps the output and skips the rest",
			source:     `{ print 1; print -"a"; print 3; } print 4;`,
			wantOutput: "1\n",
			wantError:  "1:18 Runtime error at '-': Operand must be a number.",
		},
	})
}

// The same Interpreter runs two programs. A failure (a runtime error, a stray
// return or a stack overflow) in the first must leave the interpreter as it was:
// the current scope back at the global one and the call depth back at zero.
// Otherwise the second program would see the failed program's inner variable or
// fail its own calls. Each case names the construct the failure happened in.
//
// Exercises 8.13, 9.8, 9.10, 10.10 and 10.14.
func TestInterpreterIsUnaffectedByAnEarlierFailure(t *testing.T) {
	tests := []struct {
		name       string
		failing    string
		second     string
		wantOutput string
	}{
		{
			name:       "given a failure inside a block, the next program reads the global variable",
			failing:    `var a = "global"; { var a = "local"; -nil; }`,
			second:     "print a;",
			wantOutput: "global\n",
		},
		{
			name:       "given a failure inside a while body, the next program reads the global variable",
			failing:    `var a = "global"; while (true) { var a = "local"; -nil; }`,
			second:     "print a;",
			wantOutput: "global\n",
		},
		{
			name:       "given a failure inside a for loop, the next program reads the global variable",
			failing:    `var i = "global"; for (var i = "local"; ; ) -nil;`,
			second:     "print i;",
			wantOutput: "global\n",
		},
		{
			name:       "given a failure inside a call, the next program reads the global variable",
			failing:    `var a = "global"; fun f() { var a = "local"; -nil; } f();`,
			second:     "print a;",
			wantOutput: "global\n",
		},
		{
			name:       "given a stack overflow, the next program can still make calls",
			failing:    "fun f() { f(); } f();",
			second:     `fun g() { print "ok"; } g();`,
			wantOutput: "ok\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout bytes.Buffer
			interpreter := newInterpreter(&stdout)

			failure := interpret(t, interpreter, tt.failing)
			err := interpret(t, interpreter, tt.second)

			if failure == nil {
				t.Fatalf("Interpret(%q) should fail", tt.failing)
			}
			if err != nil {
				t.Fatalf("the second program failed: %v", err)
			}
			if got := stdout.String(); got != tt.wantOutput {
				t.Errorf("second program printed %q, want %q", got, tt.wantOutput)
			}
		})
	}
}

// mayNotTerminate reports whether tokens hold a keyword that lets a program run
// for ever or for an astronomical time: while and for (loops), fun (recursion)
// and class (a method recurses through this without any fun, and init can make
// instances of its own class).
func mayNotTerminate(tokens []token.Token) bool {
	return slices.ContainsFunc(tokens, func(tok token.Token) bool {
		return tok.Type == token.While || tok.Type == token.For || tok.Type == token.Fun || tok.Type == token.Class
	})
}

// FuzzInterpret scans, parses, resolves and runs arbitrary text, so it exercises
// the whole pipeline including variables, assignment, blocks, if and and/or.
// Programs the resolver rejects are skipped. Interpret must never panic, and with
// a writer that cannot fail its only possible error is a *eval.RuntimeError. A
// disagreement between the resolver's depths and the environments would panic in
// GetAt or AssignAt (D51), so this run checks that agreement for blocks.
//
// Programs with a while, for, fun or class are skipped (D36, D41, D64). "while (true) {}" is
// a valid program that never stops. The call depth limit turns endless recursion
// into an error, but it does not bound the time: with fun a, a program can make
// an exponential number of calls (two recursive calls per call, 60 levels deep),
// and a fuzz run that hangs finds nothing. Parsing those programs is still
// fuzzed by FuzzParse, and loops and functions are tested with terminating
// programs above and end to end. Without those four keywords a program can only
// call clock or something that is not callable, and read or set properties on
// values that are never instances, so it always stops. Ceiling: function, loop
// and class execution never sees random input, so the depth agreement for
// function scopes and for the scopes that hold this and super is not fuzzed here;
// FuzzResolve covers the resolver on such programs and the behaviour tests cover
// the interpreter. A step budget in the Interpreter would change that.
func FuzzInterpret(f *testing.F) {
	seeds := []string{
		"", "print 1;", "1 + 2;", "print -\"a\";", "var a = 1; print a;", "var a; print a;",
		"print a;", "a = 1;", "var a = 1; a = a + 1; print a;", "var a; var b; a = b = 3;",
		"{ var a = 1; { print a; } }", "var a = 1; { var a = a + 1; print a; } print a;",
		"{ var a = 1; } print a;", "{ print -nil; }", "{", "}", "{ }", "var;", "var 1;",
		"print;", "1 = 2;", "(a) = 3;", "a = b = c = 4;", "{ { { { var a; } } } }",
		"var a = \"x\"; var a = a + a; print a;", "print 1 +;\nprint 2;", "@",
		"if (true) print 1; else print 2;", "if (nil) print 1;", "if (-nil) print 1;",
		"if (true) if (false) print 1; else print 2;", "if (true) { var a = 1; } print a;",
		"print \"hi\" or 2;", "print nil and 1 / 0;", "print 1 / 0 or true;", "var a; a or (a = 2);",
		"if (a or b) print 1;", "if (", "if (true) var a;", "else print 1;",
		"print clock;", "print clock();", "clock(1);", "clock()();", "print clock() > 0;",
		"\"text\"();", "1();", "nil();", "var a; a();", "clock(-nil);", "missing(1);",
		"return;", "return 1;", "{ return nil; }", "if (true) return 1;", "return -nil;",
		"print clock == clock;", "print clock + 1;", "var f = clock; print f();",
		"{ var a = 1; { var a = 2; a = a + 1; print a; } print a; }", "{ var a = a; }",
		"{ var a; var a; }", "{ var a = 1; { { a = 2; print a; } } }", "var a = 1; { a = 2; } print a;",
		"{var a=a=0;}", "{ var a = 1; { var b = a; print b; } print b; }", "{ var a = 1; if (a) { var a = 2; print a; } print a; }",
		"nil.x;", "nil.x = 1;", "var a = 1; a.b;", "print clock.x;", "clock.x = 1;", "this;", "a.b = c;", "var n; n.x = n.y;",
		"super;", "super.f();", "print super.x;", "{ super.f(); }", "if (true) super.f();",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		tokens, _ := scanner.Scan(source)
		if mayNotTerminate(tokens) {
			return
		}
		statements, err := parser.Parse(tokens)
		if err != nil {
			return
		}

		locals, err := resolver.Resolve(statements)
		if err != nil {
			return
		}

		err = newInterpreter(io.Discard).Interpret(statements, locals)

		if err == nil {
			return
		}
		if _, isRuntimeError := errors.AsType[*eval.RuntimeError](err); !isRuntimeError {
			t.Fatalf("Interpret(%q) error = %v, want nil or a *eval.RuntimeError", source, err)
		}
	})
}

// Exercise 9.4. The skipped side contains an assignment, so a program can see
// whether it ran: the variable keeps or changes its value.
func TestInterpretLogicalSideEffects(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a falsey left of and, skips the assignment on the right", source: "var a = 1; false and (a = 2); print a;", wantOutput: "1\n"},
		{name: "given a truthy left of and, runs the assignment on the right", source: "var a = 1; true and (a = 2); print a;", wantOutput: "2\n"},
		{name: "given a truthy left of or, skips the assignment on the right", source: "var a = 1; true or (a = 2); print a;", wantOutput: "1\n"},
		{name: "given a falsey left of or, runs the assignment on the right", source: "var a = 1; false or (a = 2); print a;", wantOutput: "2\n"},
		{name: "given an assignment on the left of or, runs it exactly once", source: "var a = 0; (a = a + 1) or (a = a + 10); print a;", wantOutput: "1\n"},
		{name: "given print of an or with a truthy left, prints the left value", source: `print "hi" or 2;`, wantOutput: "hi\n"},
		{name: "given print of an or with nil on the left, prints the right value", source: `print nil or "yes";`, wantOutput: "yes\n"},
		{name: "given a variable that is nil, or supplies a default value", source: "var a = nil; var b = a or 5; print b;", wantOutput: "5\n"},
	})
}

// Exercise 9.6
func TestInterpretIf(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a true condition and no else, runs the then branch", source: "if (true) print 1;", wantOutput: "1\n"},
		{name: "given a false condition and no else, prints nothing", source: "if (false) print 1;", wantOutput: ""},
		{name: "given a true condition with else, runs only the then branch", source: "if (true) print 1; else print 2;", wantOutput: "1\n"},
		{name: "given a false condition with else, runs only the else branch", source: "if (false) print 1; else print 2;", wantOutput: "2\n"},
		{name: "given nil as condition, takes the else branch", source: "if (nil) print 1; else print 2;", wantOutput: "2\n"},
		{name: "given zero as condition, takes the then branch because zero is truthy", source: "if (0) print 1; else print 2;", wantOutput: "1\n"},
		{name: "given the empty string as condition, takes the then branch because it is truthy", source: `if ("") print 1; else print 2;`, wantOutput: "1\n"},
		{name: "given a comparison as condition, uses its result", source: `var a = 1; if (a == 1) print "one";`, wantOutput: "one\n"},
		{name: "given an else if chain and the first condition true, runs the first branch", source: "var a = 1; if (a == 1) print 1; else if (a == 2) print 2; else print 3;", wantOutput: "1\n"},
		{name: "given an else if chain and the second condition true, runs the second branch", source: "var a = 2; if (a == 1) print 1; else if (a == 2) print 2; else print 3;", wantOutput: "2\n"},
		{name: "given an else if chain and no condition true, runs the last else", source: "var a = 3; if (a == 1) print 1; else if (a == 2) print 2; else print 3;", wantOutput: "3\n"},
		{name: "given a block as branch, runs every statement in it", source: "if (true) { print 1; print 2; }", wantOutput: "1\n2\n"},
		{name: "given a statement after an if, runs it whichever branch was taken", source: "if (false) print 1; print 2;", wantOutput: "2\n"},
	})
}

// Exercise 9.6 (D34). The dangling else binds to the nearest if, and that shows
// at run time: the else of the inner if runs when only the inner condition is
// false, and the outer if has no else at all.
func TestInterpretDanglingElse(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an outer true and an inner false, runs the else of the inner if", source: "if (true) if (false) print 1; else print 2;", wantOutput: "2\n"},
		{name: "given an outer false, prints nothing because the else belongs to the inner if", source: "if (false) if (true) print 1; else print 2;", wantOutput: ""},
		{name: "given braces around the inner if, the else belongs to the outer if", source: "if (false) { if (true) print 1; } else print 2;", wantOutput: "2\n"},
	})
}

// Exercise 9.6. A branch that is not taken is never executed: no assignment, no
// output and no runtime error.
func TestInterpretIfSkipsTheOtherBranch(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a false condition, skips an assignment in the then branch", source: "var a = 1; if (false) a = 2; print a;", wantOutput: "1\n"},
		{name: "given a true condition, skips an assignment in the else branch", source: "var a = 1; if (true) print 0; else a = 2; print a;", wantOutput: "0\n1\n"},
		{name: "given a true condition, skips an error in the else branch", source: "if (true) print 1; else print -nil;", wantOutput: "1\n"},
		{name: "given a false condition, skips an error in the then branch", source: "if (false) print -nil;", wantOutput: ""},
	})
}

// Exercise 9.6
func TestInterpretIfScopes(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:      "given a variable declared in a branch block, reading it after the if is an error",
			source:    "if (true) { var a = 1; } print a;",
			wantError: "1:32 Runtime error at 'a': Undefined variable 'a'.",
		},
		{
			name:       "given a branch block that assigns an outer variable, changes it for later code",
			source:     "var a = 1; if (true) { a = 2; } print a;",
			wantOutput: "2\n",
		},
	})
}

// Exercise 9.6
func TestInterpretIfErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an error in the condition, reports it and runs no branch", source: `if (-"a") print 1; else print 2;`, wantError: "1:5 Runtime error at '-': Operand must be a number."},
		{name: "given an error in the taken branch, reports it", source: "if (true) print -nil;", wantError: "1:17 Runtime error at '-': Operand must be a number."},
		{
			name:       "given an error in the taken branch, keeps earlier output and skips later statements",
			source:     "print 1; if (true) print -nil; print 3;",
			wantOutput: "1\n",
			wantError:  "1:26 Runtime error at '-': Operand must be a number.",
		},
	})
}

// Exercise 9.8. Every loop below ends: a program that never stops cannot be a
// unit test, so the termination of each case is part of how it is written.
func TestInterpretWhile(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a false condition, never runs the body", source: "while (false) print 1;", wantOutput: ""},
		{name: "given a counter, runs the body until the condition turns false", source: "var i = 0; while (i < 3) { print i; i = i + 1; }", wantOutput: "0\n1\n2\n"},
		{name: "given a body that is a single statement, runs it each time", source: "var i = 0; while (i < 2) i = i + 1; print i;", wantOutput: "2\n"},
		{name: "given a condition that is false at the start, runs the body zero times", source: "var i = 5; while (i < 3) i = i + 1; print i;", wantOutput: "5\n"},
		{name: "given a non-boolean truthy condition, keeps looping until it becomes nil", source: "var a = 3; while (a) { print a; a = nil; }", wantOutput: "3\n"},
		{name: "given an accumulating loop, keeps its state between iterations", source: "var sum = 0; var i = 1; while (i <= 4) { sum = sum + i; i = i + 1; } print sum;", wantOutput: "10\n"},
		{name: "given an and in the condition, stops when either side fails", source: "var i = 0; while (i < 10 and i != 3) i = i + 1; print i;", wantOutput: "3\n"},
		{name: "given an if with else in the body, chooses a branch each time", source: `var i = 0; while (i < 4) { if (i == 2) print "two"; else print i; i = i + 1; }`, wantOutput: "0\n1\ntwo\n3\n"},
		{name: "given a variable declared in the body, redeclares it freshly each iteration", source: "var i = 0; while (i < 2) { var x = i; print x; i = i + 1; } print i;", wantOutput: "0\n1\n2\n"},
		{
			name:       "given a while in a while, runs the inner loop completely for each outer pass",
			source:     "var i = 0; while (i < 2) { var j = 0; while (j < 2) { print i * 10 + j; j = j + 1; } i = i + 1; }",
			wantOutput: "0\n1\n10\n11\n",
		},
		{name: "given a statement after the loop, runs it once the loop is done", source: "var i = 0; while (i < 2) i = i + 1; print \"done\";", wantOutput: "done\n"},
	})
}

// Exercise 9.8
func TestInterpretWhileErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an error in the first condition, reports it and runs no body", source: `while (-"a") print 1;`, wantError: "1:8 Runtime error at '-': Operand must be a number."},
		{name: "given an error in a later condition, keeps earlier output and reports it", source: "var i = 0; while (i < 2 or -nil) { print i; i = i + 1; }", wantOutput: "0\n1\n", wantError: "1:28 Runtime error at '-': Operand must be a number."},
		{
			name:       "given an error in the body, stops the loop and skips later statements",
			source:     "var i = 0; while (i < 3) { print i; if (i == 1) print -nil; i = i + 1; } print 9;",
			wantOutput: "0\n1\n",
			wantError:  "1:55 Runtime error at '-': Operand must be a number.",
		},
	})
}

// Exercise 9.10. The parser rewrites for into blocks and a while loop (D32), so
// these tests check the behaviour of that rewrite end to end: when each clause
// runs, and what is visible where. Every loop ends.
func TestInterpretFor(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given all three clauses, counts through the range", source: "for (var i = 0; i < 3; i = i + 1) print i;", wantOutput: "0\n1\n2\n"},
		{name: "given an increment, runs it after the body, not before", source: "for (var i = 0; i < 2; i = i + 1) print i * 10;", wantOutput: "0\n10\n"},
		{name: "given a condition that is false at the start, never runs the body", source: "for (var i = 5; i < 3; i = i + 1) print i;", wantOutput: ""},
		{name: "given an expression as initializer, assigns an existing variable that outlives the loop", source: "var i; for (i = 1; i < 4; i = i + 1) print i; print i;", wantOutput: "1\n2\n3\n4\n"},
		{name: "given no initializer, uses the variable declared before the loop", source: "var i = 0; for (; i < 2; i = i + 1) print i;", wantOutput: "0\n1\n"},
		{name: "given no increment, lets the body advance the loop", source: "for (var i = 0; i < 2;) { print i; i = i + 1; }", wantOutput: "0\n1\n"},
		{name: "given a block body, runs every statement of it each time", source: "for (var i = 0; i < 2; i = i + 1) { print i; print i; }", wantOutput: "0\n0\n1\n1\n"},
		{name: "given a body that assigns an outer variable, keeps the result after the loop", source: "var sum = 0; for (var i = 1; i <= 4; i = i + 1) sum = sum + i; print sum;", wantOutput: "10\n"},
		{name: "given a for in a for, runs the inner loop completely for each outer pass", source: "for (var i = 0; i < 2; i = i + 1) for (var j = 0; j < 2; j = j + 1) print i * 10 + j;", wantOutput: "0\n1\n10\n11\n"},
		{name: "given a statement after the loop, runs it once the loop is done", source: `for (var i = 0; i < 1; i = i + 1) print i; print "done";`, wantOutput: "0\ndone\n"},
	})
}

// Exercise 9.10. The initializer runs once before the loop; the condition runs
// before every pass, including the one that ends the loop.
func TestInterpretForRunsEachClauseTheRightNumberOfTimes(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an initializer and a false condition, runs the initializer once and the body never", source: "var count = 0; for (count = count + 1; false; ) print 1; print count;", wantOutput: "1\n"},
		{name: "given a loop of two passes, checks the condition three times", source: "var checks = 0; for (var i = 0; (checks = checks + 1) > 0 and i < 2; i = i + 1) print i; print checks;", wantOutput: "0\n1\n3\n"},
		{name: "given a loop of two passes, runs the increment twice", source: "var steps = 0; for (var i = 0; i < 2; steps = steps + 1) i = i + 1; print steps;", wantOutput: "2\n"},
	})
}

// Exercise 9.10. A variable declared in the initializer belongs to the loop only.
func TestInterpretForScopesTheLoopVariable(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given a variable declared in the initializer, reading it after the loop is an error",
			source:     "for (var i = 0; i < 1; i = i + 1) print i; print i;",
			wantOutput: "0\n",
			wantError:  "1:50 Runtime error at 'i': Undefined variable 'i'.",
		},
		{
			name:       "given a loop variable named like an outer variable, shadows it inside and leaves it alone",
			source:     `var i = "outer"; for (var i = 0; i < 2; i = i + 1) print i; print i;`,
			wantOutput: "0\n1\nouter\n",
		},
	})
}

// Exercise 9.10. A missing condition means true, so this loop only ends because
// the body fails on the third pass.
func TestInterpretForWithoutConditionLoopsUntilItFails(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given no condition, keeps looping until a runtime error ends the program",
			source:     "for (var i = 0; ; i = i + 1) { print i; if (i == 2) -nil; }",
			wantOutput: "0\n1\n2\n",
			wantError:  "1:53 Runtime error at '-': Operand must be a number.",
		},
	})
}

// Exercise 9.10
func TestInterpretForErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given an error in the initializer, reports it and runs nothing", source: "for (var i = -nil; i < 1; i = i + 1) print i;", wantError: "1:14 Runtime error at '-': Operand must be a number."},
		{name: "given an error in the condition, reports it and runs no body", source: "for (var i = 0; -nil; i = i + 1) print i;", wantError: "1:17 Runtime error at '-': Operand must be a number."},
		{name: "given an error in the increment, keeps the output of the first pass", source: "for (var i = 0; i < 3; -nil) print i;", wantOutput: "0\n", wantError: "1:24 Runtime error at '-': Operand must be a number."},
		{name: "given an error in the body, stops at the first pass", source: "for (var i = 0; i < 3; i = i + 1) print -nil;", wantError: "1:41 Runtime error at '-': Operand must be a number."},
	})
}

// clockFunction looks the global clock up and returns it as a Callable, with the
// interpreter that owns it. The clock is reached through the variable, as a Lox
// program would; calls from source come with evaluateCall (10.6).
func clockFunction(t *testing.T, now func() time.Time) (eval.Callable, *eval.Interpreter) {
	t.Helper()
	interpreter := eval.NewInterpreter(io.Discard, now)
	name := token.Token{Type: token.Identifier, Lexeme: "clock", Line: 1, Column: 1}
	value, err := interpreter.Evaluate(&ast.Variable{Name: name})
	if err != nil {
		t.Fatalf("looking up clock failed: %v", err)
	}
	callable, ok := value.(eval.Callable)
	if !ok {
		t.Fatalf("clock is %T, want an eval.Callable", value)
	}
	return callable, interpreter
}

// Exercise 10.7 (D42). The reading comes from the injected clock, never from the
// real time, so the expected values are exact.
func TestClockReadsTheInjectedClock(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want float64
	}{
		{name: "given a clock at the Unix epoch, returns 0 seconds", now: time.Unix(0, 0), want: 0},
		{name: "given a clock at 90 whole seconds, returns 90", now: time.Unix(90, 0), want: 90},
		{name: "given a clock at 2.5 seconds, keeps the fraction", now: time.Unix(2, 500_000_000), want: 2.5},
		{name: "given a clock before the epoch, returns a negative number", now: time.Unix(-3, 0), want: -3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock, interpreter := clockFunction(t, stubClock(tt.now))

			got, err := clock.Call(interpreter, nil)

			if err != nil {
				t.Fatalf("Call() error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Call() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Exercise 10.7. Each call asks the clock again; a function that read the time
// once at start-up would make every measurement 0.
func TestClockAsksTheClockOnEveryCall(t *testing.T) {
	readings := []time.Time{time.Unix(1, 0), time.Unix(4, 0)}
	next := 0
	advancing := func() time.Time {
		reading := readings[next]
		next++
		return reading
	}
	clock, interpreter := clockFunction(t, advancing)

	first, _ := clock.Call(interpreter, nil)
	second, _ := clock.Call(interpreter, nil)

	if first != 1.0 || second != 4.0 {
		t.Errorf("two calls returned %v and %v, want 1 and 4", first, second)
	}
}

// Exercise 10.7. clock takes no arguments; evaluateCall enforces that.
func TestClockTakesNoArguments(t *testing.T) {
	clock, _ := clockFunction(t, stubClock(time.Unix(0, 0)))

	if got := clock.Arity(); got != 0 {
		t.Errorf("Arity() = %d, want 0", got)
	}
}

// Exercise 10.6. clock is the only callable that exists so far, so these
// programs call it or call things that are not callable. The position of every
// error is the closing ")" of the call (ast.Call.Paren).
func TestInterpretCall(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a call of clock, returns the reading of the clock", source: "print clock();", wantOutput: "0\n"},
		{name: "given a call used in arithmetic, uses its result as a value", source: "print clock() + 1;", wantOutput: "1\n"},
		{name: "given clock without a call, shows the function itself", source: "print clock;", wantOutput: "<native fn>\n"},
		{name: "given a function stored in a variable, calls it through the variable", source: "var f = clock; print f();", wantOutput: "0\n"},
		{name: "given a call as an expression statement, runs it and prints nothing", source: "clock();", wantOutput: ""},
	})
}

// Exercise 10.6. Only functions can be called. The error is reported at the
// ")" so a callee spanning several lines still points at the call.
func TestInterpretCallOfANonCallable(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a string, reports it at the closing parenthesis", source: `"text"();`, wantError: "1:8 Runtime error at ')': Can only call functions and classes."},
		{name: "given a number, reports it", source: "1();", wantError: "1:3 Runtime error at ')': Can only call functions and classes."},
		{name: "given true, reports it", source: "true();", wantError: "1:6 Runtime error at ')': Can only call functions and classes."},
		{name: "given a variable holding nil, reports it", source: "var a; a();", wantError: "1:10 Runtime error at ')': Can only call functions and classes."},
		{name: "given the result of a call that is not a function, reports the second call", source: "clock()();", wantError: "1:9 Runtime error at ')': Can only call functions and classes."},
		{name: "given a call over several lines, reports the line of the closing parenthesis", source: "var a;\na(\n1\n);", wantError: "4:1 Runtime error at ')': Can only call functions and classes."},
	})
}

// Exercise 10.6. The count is checked once, in evaluateCall, before the callable
// runs. "Expected 0 arguments but got 1." says what the function wants first.
func TestInterpretCallWithTheWrongNumberOfArguments(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given one argument for a function that takes none, reports it", source: "clock(1);", wantError: "1:8 Runtime error at ')': Expected 0 arguments but got 1."},
		{name: "given two arguments for a function that takes none, reports the count", source: "clock(1, 2);", wantError: "1:11 Runtime error at ')': Expected 0 arguments but got 2."},
		{name: "given an error, keeps the output printed before the call", source: "print 1; clock(1);", wantOutput: "1\n", wantError: "1:17 Runtime error at ')': Expected 0 arguments but got 1."},
	})
}

// Exercise 10.6. The order is: callee, then the arguments left to right, then the
// "is it callable" and arity checks. Each case has two mistakes; the error that
// is reported shows which step ran first.
func TestInterpretCallEvaluationOrder(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:      "given a failing callee and a failing argument, reports the callee",
			source:    "missing(-nil);",
			wantError: "1:1 Runtime error at 'missing': Undefined variable 'missing'.",
		},
		{
			name:      "given a failing argument and a callee that is not callable, reports the argument",
			source:    `"text"(-nil);`,
			wantError: "1:8 Runtime error at '-': Operand must be a number.",
		},
		{
			name:      "given a failing argument and a wrong argument count, reports the argument",
			source:    "clock(-nil);",
			wantError: "1:7 Runtime error at '-': Operand must be a number.",
		},
	})
}

// Exercise 10.9. Declaring a function only creates the value and binds the name;
// the body does not run until a call.
func TestInterpretFunctionDeclaration(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a function, shows it as <fn name>", source: "fun f() {} print f;", wantOutput: "<fn f>\n"},
		{name: "given a function with a body, runs nothing at declaration", source: "fun f() { print 1; }", wantOutput: ""},
		{name: "given a function in a variable, shows the same function", source: "fun f() {} var g = f; print g;", wantOutput: "<fn f>\n"},
		{name: "given a function declared twice, uses the later one", source: "fun f() { print 1; } fun f() { print 2; } f();", wantOutput: "2\n"},
		{name: "given a function declared in a block, is not visible after the block", source: "{ fun f() {} } f();", wantError: "1:16 Runtime error at 'f': Undefined variable 'f'."},
	})
}

// Exercise 10.10. Each call gets its own environment with the parameters
// defined in it, then runs the body in that environment.
func TestInterpretFunctionCall(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given no parameters, runs the body", source: `fun hi() { print "hi"; } hi();`, wantOutput: "hi\n"},
		{name: "given two calls, runs the body each time", source: "fun f() { print 1; } f(); f();", wantOutput: "1\n1\n"},
		{name: "given parameters, binds the arguments in order", source: "fun subtract(a, b) { print a - b; } subtract(5, 2);", wantOutput: "3\n"},
		{name: "given a compound argument, passes its value", source: "var x = 1; fun show(v) { print v; } show(x + 1);", wantOutput: "2\n"},
		{name: "given the book's example, prints the greeting", source: `fun sayHi(first, last) { print "Hi, " + first + " " + last + "!"; } sayHi("Dear", "Reader");`, wantOutput: "Hi, Dear Reader!\n"},
		{name: "given a function without return, the call is nil", source: "fun f() {} print f();", wantOutput: "nil\n"},
		{name: "given a function called inside another, runs the inner one", source: `fun inner() { print "inner"; } fun outer() { inner(); } outer();`, wantOutput: "inner\n"},
		{name: "given a function used before the one it calls is declared, finds it at call time", source: `fun a() { b(); } fun b() { print "b"; } a();`, wantOutput: "b\n"},
		{name: "given a function passed as an argument, calls it through the parameter", source: `fun apply(fn) { fn(); } fun hi() { print "hi"; } apply(hi);`, wantOutput: "hi\n"},
		{name: "given the book's count example, recurses with a fresh n per call", source: "fun count(n) { if (n > 1) count(n - 1); print n; } count(3);", wantOutput: "1\n2\n3\n"},
		{name: "given a recursive call before the print, keeps each call's own parameter", source: "fun f(n) { if (n > 0) { f(n - 1); } print n; } f(2);", wantOutput: "0\n1\n2\n"},
	})
}

// Exercise 10.10. The body's scope is the call's own. These cases only use
// globals; the scopes between a function and the global one are 10.15.
func TestInterpretFunctionScopes(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a global variable, the body reads it", source: `var g = "global"; fun show() { print g; } show();`, wantOutput: "global\n"},
		{name: "given a global defined after the function, the body reads it at call time", source: "fun f() { print g; } var g = 1; f();", wantOutput: "1\n"},
		{name: "given a global assigned in the body, the assignment is visible after the call", source: "var g = 1; fun f() { g = 2; } f(); print g;", wantOutput: "2\n"},
		{name: "given a parameter named like a global, shadows it only inside the call", source: `var a = "global"; fun f(a) { print a; } f("param"); print a;`, wantOutput: "param\nglobal\n"},
		{name: "given a parameter assigned in the body, leaves the caller's variable alone", source: "fun f(a) { a = 2; } var x = 1; f(x); print x;", wantOutput: "1\n"},
		{name: "given a local in the body, it is gone after the call", source: "fun f() { var local = 1; } f(); print local;", wantError: "1:39 Runtime error at 'local': Undefined variable 'local'."},
	})
}

// Exercise 10.10. Arity is checked in evaluateCall (10.6) for user functions too.
func TestInterpretFunctionArityErrors(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given too few arguments, reports the expected and actual count", source: "fun f(a, b) {} f(1);", wantError: "1:19 Runtime error at ')': Expected 2 arguments but got 1."},
		{name: "given too many arguments, reports the expected and actual count", source: "fun f() {} f(1);", wantError: "1:15 Runtime error at ')': Expected 0 arguments but got 1."},
		{name: "given a failed call, runs no part of the body", source: `fun f(a) { print "ran"; } f();`, wantError: "1:29 Runtime error at ')': Expected 1 arguments but got 0."},
	})
}

// Exercise 10.12 (D39). return unwinds out of every statement it is nested in, up
// to the call that is running the function.
func TestInterpretReturn(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a value, the call has that value", source: "fun f() { return 1; } print f();", wantOutput: "1\n"},
		{name: "given a compound value, evaluates it first", source: "fun f(a) { return a * 2; } print f(4);", wantOutput: "8\n"},
		{name: "given no value, the call is nil", source: "fun f() { return; } print f();", wantOutput: "nil\n"},
		{name: "given an explicit nil, the call is nil", source: "fun f() { return nil; } print f();", wantOutput: "nil\n"},
		{name: "given statements after the return, does not run them", source: "fun f() { print 1; return 2; print 3; } print f();", wantOutput: "1\n2\n"},
		{name: "given a return in an if, leaves the function from the branch", source: `fun f(n) { if (n > 0) return "pos"; return "non"; } print f(1); print f(0);`, wantOutput: "pos\nnon\n"},
		{name: "given a return in a nested block, leaves every block", source: `fun f() { { { return "deep"; } } } print f();`, wantOutput: "deep\n"},
		{name: "given a return in a while, leaves the loop and the function (the book's example)", source: "fun count(n) { while (n < 100) { if (n == 3) return n; print n; n = n + 1; } } print count(1);", wantOutput: "1\n2\n3\n"},
		{name: "given a return in a for, leaves the loop", source: "fun f() { for (var i = 0; i < 10; i = i + 1) { if (i == 2) return i; } } print f();", wantOutput: "2\n"},
		{name: "given the book's fib, returns the right numbers", source: "fun fib(n) { if (n <= 1) return n; return fib(n - 2) + fib(n - 1); } print fib(10);", wantOutput: "55\n"},
		{name: "given a call as the returned value, returns its result", source: "fun id(x) { return x; } fun f() { return id(7); } print f();", wantOutput: "7\n"},
		{name: "given a function as the returned value, returns the function", source: "fun f() { fun g() {} return g; } print f();", wantOutput: "<fn g>\n"},
		{name: "given a return in the inner call, ends only the inner call", source: `fun inner() { return 1; } fun outer() { inner(); print "after"; return 2; } print outer();`, wantOutput: "after\n2\n"},
		{name: "given a return from a nested block, puts the caller's scope back", source: `var a = "global"; fun f() { { var a = "local"; return a; } } print f(); print a;`, wantOutput: "local\nglobal\n"},
		{name: "given a failing return value, reports the error and does not return", source: "fun f() { return -nil; } f();", wantError: "1:18 Runtime error at '-': Operand must be a number."},
	})
}

// Exercise 10.14 (D41). Without a limit, a function that calls itself forever
// would overflow the Go stack, which ends the whole process and cannot be
// recovered from. The limit is 1000 active calls (maxCallDepth), so these
// programs sit exactly on both sides of it: count(999) makes 1000 nested calls
// (n = 999 down to 0), count(1000) makes 1001.
func TestInterpretCallDepthLimit(t *testing.T) {
	const countDown = "fun count(n) { if (n > 0) count(n - 1); } "
	assertPrograms(t, []programCase{
		{name: "given exactly 1000 nested calls, runs them", source: countDown + "count(999); print 1;", wantOutput: "1\n"},
		{name: "given 1001 nested calls, reports a stack overflow at the call that crosses the limit", source: countDown + "count(1000);", wantError: "1:38 Runtime error at ')': Stack overflow."},
		{name: "given a function that calls itself forever, reports a stack overflow", source: "fun f() { f(); } f();", wantError: "1:13 Runtime error at ')': Stack overflow."},
		{name: "given two functions calling each other forever, reports a stack overflow", source: "fun a() { b(); } fun b() { a(); } a();", wantError: "1:30 Runtime error at ')': Stack overflow."},
		{name: "given output before the overflow, keeps it", source: `print "start"; fun f() { f(); } f();`, wantOutput: "start\n", wantError: "1:28 Runtime error at ')': Stack overflow."},
	})
}

// Exercise 10.14. The depth counts calls that are active now, not calls made so
// far: a program may make any number of calls one after another.
func TestInterpretCallDepthIsNotTheNumberOfCalls(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given 3000 calls one after another, runs them all",
			source:     "fun f() {} for (var i = 0; i < 3000; i = i + 1) f(); print \"done\";",
			wantOutput: "done\n",
		},
		{
			name:       "given 3000 returning calls one after another, runs them all",
			source:     "fun f() { return 1; } var sum = 0; for (var i = 0; i < 3000; i = i + 1) sum = sum + f(); print sum;",
			wantOutput: "3000\n",
		},
	})
}

// Exercise 10.15. A function keeps the environment it was declared in, so it can
// read and change those variables even after the code that declared them has
// finished. The book's makeCounter is the first case.
func TestInterpretClosures(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given the book's makeCounter, keeps counting in the variable of the finished call",
			source:     "fun makeCounter() { var i = 0; fun count() { i = i + 1; print i; } return count; } var counter = makeCounter(); counter(); counter();",
			wantOutput: "1\n2\n",
		},
		{
			name:       "given two counters from the same function, keeps one variable for each",
			source:     "fun makeCounter() { var i = 0; fun count() { i = i + 1; print i; } return count; } var a = makeCounter(); var b = makeCounter(); a(); a(); b();",
			wantOutput: "1\n2\n1\n",
		},
		{
			name:       "given a parameter of the enclosing function, reads it after that call returned",
			source:     "fun makeAdder(n) { fun add(x) { return x + n; } return add; } var add5 = makeAdder(5); print add5(1); print add5(10);",
			wantOutput: "6\n15\n",
		},
		{
			name:       "given two functions declared in one call, shares the one variable between them",
			source:     "fun make() { var i = 0; fun inc() { i = i + 1; } fun get() { return i; } inc(); inc(); return get; } print make()();",
			wantOutput: "2\n",
		},
		{
			name:       "given a variable that changes after the declaration, sees the new value (the environment is kept, not a copy)",
			source:     "{ var a = 1; fun show() { print a; } a = 2; show(); }",
			wantOutput: "2\n",
		},
		{
			name:       "given a function declared in a block, keeps the block's variable after the block ends",
			source:     `var f; { var secret = "kept"; fun get() { return secret; } f = get; } print f();`,
			wantOutput: "kept\n",
		},
		{
			name:       "given a local function that calls itself, finds its own name in the enclosing block",
			source:     "{ fun fact(n) { if (n <= 1) return 1; return n * fact(n - 1); } print fact(5); }",
			wantOutput: "120\n",
		},
		{
			name:       "given a function inside a function, reads the outer function's parameter",
			source:     `fun outer(x) { fun inner() { print x; } inner(); } outer("hi");`,
			wantOutput: "hi\n",
		},
		{
			name:       "given a variable in the outer function and one with the same name globally, reads the nearer one",
			source:     `var a = "global"; fun f() { var a = "outer"; fun g() { print a; } g(); } f();`,
			wantOutput: "outer\n",
		},
		{
			name:       "given three levels of functions, reads a variable from the outermost",
			source:     "fun f() { var x = 1; fun g() { fun h() { return x; } return h(); } return g(); } print f();",
			wantOutput: "1\n",
		},
		{
			name:       "given a global read from a nested function, still finds it",
			source:     `var g = "global"; fun f() { fun h() { print g; } h(); } f();`,
			wantOutput: "global\n",
		},
	})
}

// Exercise 11.10 (was the known scoping leak of 10.15). A function finds the
// variable its name was written to refer to, not whichever variable of that name
// exists when it runs. showA is written before the block's "var a", so its "a" is
// the global one on both calls. Before the resolver this printed "global" and
// then "block", the book's "tiny bit of dynamic scoping".
func TestInterpretClosureKeepsTheVariableItWasWrittenWith(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given a variable declared after the function in the same block, both calls see the global one",
			source:     `var a = "global"; { fun showA() { print a; } showA(); var a = "block"; showA(); }`,
			wantOutput: "global\nglobal\n",
		},
		{
			name:       "given a variable declared before the function, the function sees it",
			source:     `var a = "global"; { var a = "block"; fun showA() { print a; } showA(); }`,
			wantOutput: "block\n",
		},
	})
}

// Exercise 10.17. Functions are values like numbers: they can be compared,
// stored, reassigned and tested for truth. Equality is identity (D38): a
// function equals only itself, and each execution of a declaration makes a new
// function.
func TestInterpretFunctionValues(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a function compared with itself, is equal", source: "fun f() {} print f == f;", wantOutput: "true\n"},
		{name: "given two different functions, is not equal", source: "fun f() {} fun g() {} print f == g;", wantOutput: "false\n"},
		{name: "given a function and a copy in a variable, is equal", source: "fun f() {} var g = f; print f == g;", wantOutput: "true\n"},
		{name: "given a name declared again, the old function is not equal to the new one", source: "fun f() {} var old = f; fun f() {} print old == f;", wantOutput: "false\n"},
		{name: "given the same declaration run twice, makes two different functions", source: "fun make() { fun inner() {} return inner; } print make() == make();", wantOutput: "false\n"},
		{name: "given a function and a number, is not equal", source: "fun f() {} print f == 1;", wantOutput: "false\n"},
		{name: "given a function and nil, is different", source: "fun f() {} print f != nil;", wantOutput: "true\n"},
		{name: "given a native and a declared function, is not equal", source: "fun f() {} print clock == f;", wantOutput: "false\n"},
		{name: "given a native compared with itself, is equal", source: "print clock == clock;", wantOutput: "true\n"},
		{name: "given a function as a condition, is truthy", source: `fun f() {} if (f) print "yes";`, wantOutput: "yes\n"},
		{name: "given a function in arithmetic, reports it at the operator", source: "fun f() {} print f + 1;", wantError: "1:20 Runtime error at '+': Operands must be two numbers or two strings."},
		{name: "given the function name assigned something else, calls the new value", source: "fun f() { print 1; } f = nil; f();", wantError: "1:33 Runtime error at ')': Can only call functions and classes."},
		{name: "given the function name assigned another function, calls that one", source: `fun f() { print "f"; } fun g() { print "g"; } f = g; f();`, wantOutput: "g\n"},
	})
}

// Exercise 10.17. A function can take functions and give functions back, because
// they are ordinary values and a callee is any expression.
func TestInterpretHigherOrderFunctions(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a function applied twice, feeds the first result to the second call", source: "fun twice(fn, x) { return fn(fn(x)); } fun inc(n) { return n + 1; } print twice(inc, 5);", wantOutput: "7\n"},
		{name: "given a call on the result of a call, calls the returned function", source: "fun adder(a) { fun add(b) { return a + b; } return add; } print adder(1)(2);", wantOutput: "3\n"},
		{name: "given two functions composed, applies the right one first", source: "fun compose(f, g) { fun h(x) { return f(g(x)); } return h; } fun inc(n) { return n + 1; } fun dbl(n) { return n * 2; } print compose(inc, dbl)(5);", wantOutput: "11\n"},
		{name: "given a native returned from a function, calls it", source: "fun f() { return clock; } print f()();", wantOutput: "0\n"},
		{name: "given mutual recursion, each function finds the other at call time", source: "fun isEven(n) { if (n == 0) return true; return isOdd(n - 1); } fun isOdd(n) { if (n == 0) return false; return isEven(n - 1); } print isEven(10); print isOdd(7);", wantOutput: "true\ntrue\n"},
	})
}

// Exercise 10.17. say prints its argument, so the output shows the order in which
// the interpreter evaluated the parts of a call.
func TestInterpretCallOrderWithSideEffects(t *testing.T) {
	const say = `fun say(x) { print x; return x; } `
	assertPrograms(t, []programCase{
		{name: "given three arguments with side effects, evaluates them left to right", source: say + "fun f(a, b, c) {} f(say(1), say(2), say(3));", wantOutput: "1\n2\n3\n"},
		{name: "given a callee that is itself a call, evaluates it before the arguments", source: say + `fun getF() { print "callee"; fun f(a) {} return f; } getF()(say("arg"));`, wantOutput: "callee\narg\n"},
		{
			name:       "given the wrong number of arguments, has already evaluated them all",
			source:     say + `fun f(a) {} f(say("x"), say("y"));`,
			wantOutput: "x\ny\n",
			wantError:  "1:67 Runtime error at ')': Expected 1 arguments but got 2.",
		},
	})
}

// Exercise 10.17 (challenge 3), changed by 11.7 (D52). The parameters and the
// body's variables are ONE scope, so "var a" in the body with a parameter a is now
// a resolution error (see the resolver tests) instead of replacing the
// parameter. A block in the body is a scope of its own, so shadowing there is fine.
func TestInterpretBlockInAFunctionShadowsTheParameter(t *testing.T) {
	assertPrograms(t, []programCase{
		{name: "given a block in the body, a variable there shadows the parameter only inside the block", source: `fun scope(a) { { var a = "inner"; print a; } print a; } scope("param");`, wantOutput: "inner\nparam\n"},
	})
}

// Exercise 11.11 (D40 is gone, D51). A return outside every function never gets
// this far: the resolver rejects it first. If a caller skips the resolver, the
// signal comes back as an ordinary error and stays distinguishable from a
// *RuntimeError, instead of being turned into a user-facing runtime error.
func TestInterpretReturnThatTheResolverDidNotReject(t *testing.T) {
	statements := parseProgram(t, "return 1;")

	err := newInterpreter(io.Discard).Interpret(statements, nil)

	if err == nil {
		t.Fatal("Interpret error = nil, want the return signal")
	}
	if _, isRuntimeError := errors.AsType[*eval.RuntimeError](err); isRuntimeError {
		t.Errorf("Interpret error = %v, want something that is not a *eval.RuntimeError", err)
	}
	const want = "return outside a function: the resolver should have rejected it"
	if err.Error() != want {
		t.Errorf("Interpret error = %q, want %q", err.Error(), want)
	}
}

// Exercise 11.13. Static scope through the whole pipeline: which variable a name
// means is fixed by where it is written, not by where or when the function runs.
// Each case runs real source through scanner, parser, resolver and interpreter.
func TestInterpretStaticScope(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given a function called from a block that shadows its global, the function still reads the global",
			source:     `var a = "global"; fun show() { print a; } { var a = "block"; show(); }`,
			wantOutput: "global\n",
		},
		{
			name:       "given a variable declared after a nested function in the same function, both calls read the global",
			source:     `var a = "global"; fun outer() { fun show() { print a; } show(); var a = "outer"; show(); } outer();`,
			wantOutput: "global\nglobal\n",
		},
		{
			name:       "given a parameter with the name of a global, the closure reads the parameter",
			source:     `var a = "global"; fun f(a) { fun g() { print a; } g(); } f("param");`,
			wantOutput: "param\n",
		},
		{
			name:       "given a variable three functions out, reads it from the right scope",
			source:     `fun a() { var x = "x"; fun b() { fun c() { print x; } c(); } b(); } a();`,
			wantOutput: "x\n",
		},
		{
			name:       "given a closure that outlives its block, still reads the block's variable",
			source:     `var f; { var i = 1; fun g() { print i; } f = g; } var i = 2; f();`,
			wantOutput: "1\n",
		},
		{
			name:       "given a function made in a loop body, reads the one loop variable as it is after the loop",
			source:     `var f; for (var i = 0; i < 2; i = i + 1) { fun g() { print i; } f = g; } f();`,
			wantOutput: "2\n",
		},
	})
}

// Exercise 11.13. Assignment goes to the variable the resolver chose: a captured
// local, a global, or one of two closures that share a variable.
func TestInterpretAssignmentThroughClosures(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given a closure that assigns a captured local, the block sees the change",
			source:     `{ var a = 1; fun inc() { a = a + 1; } inc(); inc(); print a; }`,
			wantOutput: "3\n",
		},
		{
			name:       "given a function that assigns a global, the change is visible at top level",
			source:     `var a = 1; fun set() { a = 2; } set(); print a;`,
			wantOutput: "2\n",
		},
		{
			name:       "given two closures over one variable, a change by one is seen by the other",
			source:     `fun make() { var n = 0; fun inc() { n = n + 1; } fun get() { return n; } inc(); inc(); return get; } print make()();`,
			wantOutput: "2\n",
		},
		{
			name:      "given an assignment to a name that is declared nowhere, reports an undefined variable",
			source:    `fun f() { missing = 1; } f();`,
			wantError: "1:11 Runtime error at 'missing': Undefined variable 'missing'.",
		},
	})
}

// Exercise 11.13. Globals are looked up by name when the use runs, locals are
// fixed when the program is read. That is why a global may read a global declared
// later, and why a local function cannot call a local function declared after it.
func TestInterpretGlobalsAreLateBoundAndLocalsAreNot(t *testing.T) {
	assertPrograms(t, []programCase{
		{
			name:       "given a global read in its own initializer after an earlier declaration, reads the earlier value",
			source:     `var a = 1; var a = a + 1; print a;`,
			wantOutput: "2\n",
		},
		{
			name:      "given a global read in its own initializer with no earlier declaration, fails at run time",
			source:    `var a = a;`,
			wantError: "1:9 Runtime error at 'a': Undefined variable 'a'.",
		},
		{
			name:       "given two global functions that call each other, finds the later one when it runs",
			source:     `fun isEven(n) { if (n == 0) return true; return isOdd(n - 1); } fun isOdd(n) { if (n == 0) return false; return isEven(n - 1); } print isEven(4);`,
			wantOutput: "true\n",
		},
		{
			name:      "given two local functions that call each other, the first cannot see the second",
			source:    `{ fun isEven(n) { if (n == 0) return true; return isOdd(n - 1); } fun isOdd(n) { if (n == 0) return false; return isEven(n - 1); } print isEven(4); }`,
			wantError: "1:51 Runtime error at 'isOdd': Undefined variable 'isOdd'.",
		},
	})
}

// Exercise 11.10 (review). Interpret adds the new depths to the ones it has, it
// does not replace them. The function f is made by the first program and called
// by the second: its "a" is a local, and its depth is only in the first program's
// table. Without the merge the call would look "a" up as a global and fail.
func TestInterpretKeepsTheDepthsOfAnEarlierProgram(t *testing.T) {
	var stdout bytes.Buffer
	interpreter := newInterpreter(&stdout)

	first := interpret(t, interpreter, "var g; { var a = 1; fun f() { return a; } g = f; }")
	second := interpret(t, interpreter, "print g();")

	if first != nil || second != nil {
		t.Fatalf("Interpret errors = %v and %v, want nil and nil", first, second)
	}
	if got, want := stdout.String(), "1\n"; got != want {
		t.Errorf("second program printed %q, want %q", got, want)
	}
}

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
