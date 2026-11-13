# ADR-015: Scopes are a chain of Environments; the Interpreter holds the current one

Date: 2026-11-13

## Context

Variables need somewhere to live, and a block opens a new scope that can shadow
outer names and disappears at the closing brace. ADR-011 said an `Interpreter`
struct would arrive in chapter 8, when there is state to hold. The book uses a
mutable `environment` field on `Interpreter` and swaps it in `executeBlock` with
`try/finally`.

## Decision

- `eval.Environment` has a `map[string]any` and an `enclosing *Environment`
  (nil for the global one). `NewEnvironment()` makes the global scope,
  `NewEnclosedEnvironment(enclosing)` a nested one.
- `Define` writes only to the innermost scope. `Get` and `Assign` look in the
  current scope, then recurse outward, and return `*RuntimeError` ("Undefined
  variable 'a'.") when no scope has the name. The name is passed as a
  `token.Token`, so the error carries line and column.
- `eval.Interpreter` holds `stdout io.Writer` and `environment *Environment`.
  `Evaluate` became a method (`f02ff10`, a refactoring with no behaviour change)
  because variable reads and assignments need the environment.
- `executeBlock` swaps `i.environment` for a new enclosed one and restores the
  previous one with `defer`, so the restore also happens when a statement fails.
  `Interpret` and `executeBlock` share `executeAll`.

## Alternatives considered

- **Pass the environment as a parameter** (`Evaluate(expr, env)`): no mutable
  field and no swap, a block just passes a child down. The cost is an extra
  parameter on every method. Not chosen to follow the book; it stays an open
  refactoring (Mutable Data).
- **A map of maps copied per block**: shadowing works, but each block would copy
  every variable, and assignment to an outer variable would need write-back.
- **Delete block variables on exit**: breaks shadowing, because deleting `a`
  would also delete the outer `a`.
- **Resolve variables to scope depths in a separate pass**: chapter 11.

## Consequences

- `TestInterpretRestoresTheScopeAfterAFailure` runs two programs on one
  `Interpreter` after a failure inside a block; without the `defer` it fails.
- Lookup walks the chain, so a deep variable costs one map lookup per level.
- Scope is decided at run time by walking the chain. Chapter 11's resolver will
  fix the binding before running and will change this.

## Concept

SE_03 — lexical scope and shadowing, environments as a cactus stack. SE_08 —
Mutable Data as a known smell, with its alternative named. SE_10 — a `defer`
that only matters on the failure path needs its own test.
