# ADR-009: Parser tests use the real scanner, not hand-built tokens

Date: 2026-11-10

## Context

`Parse` takes `[]token.Token`. A test can build that slice by hand or get it
by scanning a source string. Hand-built tokens need a line, column and lexeme
for every token, and error messages depend on those positions.

## Decision

- Tests call `scanner.Scan(source)` and pass the tokens to `parser.Parse`. The
  expected tree is compared as `ast.Print` text (ADR-005), for example
  `1 - 2 - 3` → `(- (- 1 2) 3)`.
- Test double: none. The scanner is pure, deterministic and does no I/O, so a
  stub would add code and no isolation.
- One case type, `parseCase{name, source, want}`, and two helpers:
  `assertTrees` (want is the printed tree) and `assertErrors` (want is the exact
  error text with position).
- `FuzzParse` feeds the parser whatever the scanner returns for any text,
  including tokens that come back together with scan errors. It checks that
  `Parse` never panics and returns either a printable tree or a `*parser.Error`,
  never both and never neither.

## Alternatives considered

- **Hand-built token slices (solitary tests)**: a parser failure can never be a
  scanner bug, but the tests are long and the positions are written twice.
- **A scanner interface with a fake**: there is only one implementation, so the
  interface would exist only for the test (YAGNI, and AGENTS.md says to define
  interfaces where they are consumed).

## Consequences

- Tests read as source → tree, so the table doubles as documentation of the
  grammar.
- A scanner bug can fail a parser test. The scanner has its own tests and fuzz
  test, so the failure points to a clear next step.
- Position tests (`TestParseErrorPositions`) depend on the scanner's line and
  column counting.

## Concept

SE_10 — sociable versus solitary unit tests, when a test double is not needed,
fuzzing a property. SE_08 — one case type instead of two identical ones.
