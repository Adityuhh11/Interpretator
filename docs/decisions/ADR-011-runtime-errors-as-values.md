# ADR-011: Runtime errors are returned as values; Evaluate is a pure function

Date: 2026-11-12

## Context

The book's evaluator throws a `RuntimeError` exception from deep inside the
tree walk. `interpret` catches it and calls `Lox.runtimeError`, which prints the
message and sets a global `hadRuntimeError` flag; the `Interpreter` is a static
field of `Lox`. ADR-002 and ADR-007 already decided that errors in the user's
program are returned as values with a position, never panics, and that there is
no global state.

## Decision

- `eval.Evaluate(expr ast.Expr) (any, error)` and `eval.Stringify(value any)
  string` are plain functions in package `eval`. There is no `Interpreter`
  struct yet: nothing needs to be held until chapter 8 adds an environment and
  an `io.Writer`.
- The error type is `*eval.RuntimeError{Token token.Token, Message string}`.
  The token is the operator that failed, so the position is where the operator
  stands. `Error()` prints `1:3 Runtime error at '/': Division by zero.`
- A node evaluates its children first, left before right, and only then checks
  their types. An error from a child is returned unchanged, so when two
  operands both fail the left one is reported.
- Each helper declares the return type `error`, not `*RuntimeError`, and builds
  the error where the problem is found (`return nil, &RuntimeError{...}`).
- `Evaluate` panics only on a bug: a nil tree, an unknown node type, or an
  operator the parser can never produce.
- `run` writes the error to stderr, prints nothing to stdout, and exits with 70
  (`exitRuntimeError`). Exit code 65 stays for syntax errors.

## Alternatives considered

- **`panic` and `recover` like the book's exception**: no `if err != nil` after
  every child, but the control flow is hidden and a `recover` can swallow a real
  bug. Chapter 10's `return` will raise the same question; the answer there
  should be argued separately.
- **An `Interpreter` struct now**: it would match the book's shape, but it would
  hold nothing. Chapter 8 introduces it with real state, at the cost of one
  small refactoring.
- **One shared error type for scanner, parser and evaluator**: ADR-007 asked
  this. The three types print different text and belong to different stages, so
  they stay separate.

## Consequences

- Every child evaluation is followed by an `if err != nil` block. The
  repetition is the cost of visible control flow.
- `ast.Print` is no longer used by the program itself. It stays because the
  parser tests use it as their expected-output format (ADR-009).
- Because `Evaluate` is pure, every test goes through the public API: source
  text, the real scanner and parser, then `Evaluate`. No test double is needed.

## Concept

SE_03 — errors as language design: static (syntax) errors versus run-time
errors, values for expected failures, panics for bugs. SE_10 — a pure function
is tested without doubles. SE_08 — YAGNI for the `Interpreter` struct.
