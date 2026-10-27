# ADR-002: Scanner reports errors as values with line and column

Date: 2026-10-27

## Context

The book's scanner sets a static `Lox.hadError` flag and prints from inside the
scanner. Go has no good equivalent without package-level mutable state, and
printing from deep inside logic makes it untestable. A bad source program is a
normal input, not a bug, so it must not panic.

## Decision

`Scan` returns `([]token.Token, error)`. Each problem is a `*scanner.Error`
with `Line`, `Column` and `Message`. Scanning continues after an error, and all
errors are merged with `errors.Join` (nil when there are none). The column of a
token is `start - lineStart + 1`, and the position is where the token began.

## Alternatives considered

- **Global `hadError` flag + printing**: matches the book, but is mutable global
  state and cannot be asserted on in tests.
- **Return on the first error**: simpler, but the user fixes one error per run.
- **Panic**: wrong for user input; AGENTS.md forbids it.

## Consequences

- Tests compare error text and use `errors.As` to check the structure.
- The caller decides how to print and which exit code to use.
- Token positions need `startLine`/`startColumn` fields so a multi-line string
  is reported where it began.

## Concept

SE_03 — errors as language design (values vs exceptions). SE_10 — testability
by keeping I/O out of logic.
