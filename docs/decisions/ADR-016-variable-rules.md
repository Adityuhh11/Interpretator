# ADR-016: Variable rules: redeclare allowed, no value is nil, assign never creates

Date: 2026-11-13

## Context

A language with variables must decide what `var a;` holds, what `var a` twice
means, and what `a = 1` does when `a` was never declared. These are language
design choices; the book picks one answer for each and says why.

## Decision

- `var a;` holds `nil`. `var a = nil;` holds `nil` too. The lookup uses Go's
  `value, defined := map[name]`, so "defined as nil" and "not defined" stay
  different.
- Declaring a name again in the same scope replaces its value, with no error.
  Declaring it in an inner block shadows the outer one.
- `a = value` changes the nearest scope that has `a`. If no scope has it, it is a
  runtime error. Assignment never creates a variable.
- Reading an undeclared variable is a runtime error, not a syntax error: the
  parser accepts any identifier.
- An assignment is an expression whose value is the assigned value, so
  `a = b = 1` and `print a = 2;` work. It is right-associative.
- An initializer is evaluated before the new variable exists, so
  `var a = a + 1;` in a block reads the outer `a`.

## Alternatives considered

- **Redeclaration is an error**: catches typos, but a script and its re-run
  would behave differently; the book keeps it allowed.
- **Reading a declared-but-unassigned variable is an error** (book challenge 2):
  safer, but needs a marker value for "no value yet". Kept as a stretch.
- **Implicit declaration on first assignment** (Python style): rejected in the
  book's design note; a typo silently creates a variable and shadowing gets
  ambiguous.
- **Undeclared names as a static error**: would break mutually recursive
  functions later, because a body may use a name declared after it.

## Consequences

- A typo in a read or an assignment fails at run time, only when that line runs.
- `var a = 1; var a = 2;` is silent. A linter-style warning would be a separate
  feature.

## Concept

SE_03 — scoping rules and variable lifecycle as language design (explicit versus
implicit declaration), dynamic typing (a variable can change type), nullability.
