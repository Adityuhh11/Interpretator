# ADR-031: mistakes the resolver can see are reported before the program runs

Date: 2026-11-27

## Context

Some mistakes show in the source without running anything: a local read in its
own initializer, two variables with one name in one scope, a `return` outside a
function. Chapter 10 found the last one only when the statement was reached
(ADR-024, D40), after earlier statements had already printed.

## Decision

- The resolver collects its errors and keeps walking (D48), like the scanner and
  the parser. `Resolve` returns them joined with `errors.Join`, each a
  `*resolver.Error{Token, Message}` printed as `L:C Error at 'x': message`, the
  same shape as `parser.Error`.
- `main` runs scan, parse and resolve in `analyze`, prints the error and exits 65.
  A stage runs only if the one before succeeded, and the interpreter never runs
  after a resolution error.
- Messages, from the book: "Can't read local variable in its own initializer.",
  "Already a variable with this name in this scope." and "Can't return from
  top-level code.".
- Globals are not tracked, so redeclaring a global stays legal (D30) and
  `var a = a;` at top level fails or succeeds at run time.
- The own-initializer check looks only at the innermost scope. A use inside a
  function body in an initializer is in the function's own newer scope, and it is
  legal, because the body runs after the variable is defined.
- "Inside a function" is a bool, saved and restored around each function body
  (D49). Restoring, not setting to false, keeps the outer body inside a function
  after a nested one ends. Chapter 12 needs more kinds and turns it into a type.
- Beyond the book (D53): "Can't assign to local variable in its own initializer."
  The book checks reads only. The fuzzer found `{var a=a=0;}`, which resolved the
  assignment to a variable that is declared but not defined.
- Behaviour that changes on purpose (D52): `fun f(a) { var a; }` is now an error,
  where chapter 10 allowed it; a top-level `return` is reported at resolution with
  exit 65, where it was a runtime error with exit 70; the pinned scoping leak of
  ADR-028 now prints `global` twice.

## Alternatives considered

- **Stop at the first error:** simpler, but a program with three mistakes would
  need three runs to fix.
- **Keep the run-time check for `return` as well:** two places for one rule, and
  the resolver already covers every case.
- **One shared error type for parser and resolver:** the two types repeat the same
  five lines. Noted as a later refactor, not done now.

## Consequences

- The eval tests that held the old behaviour were moved or flipped, not weakened:
  the top-level return cases and the shared-scope cases went to the resolver tests,
  the scoping-leak test was flipped and renamed, and the end-to-end golden file
  `top_level_return.out` is now exit 65 with empty output.
- The resolver reports in the order it walks, which is source order except that an
  assignment resolves its value before its target.
- Unused local variables (challenge 3) are not reported.

## Concept

SE_03 — static errors versus runtime errors as language design, scope rules.
SE_08 — duplication noted instead of hidden; a rule lives in one place.
SE_10 — behaviour that changes on purpose is recorded with the tests that changed.

## Update 2026-11-29 (chapter 12)

The bool for "inside a function" became a type, as this ADR said it would:
`functionKind` has a kind for methods and one for initializers, and a second type
`classKind` tells whether `this` is legal (ADR-035). Two messages were added, in
the same shape: "Can't use 'this' outside of a class." and "Can't return a value
from an initializer.".
