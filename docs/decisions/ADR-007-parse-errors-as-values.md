# ADR-007: Parse errors are returned as values, one error, carrying the token

Date: 2026-11-10

Status: partly superseded by ADR-017 (chapter 8). Errors are still returned as values
with a token. The parser no longer stops at the first error and `synchronize`
now exists.

## Context

The book's parser throws a `ParseError` exception from `consume` and `primary`,
catches it in `parse()`, and reports it through `Lox.error`, which prints and
sets a global `hadError` flag. ADR-002 already decided that errors in the
user's program are returned as values with line and column, never panics, and
that there is no global state.

## Decision

- Every grammar method returns `(ast.Expr, error)`. After each call that can
  fail the caller does `if err != nil { return nil, err }`, so the error unwinds
  the call stack like the book's exception, but visibly.
- The error type is `*parser.Error{Token token.Token, Message string}`. Line,
  column and lexeme travel as one value. `Error()` prints
  `1:5 Error at '*': Expect expression.`, or `Error at end` for the EOF token,
  whose lexeme is empty.
- The parser stops at the first error. `synchronize` (panic-mode recovery) is
  not written yet, because without statements nothing would call it.
- Methods declare the return type `error`, not `*Error`, and write
  `return nil` on success. A nil `*Error` stored in an `error` is not equal to
  `nil`, which would make every successful parse look like a failure.
- The parser never prints. `run` writes the error to stderr and exits with 65.

## Alternatives considered

- **`panic` and `recover` inside the parser**: shorter code with no error
  checks, but the control flow is hidden and a `recover` can swallow a real bug.
  Go style reserves panic for broken invariants (ADR-005).
- **Flat `Line`, `Column`, `Message` fields like `scanner.Error`**: no new
  concept, but the lexeme for "at 'x'" would be a fourth field, and later stages
  (the resolver in chapter 11) need the token anyway.
- **Collect many errors now with `synchronize`**: better messages for programs
  with several mistakes, but dead code until chapter 8 adds statements.

## Consequences

- Every rule carries an `if err != nil` block. The repetition is the cost of
  visible control flow.
- `scanner.Error` and `parser.Error` are near duplicates with different shapes.
  A third error type (runtime errors in chapter 7) is the point to decide
  whether they share a type.
- Chapter 8 will have to collect errors (`synchronize` and a slice) for the
  parser, as the scanner already does.

## Concept

SE_03 — errors as language design: values for expected failures, panics for
bugs. SE_08 — Data Clumps avoided by passing the token, YAGNI for
`synchronize`.
