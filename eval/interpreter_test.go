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

// The Interpreter tests are sociable like the parser tests (ADR-009): a source string
// goes through the real scanner and parser, then Interpret runs it. Stdout is a
// fake: an in-memory bytes.Buffer that records what the program printed.

// stubClock is a stub, a test double that gives the same canned answer every
// time: a clock that always reads at. It is what lets a test check clock() with
// an exact number (ADR-026).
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

// Exercise 8.4 (ADR-018). A failed write is not the user's mistake, so it must not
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
// GetAt or AssignAt (ADR-030), so this run checks that agreement for blocks.
//
// Programs with a while, for, fun or class are skipped (ADR-022, ADR-025). "while (true) {}" is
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

// Exercise 9.6 (ADR-021). The dangling else binds to the nearest if, and that shows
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

// Exercise 9.10. The parser rewrites for into blocks and a while loop (ADR-020), so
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
