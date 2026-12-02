package resolver_test

import (
	"errors"
	"fmt"
	"maps"
	"testing"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/parser"
	"github.com/Adityuhh11/Interpretator/resolver"
	"github.com/Adityuhh11/Interpretator/scanner"
	"github.com/Adityuhh11/Interpretator/token"
)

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

func resolveDepths(t *testing.T, source string) map[string]int {
	t.Helper()
	locals, err := resolver.Resolve(parseProgram(t, source))
	if err != nil {
		t.Fatalf("Resolve(%q) failed: %v", source, err)
	}
	depths := make(map[string]int)
	for expression, depth := range locals {
		var name token.Token
		switch node := expression.(type) {
		case *ast.Variable:
			name = node.Name
		case *ast.Assign:
			name = node.Name
		case *ast.This:
			name = node.Keyword
		case *ast.Super:
			name = node.Keyword
		default:
			t.Fatalf("Resolve(%q) recorded a %T, want a variable use, an assignment, this or super", source, expression)
		}
		depths[fmt.Sprintf("%d:%d", name.Line, name.Column)] = depth
	}
	return depths
}

type depthCase struct {
	name   string
	source string
	want   map[string]int
}

func assertDepths(t *testing.T, tests []depthCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveDepths(t, tt.source)
			if !maps.Equal(got, tt.want) {
				t.Errorf("Resolve(%q) depths = %v, want %v", tt.source, got, tt.want)
			}
		})
	}
}

func TestResolveVariableDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given a global used at top level, records nothing", source: "var a; a;", want: map[string]int{}},
		{name: "given a global used in a block, records nothing", source: "var a; { a; }", want: map[string]int{}},
		{name: "given a name declared nowhere, records nothing", source: "{ a; }", want: map[string]int{}},
		{name: "given a local used in its own scope, depth is 0", source: "{ var a; a; }", want: map[string]int{"1:10": 0}},
		{name: "given a local used one block deeper, depth is 1", source: "{ var a; { a; } }", want: map[string]int{"1:12": 1}},
		{name: "given a local used two blocks deeper, depth is 2", source: "{ var a; { { a; } } }", want: map[string]int{"1:14": 2}},
		{name: "given an inner variable with the same name, the use refers to the inner one", source: "{ var a; { var a; a; } }", want: map[string]int{"1:19": 0}},
		{name: "given a use after an inner block ended, the inner scope is gone", source: "{ var a; { var b; } a; }", want: map[string]int{"1:21": 0}},
		{name: "given a use before the declaration in an outer block, refers to the global", source: "{ { a; } var a; }", want: map[string]int{}},
		{name: "given two uses, records each one at its own position", source: "{ var a; a; a; }", want: map[string]int{"1:10": 0, "1:13": 0}},
		{name: "given an initializer that reads an outer local, depth counts from the inner scope", source: "{ var a; { var b = a; } }", want: map[string]int{"1:20": 1}},
	})
}

func TestResolveReachesVariableUseInEveryNodeKind(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given a use in an expression statement, is recorded", source: "{ var a; a; }", want: map[string]int{"1:10": 0}},
		{name: "given a use in a print, is recorded", source: "{ var a; print a; }", want: map[string]int{"1:16": 0}},
		{name: "given a use in a var initializer, is recorded", source: "{ var a; var b = a; }", want: map[string]int{"1:18": 0}},
		{name: "given a use in an if condition, is recorded", source: "{ var a; if (a) 1; }", want: map[string]int{"1:14": 0}},
		{name: "given a use in an else branch, is recorded", source: "{ var a; if (true) 1; else a; }", want: map[string]int{"1:28": 0}},
		{name: "given a use in a while body, is recorded", source: "{ var a; while (true) a; }", want: map[string]int{"1:23": 0}},
		{name: "given a use in a binary operand, is recorded", source: "{ var a; 1 + a; }", want: map[string]int{"1:14": 0}},
		{name: "given a use in a unary operand, is recorded", source: "{ var a; -a; }", want: map[string]int{"1:11": 0}},
		{name: "given a use in a grouping, is recorded", source: "{ var a; (a); }", want: map[string]int{"1:11": 0}},
		{name: "given a use in a logical operand, is recorded", source: "{ var a; true and a; }", want: map[string]int{"1:19": 0}},
		{name: "given a use as a callee, is recorded", source: "{ var f; f(); }", want: map[string]int{"1:10": 0}},
		{name: "given a use as a call argument, is recorded", source: "{ var a; f(a); }", want: map[string]int{"1:12": 0}},
	})
}

func TestResolveAssignmentDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given an assignment to a local in its own scope, depth is 0", source: "{ var a; a = 1; }", want: map[string]int{"1:10": 0}},
		{name: "given an assignment to a local one block deeper, depth is 1", source: "{ var a; { a = 1; } }", want: map[string]int{"1:12": 1}},
		{name: "given an assignment to a global, records nothing", source: "var a; { a = 1; }", want: map[string]int{}},
		{name: "given a value that reads a local, records both the target and the read", source: "{ var a; var b; b = a; }", want: map[string]int{"1:17": 0, "1:21": 0}},
		{name: "given a value read from an outer scope, depth counts from where it is written", source: "{ var a; { var b; b = a; } }", want: map[string]int{"1:19": 0, "1:23": 1}},
		{name: "given a chain of assignments, records each target", source: "{ var a; var b; a = b = 1; }", want: map[string]int{"1:17": 0, "1:21": 0}},
	})
}

func TestResolveFunctionDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given a parameter read in the body, depth is 0", source: "fun f(a) { a; }", want: map[string]int{"1:12": 0}},
		{name: "given a local of the body read in the body, depth is 0", source: "fun f() { var a; a; }", want: map[string]int{"1:18": 0}},
		{name: "given a parameter read in a block of the body, depth is 1", source: "fun f(a) { { a; } }", want: map[string]int{"1:14": 1}},
		{name: "given a local of the enclosing block read in the body, depth counts the function scope", source: "{ var a; fun f() { a; } }", want: map[string]int{"1:20": 1}},
		{name: "given a parameter with the name of an outer local, the use refers to the parameter", source: "{ var a; { fun f(a) { a; } } }", want: map[string]int{"1:23": 0}},
		{name: "given a local function that calls itself, finds its own name one scope out", source: "{ fun f() { f(); } }", want: map[string]int{"1:13": 1}},
		{name: "given a use in a return value, is recorded", source: "{ var a; fun f() { return a; } }", want: map[string]int{"1:27": 1}},
		{name: "given a global read in a global function, records nothing", source: "var a; fun f() { a; }", want: map[string]int{}},
		{name: "given a parameter name used after the function, refers to the global", source: "fun f(a) {} { a; }", want: map[string]int{}},
	})
}

func TestResolveFunctionIgnoresVariableDeclaredAfterIt(t *testing.T) {
	assertDepths(t, []depthCase{
		{
			name:   "given a variable declared after the function in the same block, the function's use stays global",
			source: `var a = "global"; { fun showA() { print a; } showA(); var a = "block"; showA(); }`,
			want:   map[string]int{"1:46": 0, "1:72": 0},
		},
	})
}

func resolveErrorText(t *testing.T, source string) string {
	t.Helper()
	_, err := resolver.Resolve(parseProgram(t, source))
	if err == nil {
		return ""
	}
	return err.Error()
}

type errorCase struct {
	name      string
	source    string
	wantError string
}

func assertErrors(t *testing.T, tests []errorCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveErrorText(t, tt.source); got != tt.wantError {
				t.Errorf("Resolve(%q) error = %q, want %q", tt.source, got, tt.wantError)
			}
		})
	}
}

func TestResolveReadOfLocalInItsOwnInitializer(t *testing.T) {
	const message = "Can't read local variable in its own initializer."
	assertErrors(t, []errorCase{
		{name: "given a local read in its own initializer, reports it at the name", source: "{ var a = a; }", wantError: "1:11 Error at 'a': " + message},
		{name: "given the read inside a larger expression, still reports it", source: "{ var a = a + 1; }", wantError: "1:11 Error at 'a': " + message},
		{name: "given the read as a call argument, still reports it", source: "{ var a = f(a); }", wantError: "1:13 Error at 'a': " + message},
		{name: "given an outer variable with the same name, still reports it", source: "var a = 1; { var a = a; }", wantError: "1:22 Error at 'a': " + message},
		{name: "given two such declarations, reports both and keeps walking", source: "{ var a = a; var b = b; }", wantError: "1:11 Error at 'a': " + message + "\n1:22 Error at 'b': " + message},
		{name: "given a global read in its own initializer, is not an error", source: "var a = a;", wantError: ""},
		{name: "given a local initialized from another local, is not an error", source: "{ var a = 1; var b = a; }", wantError: ""},
		{name: "given an inner variable initialized from the outer one, is not an error", source: "{ var a; { var b = a; } }", wantError: ""},
		{name: "given a local function that calls itself, is not an error", source: "{ fun f() { f(); } }", wantError: ""},
	})
}

func TestResolveDuplicateNameInOneScope(t *testing.T) {
	const message = "Already a variable with this name in this scope."
	assertErrors(t, []errorCase{
		{name: "given two vars with one name in a block, reports the second", source: "{ var a; var a; }", wantError: "1:14 Error at 'a': " + message},
		{name: "given a var and a function with one name in a block, reports the function", source: "{ var f; fun f() {} }", wantError: "1:14 Error at 'f': " + message},
		{name: "given two local functions with one name, reports the second", source: "{ fun f() {} fun f() {} }", wantError: "1:18 Error at 'f': " + message},
		{name: "given two parameters with one name, reports the second", source: "fun f(a, a) {}", wantError: "1:10 Error at 'a': " + message},
		{name: "given a local with a parameter's name, reports the local", source: "fun f(a) { var a; }", wantError: "1:16 Error at 'a': " + message},
		{name: "given three declarations, reports the second and the third", source: "{ var a; var a; var a; }", wantError: "1:14 Error at 'a': " + message + "\n1:21 Error at 'a': " + message},
		{name: "given a global declared twice, is not an error", source: "var a; var a;", wantError: ""},
		{name: "given a global function declared twice, is not an error", source: "fun f() {} fun f() {}", wantError: ""},
		{name: "given an inner block that reuses a name, is not an error", source: "{ var a; { var a; } }", wantError: ""},
		{name: "given two sibling blocks that use one name, is not an error", source: "{ { var a; } { var a; } }", wantError: ""},
		{name: "given two functions with the same parameter name, is not an error", source: "fun f(a) {} fun g(a) {}", wantError: ""},
		{name: "given a local with the name of a global, is not an error", source: "var a; { var a; }", wantError: ""},
	})
}

func TestResolveReturnOutsideAFunction(t *testing.T) {
	const message = "Can't return from top-level code."
	assertErrors(t, []errorCase{
		{name: "given a bare return at top level, reports it", source: "return;", wantError: "1:1 Error at 'return': " + message},
		{name: "given a return with a value at top level, reports it", source: "return 1;", wantError: "1:1 Error at 'return': " + message},
		{name: "given a return in a top-level block, reports it", source: "{ return; }", wantError: "1:3 Error at 'return': " + message},
		{name: "given a return in a top-level if, reports it", source: "if (true) return;", wantError: "1:11 Error at 'return': " + message},
		{name: "given a return in a top-level loop, reports it", source: "while (true) return;", wantError: "1:14 Error at 'return': " + message},
		{name: "given a return after a function ended, reports it", source: "fun f() {} return;", wantError: "1:12 Error at 'return': " + message},
		{name: "given two top-level returns, reports both", source: "return; return;", wantError: "1:1 Error at 'return': " + message + "\n1:9 Error at 'return': " + message},
		{name: "given a return in a function, is not an error", source: "fun f() { return 1; }", wantError: ""},
		{name: "given a return in a block of a function, is not an error", source: "fun f() { { return; } }", wantError: ""},
		{name: "given a return in a function inside a block, is not an error", source: "{ fun f() { return; } }", wantError: ""},
		{name: "given a return after a nested function ended, is still inside the outer one", source: "fun f() { fun g() {} return 1; }", wantError: ""},
	})
}

func TestResolveAssignmentToLocalInItsOwnInitializer(t *testing.T) {
	const message = "Can't assign to local variable in its own initializer."
	assertErrors(t, []errorCase{
		{name: "given an assignment to a local in its own initializer, reports it at the name", source: "{ var a = a = 0; }", wantError: "1:11 Error at 'a': " + message},
		{name: "given the assignment inside a larger expression, still reports it", source: "{ var a = (a = 1) + 1; }", wantError: "1:12 Error at 'a': " + message},
		{name: "given the assignment as a call argument, still reports it", source: "{ var a = f(a = 1); }", wantError: "1:13 Error at 'a': " + message},
		{name: "given an assignment to a global in its own initializer, is not an error", source: "var a = a = 1;", wantError: ""},
		{name: "given an assignment to another local in the initializer, is not an error", source: "{ var a; var b = a = 1; }", wantError: ""},
		{name: "given an assignment after the declaration, is not an error", source: "{ var a = 1; a = 2; }", wantError: ""},
	})
}

func TestResolveClassDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given a method that reads a local around the class, finds it two scopes out", source: "{ var a = 1; class A { f() { print a; } } }", want: map[string]int{"1:36": 2}},
		{name: "given a method parameter, finds it in the method's own scope", source: "class A { f(p) { print p; } }", want: map[string]int{"1:24": 0}},
		{name: "given a local class read inside its own method, finds it two scopes out", source: "{ class A { f() { return A; } } }", want: map[string]int{"1:26": 2}},
		{name: "given a local class read after its declaration, finds it in the same scope", source: "{ class A {} print A; }", want: map[string]int{"1:20": 0}},
		{name: "given a method that reads a global, leaves it out of the table", source: "var g = 1; class A { f() { print g; } }", want: map[string]int{}},
		{name: "given a parameter of one method read in another, does not find it", source: "class A { f(p) {} g() { print p; } }", want: map[string]int{}},
	})
}

func TestResolveClassErrors(t *testing.T) {
	const duplicate = "Already a variable with this name in this scope."
	assertErrors(t, []errorCase{
		{name: "given two local classes with one name, reports the second", source: "{ class A {} class A {} }", wantError: "1:20 Error at 'A': " + duplicate},
		{name: "given a local var and a local class with one name, reports the class", source: "{ var A; class A {} }", wantError: "1:16 Error at 'A': " + duplicate},
		{name: "given two parameters of a method with one name, reports the second", source: "class A { f(a, a) {} }", wantError: "1:16 Error at 'a': " + duplicate},
		{name: "given a local with a parameter's name in a method, reports the local", source: "class A { f(a) { var a; } }", wantError: "1:22 Error at 'a': " + duplicate},
		{name: "given a return after a class, reports it as top-level code again", source: "class A { f() {} } return;", wantError: "1:20 Error at 'return': Can't return from top-level code."},
		{name: "given a global class declared twice, is not an error", source: "class A {} class A {}", wantError: ""},
		{name: "given a return with a value in a method, is not an error", source: "class A { f() { return 1; } }", wantError: ""},
		{name: "given the same parameter name in two methods, is not an error", source: "class A { f(a) {} g(a) {} }", wantError: ""},
		{name: "given a global class read inside its own method, is not an error", source: "class A { f() { return A; } }", wantError: ""},
	})
}

func TestResolveWalksEveryNodeKind(t *testing.T) {
	const source = `
var a = 1;
fun f(p) { return p; }
{
  print a;
  if (a) print -a; else print "no";
  while (a < 2) a = a + 1;
  f((a and true) or nil);
  a.field = a.field;
}
class C { m(q) { return q; } }
`
	if _, err := resolver.Resolve(parseProgram(t, source)); err != nil {
		t.Errorf("Resolve(%q) error = %v, want nil", source, err)
	}
}

func TestResolvePanicsOnUnknownNode(t *testing.T) {
	tests := []struct {
		name       string
		statements []ast.Stmt
	}{
		{name: "given a nil statement, panics", statements: []ast.Stmt{nil}},
		{name: "given a statement with a nil expression, panics", statements: []ast.Stmt{&ast.PrintStmt{}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("Resolve did not panic")
				}
			}()

			_, _ = resolver.Resolve(tt.statements)
		})
	}
}

func FuzzResolve(f *testing.F) {
	seeds := []string{
		"", "var a = 1; print a;", "{ var a = 1; { print a; } }", "{ var a = a; }", "{ var a; var a; }",
		"return;", "{ return 1; }", "fun f(a, a) {}", "fun f(a) { var a; }", "fun f() { return f; }",
		"{ fun f() { f(); } }", "{ fun f() { g(); } fun g() { f(); } }", "fun f(a) { fun g() { return a; } return g; }",
		"var a = 1; fun f() { a = 2; } f();", "while (true) { var a = 1; a = a + 1; }",
		"for (var i = 0; i < 3; i = i + 1) { fun g() { print i; } g(); }",
		"if (true) { var a = 1; } else { var a = 2; } print a;", "print a and b or c;", "f(g(h(1)))(2);",
		"{ { { { var a; { a = 1; } } } } }", "fun f() { fun g() { fun h() { return h; } } }",
		"var a = \"global\"; { fun showA() { print a; } showA(); var a = \"block\"; showA(); }",
		"{ var a = 1; var b = a; var a = b; }", "return; return;", "{var a=a=0;}",
		"class A {}", "{ class A {} class A {} }", "class A { f() { return A; } }", "{ class A { f() { return A; } } }",
		"class A { init() { return; } }", "class A { init() { return 1; } }", "class A { f() { return this; } }",
		"this;", "fun f() { this; }", "class A { f() { fun g() { return this; } return g; } }",
		"class A { f() { class B { g() { return this; } } return this; } }", "{ var a = 1; class A { f() { print a; print this; } } }",
		"var a; a.b = a.c;", "{ var a = a.b; }", "{ var a = q.x = a; }", "class A { f(a, a) {} }", "class A { init() { fun g() { return 1; } } }",
		"class A {} class B < A {}", "class A < A {}", "{ class A < A {} }", "class A < B {}", "class A < B {} class B < A {}", "{ var A = 1; class B < A {} }",
		"class A {} class B < A { f() { super.f(); } }", "class A { f() { super.f(); } }", "super.f();", "fun f() { super.f(); }",
		"class A {} class B < A { init() { super.init(); return; } }", "class A {} class B < A { init() { return 1; } }",
		"{ class A {} class B < A { f() { fun g() { return super.f; } return g; } } }",
		"class A {} class B < A { f() { class C { g() { super.g(); } } } }", "class A {} class B < A { f() { class C < A { g() { super.g(); } } super.f(); } }",
		"{ var a = 1; class A {} class B < A { f() { print a; print this; super.f(); } } }", "class A {} class B < A { f() { return super; } }",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source string) {
		tokens, _ := scanner.Scan(source)
		statements, err := parser.Parse(tokens)
		if err != nil {
			return
		}

		_, err = resolver.Resolve(statements)

		if err == nil {
			return
		}
		if _, isResolutionError := errors.AsType[*resolver.Error](err); !isResolutionError {
			t.Fatalf("Resolve(%q) error = %v, want nil or *resolver.Error values", source, err)
		}
	})
}

func TestResolveProperties(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given a get on a local, finds the local", source: "{ var a; print a.b; }", want: map[string]int{"1:16": 0}},
		{name: "given a set on a local from an inner block, finds it one scope out", source: "{ var a; { a.x = 1; } }", want: map[string]int{"1:12": 1}},
		{name: "given a set, resolves both the object and the value", source: "{ var o; var v = 1; { o.x = v; } }", want: map[string]int{"1:23": 1, "1:29": 1}},
		{name: "given a property named like a local, does not resolve the name", source: "{ var a; { var b; print a.b.c; } }", want: map[string]int{"1:25": 1}},
		{name: "given a property named like a local and a global object, records nothing", source: "var a; { var b; print a.b; }", want: map[string]int{}},
	})
}

func TestResolvePropertiesInTheirOwnInitializer(t *testing.T) {
	const message = "Can't read local variable in its own initializer."
	assertErrors(t, []errorCase{
		{name: "given a get on a local in its own initializer, reports it at the name", source: "{ var a = a.b; }", wantError: "1:11 Error at 'a': " + message},
		{name: "given the local as the value of a set in its own initializer, reports it", source: "{ var a = q.x = a; }", wantError: "1:17 Error at 'a': " + message},
		{name: "given a get on a global in its own initializer, is not an error", source: "var a = a.b;", wantError: ""},
		{name: "given a get on another local in an initializer, is not an error", source: "{ var a; var b = a.c; }", wantError: ""},
	})
}

func TestResolveThisOutsideAClass(t *testing.T) {
	const message = "Can't use 'this' outside of a class."
	assertErrors(t, []errorCase{
		{name: "given this at top level, reports it at the keyword", source: "this;", wantError: "1:1 Error at 'this': " + message},
		{name: "given this in a print at top level, reports it", source: "print this;", wantError: "1:7 Error at 'this': " + message},
		{name: "given this in a plain function, reports it", source: "fun f() { return this; }", wantError: "1:18 Error at 'this': " + message},
		{name: "given this after a class ended, reports it", source: "class A { f() {} } print this;", wantError: "1:26 Error at 'this': " + message},
		{name: "given this after a function that follows a class, reports it", source: "class A { f() {} } fun g() { this; }", wantError: "1:30 Error at 'this': " + message},
		{name: "given this after a class that was inside a method and after the outer class, reports it", source: "class A { f() { class B { g() {} } } } this;", wantError: "1:40 Error at 'this': " + message},
		{name: "given two uses outside a class, reports both", source: "this; this;", wantError: "1:1 Error at 'this': " + message + "\n1:7 Error at 'this': " + message},
		{name: "given this in a method, is not an error", source: "class A { f() { print this; } }", wantError: ""},
		{name: "given this in a function inside a method, is not an error", source: "class A { f() { fun g() { print this; } } }", wantError: ""},
		{name: "given this in a method of a class inside a method, is not an error", source: "class A { f() { class B { g() { print this; } } } }", wantError: ""},
		{name: "given this after an inner class ended, still inside the outer method", source: "class A { f() { class B {} print this; } }", wantError: ""},
	})
}

func TestResolveThisDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given this in a method body, finds it one scope out", source: "class A { f() { print this; } }", want: map[string]int{"1:23": 1}},
		{name: "given this in a function inside a method, finds it two scopes out", source: "class A { f() { fun g() { print this; } } }", want: map[string]int{"1:33": 2}},
		{name: "given a parameter and this, finds the parameter in the method scope and this one out", source: "class A { f(p) { print p; print this; } }", want: map[string]int{"1:24": 0, "1:33": 1}},
		{name: "given this twice, resolves both uses", source: "class A { f() { print this; print this; } }", want: map[string]int{"1:23": 1, "1:35": 1}},
		{name: "given a local around the class and this, finds the local two scopes out and this one", source: "{ var a = 1; class A { f() { print a; print this; } } }", want: map[string]int{"1:36": 2, "1:45": 1}},
	})
}

func TestResolveReturnValueInAnInitializer(t *testing.T) {
	const message = "Can't return a value from an initializer."
	assertErrors(t, []errorCase{
		{name: "given a return with a value in init, reports it at the keyword", source: "class A { init() { return 1; } }", wantError: "1:20 Error at 'return': " + message},
		{name: "given a return with a value in an if inside init, reports it", source: "class A { init() { if (true) return 1; } }", wantError: "1:30 Error at 'return': " + message},
		{name: "given the init of a class inside a method, reports it", source: "class A { f() { class B { init() { return 1; } } } }", wantError: "1:36 Error at 'return': " + message},
		{name: "given two returns with a value in init, reports both", source: "class A { init() { return 1; return 2; } }", wantError: "1:20 Error at 'return': " + message + "\n1:30 Error at 'return': " + message},
		{name: "given a bare return in init, is not an error", source: "class A { init() { return; } }", wantError: ""},
		{name: "given an init without return, is not an error", source: "class A { init() { print 1; } }", wantError: ""},
		{name: "given a return with a value in another method, is not an error", source: "class A { f() { return 1; } }", wantError: ""},
		{name: "given a return with a value in a function named init, is not an error", source: "fun init() { return 1; }", wantError: ""},
		{name: "given a return with a value in a function inside init, is not an error", source: "class A { init() { fun f() { return 1; } } }", wantError: ""},
		{name: "given a return with a value in a method after init, is not an error", source: "class A { init() { return; } f() { return 1; } }", wantError: ""},
	})
}

func TestResolveSuperclassDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given a local superclass in the same scope, finds it there", source: "{ class A {} class B < A {} }", want: map[string]int{"1:24": 0}},
		{name: "given a local superclass one block further out, finds it one scope out", source: "{ class A {} { class B < A {} } }", want: map[string]int{"1:26": 1}},
		{name: "given a local variable as superclass, resolves it like any variable", source: "{ var A = 1; class B < A {} }", want: map[string]int{"1:24": 0}},
		{name: "given a global superclass, leaves it out of the table", source: "class A {} class B < A {}", want: map[string]int{}},
	})
}

func TestResolveSuperclassErrors(t *testing.T) {
	const itself = "A class can't inherit from itself."
	assertErrors(t, []errorCase{
		{name: "given a global class that names itself, reports the superclass", source: "class A < A {}", wantError: "1:11 Error at 'A': " + itself},
		{name: "given a local class that names itself, reports the superclass", source: "{ class A < A {} }", wantError: "1:13 Error at 'A': " + itself},
		{name: "given a class and a subclass of another name, is not an error", source: "class A {} class B < A {}", wantError: ""},
		{name: "given a local subclass of another local class, is not an error", source: "{ class A {} class B < A {} }", wantError: ""},
		{name: "given names that differ only in case, is not an error", source: "class A < a {}", wantError: ""},
		{name: "given two classes naming each other, is not an error here because the first one fails at run time", source: "class A < B {} class B < A {}", wantError: ""},
	})
}

func TestResolveSuperDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given super in a method body, finds it two scopes out", source: "class A {} class B < A { f() { super.f(); } }", want: map[string]int{"1:32": 2}},
		{name: "given super in a function inside a method, finds it three scopes out", source: "class A {} class B < A { f() { fun g() { super.f(); } } }", want: map[string]int{"1:42": 3}},
		{name: "given a local around a subclass, finds it three scopes out, and the local superclass in its own scope", source: "{ var a = 1; class A {} class B < A { f() { print a; } } }", want: map[string]int{"1:35": 0, "1:51": 3}},
		{name: "given this in a subclass method, still finds it one scope out", source: "class A {} class B < A { f() { print this; } }", want: map[string]int{"1:38": 1}},
		{name: "given a parameter, super and this, finds each in its own scope", source: "class A {} class B < A { f(p) { print p; super.f(p); print this; } }", want: map[string]int{"1:39": 0, "1:50": 0, "1:42": 2, "1:60": 1}},
	})
}

func TestResolveSuperErrors(t *testing.T) {
	const outside = "Can't use 'super' outside of a class."
	const noSuperclass = "Can't use 'super' in a class with no superclass."
	assertErrors(t, []errorCase{
		{name: "given super at top level, reports it as outside of a class", source: "super.f();", wantError: "1:1 Error at 'super': " + outside},
		{name: "given super in a plain function, reports it as outside of a class", source: "fun f() { super.g(); }", wantError: "1:11 Error at 'super': " + outside},
		{name: "given super after a subclass ended, reports it as outside of a class", source: "class A {} class B < A {} super.f();", wantError: "1:27 Error at 'super': " + outside},
		{name: "given two uses outside a class, reports both", source: "super.f(); super.g();", wantError: "1:1 Error at 'super': " + outside + "\n1:12 Error at 'super': " + outside},
		{name: "given super in a class without superclass, reports the missing superclass", source: "class A { f() { super.f(); } }", wantError: "1:17 Error at 'super': " + noSuperclass},
		{name: "given super in a plain class after a subclass, reports the missing superclass", source: "class A {} class B < A {} class C { f() { super.f(); } }", wantError: "1:43 Error at 'super': " + noSuperclass},
		{name: "given super in a plain class inside a subclass method, reports the missing superclass", source: "class A {} class B < A { f() { class C { g() { super.g(); } } } }", wantError: "1:48 Error at 'super': " + noSuperclass},
		{name: "given super in a subclass method, is not an error", source: "class A {} class B < A { f() { super.f(); } }", wantError: ""},
		{name: "given super in a function inside a subclass method, is not an error", source: "class A {} class B < A { f() { fun g() { super.f(); } } }", wantError: ""},
		{name: "given super in an initializer of a subclass, is not an error", source: "class A {} class B < A { init() { super.init(); } }", wantError: ""},
		{name: "given super after an inner plain class ended, is still inside the subclass method", source: "class A {} class B < A { f() { class C {} super.f(); } }", wantError: ""},
		{name: "given a local subclass, is not an error", source: "{ class A {} class B < A { f() { super.f(); } } }", wantError: ""},
	})
}

func TestResolveLambdaDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{name: "given a local of the enclosing block, reaches it one scope up", source: "{ var a = 1; var f = fun () { return a; }; }", want: map[string]int{"1:38": 1}},
		{name: "given a parameter of the lambda, finds it in the lambda's own scope", source: "{ var a = 1; var f = fun (a) { return a; }; }", want: map[string]int{"1:39": 0}},
		{name: "given a lambda in a function, reaches the function's parameter one scope up", source: "fun f(p) { return fun (q) { return p + q; }; }", want: map[string]int{"1:36": 1, "1:40": 0}},
		{name: "given a lambda that reads its own variable, reaches it in the enclosing block", source: "{ var f = fun (n) { return f(n); }; }", want: map[string]int{"1:28": 1, "1:30": 0}},
		{name: "given a global read in a lambda, records no depth", source: "var a = 1; var f = fun () { return a; };", want: map[string]int{}},
		{name: "given this in a lambda in a method, reaches the instance two scopes up", source: "class A { m() { return fun () { return this; }; } }", want: map[string]int{"1:40": 2}},
	})
}

func TestResolveLambdaErrors(t *testing.T) {
	assertErrors(t, []errorCase{
		{name: "given a return with a value in a lambda, is not an error", source: "var f = fun () { return 1; };", wantError: ""},
		{name: "given a return at top level after a lambda, reports it", source: "var f = fun () {}; return;", wantError: "1:20 Error at 'return': Can't return from top-level code."},
		{name: "given a repeated parameter name, reports the second", source: "var f = fun (a, a) {};", wantError: "1:17 Error at 'a': Already a variable with this name in this scope."},
		{name: "given a lambda that reads its own variable, is not an error because the read is in a nested function", source: "{ var f = fun (n) { return f(n); }; }", wantError: ""},
		{name: "given a local read in its own initializer outside a lambda, still reports it", source: "{ var a = a + fun () {}; }", wantError: "1:11 Error at 'a': Can't read local variable in its own initializer."},
		{name: "given this in a lambda outside a class, reports it", source: "fun f() { return fun () { return this; }; }", wantError: "1:34 Error at 'this': Can't use 'this' outside of a class."},
		{name: "given a lambda with a return value inside an initializer, is not an error", source: "class A { init() { var f = fun () { return 1; }; } }", wantError: ""},
		{name: "given an initializer that returns a lambda, reports the value", source: "class A { init() { return fun () { return 1; }; } }", wantError: "1:20 Error at 'return': Can't return a value from an initializer."},
	})
}

func TestResolveListDepth(t *testing.T) {
	assertDepths(t, []depthCase{
		{
			name:   "given variables inside a list literal and a subscript, resolves each use",
			source: "{ var a = 1; { var xs = [a, a]; print xs[a]; } }",
			want:   map[string]int{"1:26": 1, "1:29": 1, "1:39": 0, "1:42": 1},
		},
		{name: "given a list of lists, resolves the variables of the inner list", source: "{ var a = 1; { print [[a]]; } }", want: map[string]int{"1:25": 1}},
		{name: "given a lambda inside a list, resolves its variables as in any lambda", source: "{ var a = 1; print [fun () { return a; }]; }", want: map[string]int{"1:37": 1}},
		{name: "given globals in a list and a subscript, records no depth", source: "var a = 1; var xs = [a]; print xs[a];", want: map[string]int{}},
	})
}

func TestResolveListErrors(t *testing.T) {
	const message = "Can't read local variable in its own initializer."
	assertErrors(t, []errorCase{
		{name: "given a local read in a list in its own initializer, reports it", source: "{ var a = [a]; }", wantError: "1:12 Error at 'a': " + message},
		{name: "given a local read in a subscript in its own initializer, reports it", source: "{ var a = [1][a]; }", wantError: "1:15 Error at 'a': " + message},
		{name: "given a local read in the indexed object in its own initializer, reports it", source: "{ var a = a[0]; }", wantError: "1:11 Error at 'a': " + message},
		{name: "given a list that does not read its own variable, is not an error", source: "{ var a = [1]; var b = [a, a[0]]; }", wantError: ""},
		{name: "given a return in a lambda in a list at top level, is not an error", source: "var xs = [fun () { return 1; }];", wantError: ""},
	})
}
