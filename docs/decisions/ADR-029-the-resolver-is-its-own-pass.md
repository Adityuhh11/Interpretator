# ADR-029: the resolver is its own pass, a pure function with a side table

Date: 2026-11-27

## Context

Chapter 10 found variables by name at run time, so a function could see a
variable declared after it was written (ADR-028, the "tiny bit of dynamic
scoping"). The cure is to work out, once, before the program runs, which
declaration each variable use refers to. The book does it in a `Resolver` class
that holds the interpreter and calls `interpreter.resolve(expr, depth)` for every
use, so the answer is stored inside the interpreter.

## Decision

- A new package `resolver` with one entry point,
  `Resolve([]ast.Stmt) (map[ast.Expr]int, error)`. It imports `ast` and `token`
  and does not import `eval` (D45). The pipeline in AGENTS.md section 3 gets its
  stage "AST to resolved AST".
- The result is a side table keyed by node pointer (D47): for each use of a local
  variable, how many scopes up its declaration is. It works because every node is
  a pointer (D7) and the tree is never changed. A use of a global is not in the
  table. Only `*ast.Variable` and `*ast.Assign` are keys.
- The state of one run (`scopes`, `locals`, `errs`) is a struct created inside
  `Resolve`, so there is no package-level state.
- `scopes` is a slice used as a stack, one `map[string]bool` per block scope:
  `false` means declared but not yet defined. Globals are not tracked, so they
  stay late bound and two global functions can call each other.
- The walk visits every node once: a function body at its declaration, both
  branches of an `if`, a loop body once. It never runs anything, so it always
  stops.
- Tests (D50) reach the table through a helper that turns it into
  "line:column to depth" using the name token of each use, because a test cannot
  write down node pointers.

## Alternatives considered

- **Methods inside `eval`, like the book:** the resolver and the interpreter
  would depend on each other and could not be tested apart.
- **A `Depth` field written into `Variable` and `Assign`:** no table, but the
  parser's nodes would change after parsing, which breaks the immutable-tree
  convention of D7.
- **Resolve while running, caching the answer:** the first run of a block would
  still see the wrong variable.

## Consequences

- The resolver and `Function.Call` must agree on how many environments a call
  makes: one for the parameters and the body together. Comments in both name
  the other. Chapter 12 adds a scope for `this`, which has to change both.
- The table is only meaningful when `Resolve` returned no error.
- One more stage to fuzz and to cover in the end-to-end tests.

## Concept

SE_03 — static versus dynamic scope, early binding of names, a semantic analysis
pass between parsing and evaluation. SE_08 — single responsibility, a package
boundary that keeps the dependency one way. SE_10 — a pure function is testable
alone.

## Update 2026-11-29 (chapter 12)

The scope for `this` that this ADR expected is in ADR-033: the resolver and
`Function.bind` change together, and they did, in one commit. The scope is added
once, around all the methods of a class, so a method's own scope is one inside it.
