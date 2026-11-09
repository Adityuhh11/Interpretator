# ADR-005: The printer is a pure function and an unknown node panics

Date: 2026-11-06

## Context

The book adds an `AstPrinter` that turns a tree into prefix notation such as
`(* (- 123) (group 45.67))`. The parser tests in chapter 6 need a readable way
to say what tree a piece of source should produce. A type switch over `Expr`
also needs a decision for a node it does not know, for example a nil `Expr` or
a node type added later without updating the switch.

## Decision

- `ast.Print(expr Expr) string` is a pure function in package `ast`. It takes
  the tree and returns text, and does no I/O.
- Parser tests compare `Print` output strings instead of whole struct trees.
- An unknown node makes `Print` panic with a message that names the type. It is
  a programmer error, not a mistake in the user's source program, so it is not
  returned as a `*scanner.Error`-style value.

## Alternatives considered

- **Compare struct trees with `reflect.DeepEqual`**: exact, but verbose and the
  failure output is unreadable.
- **Return `(string, error)` for unknown nodes**: every caller would handle an
  error that can only come from a bug, and the user could do nothing about it.
- **Return an empty string or a placeholder**: hides the bug and passes tests
  that should fail.

## Consequences

- Tests in chapter 6 stay short and read like the language.
- A forgotten switch case surfaces on the first test run as a panic naming the
  missing type.
- The rule is narrow: panic only for broken internal invariants. Anything caused
  by the user's program stays a returned value with line and column (ADR-002).

## Concept

SE_03 — errors as language design: exceptions for bugs, values for expected
failures. SE_10 — readable assertions and failing loudly. SE_08 — a pure
function is easy to test and has no hidden dependencies.
