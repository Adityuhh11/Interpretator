# ADR-027: the 255 argument and parameter limit is reported, not returned

Date: 2026-11-27

## Context

The book limits calls and functions to 255 arguments or parameters, so that the
bytecode machine in part III can keep a count in one byte. D27 (chapter 8) had
rejected "report the error but keep parsing" because the parser had no list of
errors. Since ADR-017 it has one: `Parser.syntaxErrors`.

## Decision

- `reportIfAtLimit(count, limit, noun)` appends a `*Error` to `p.syntaxErrors`
  when `count` items are already parsed and another starts at the next token.
  Parsing goes on.
- The error names the first token over the limit: 256 arguments give one error
  at the 256th, 257 give two.
- The limits are named constants, `maxCallArguments = 255` and
  `maxParameters = maxCallArguments` (a call must be able to pass one argument
  per parameter).
- The check was written twice first, in `finishCall` and `parameters`, and
  extracted after review (`33822f3`).

## Alternatives considered

- **Return the error like every other syntax error**: the declaration ends at once
  and `synchronize` throws away the rest, so later mistakes in the same statement
  go unreported.
- **No limit**: simpler now, but the limit is part of the language the book
  builds.

## Consequences

- The tree is still built with all the arguments; `Parse` returns the errors
  and no statements.
- The number comes from a later VM, not from anything in Go.

## Concept

SE_03 — recoverable versus fatal errors in a compiler front end. SE_08 — a named
constant instead of a magic number; Duplicate Code found by review, then
Extract Function.
