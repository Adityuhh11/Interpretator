# ADR-008: Parse rejects tokens left after the expression

Date: 2026-11-10

Status: superseded by ADR-017 (chapter 8). `Parse` is now a loop over
declarations that runs to EOF, an empty program is valid, and a stray token is
reported as `Expect ';' after expression.`. The rule that nothing may be left
unparsed still holds.

## Context

In the book, `parse()` calls `expression()` and returns its result. It never
checks that the whole input was used, so `1 2` parses as `1` and the `2` is
dropped without a message. The book fixes this in chapter 8 when a program
becomes a list of statements that must end at EOF.

## Decision

After `expression()` succeeds, `Parse` checks that the current token is EOF.
If not, it returns `*parser.Error` at that token with the message
`Expect end of expression.` Syntax errors inside the expression still win,
because the check only runs after a successful parse.

The test was written first and failed with `Parse("1 2") = &{1}`.

## Alternatives considered

- **Keep the book's behaviour until chapter 8**: no extra code now, but the
  program accepts input it did not read, and `run` would print a tree for
  `1 2` as if it were valid.
- **Use `consume(token.EOF, …)`**: `check` returns false at EOF by design, so
  this call can never succeed.

## Consequences

- An empty program is now a syntax error (`1:1 Error at end: Expect
  expression.`, exit 65). Before, `run` printed the EOF token. This is a visible
  behaviour change, committed separately in `ea85897`.
- In chapter 8 the grammar becomes `program → declaration* EOF`, an empty file
  is valid again, and the check moves into that rule. This ADR will then be
  superseded.

## Concept

SE_03 — the language is the set of programs the grammar accepts, and the
implementation must not accept more. SE_10 — a failing test written against the
reference exposed a gap in it.
