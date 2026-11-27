package resolver_test

import (
	"testing"

	"github.com/Adityuhh11/Interpretator/ast"
	"github.com/Adityuhh11/Interpretator/parser"
	"github.com/Adityuhh11/Interpretator/resolver"
	"github.com/Adityuhh11/Interpretator/scanner"
)

// The resolver tests are sociable like the parser and interpreter tests (D15): a
// source string goes through the real scanner and parser, then Resolve runs on
// the tree. Nothing is faked.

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

// Exercise 11.2. One program with every kind of statement and expression the
// parser can make. Resolve has to walk into all of them without failing; whether
// each variable use gets the right depth is what the tests below check.
func TestResolveWalksEveryNodeKind(t *testing.T) {
	const source = `
var a = 1;
fun f(p) { return p; }
{
  print a;
  if (a) print -a; else print "no";
  while (a < 2) a = a + 1;
  f((a and true) or nil);
}
`
	if _, err := resolver.Resolve(parseProgram(t, source)); err != nil {
		t.Errorf("Resolve(%q) error = %v, want nil", source, err)
	}
}

// Exercise 11.2. A node type the resolver does not know is a bug in our code,
// never the user's program (ADR-005), so Resolve must fail loudly. The nil
// expression is a PrintStmt whose expression was never filled in.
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
