# ADR-017: The parser recovers per declaration and reports every syntax error

Date: 2026-11-13

## Context

ADR-007 made the parser stop at the first error and postponed `synchronize`,
because without statements nothing would call it. Statements now give the parser
a natural place to recover, and a user fixing a script wants all independent
mistakes at once. The scanner already collects every error with `errors.Join`
(ADR-002). The invalid assignment target (`(a) = 3`) is a separate question: the
book reports it but does not unwind.

## Decision

- `declaration()` is where recovery happens. The rule functions still return the
  first error up the call stack (ADR-007). `declaration()` appends it to
  `Parser.syntaxErrors`, calls `synchronize()` and returns `ok == false`.
- `synchronize()` always consumes one token, then skips until just after a `;`
  or just before a statement keyword (`class fun var for if while print return`).
  Consuming one token guarantees the parse loop makes progress.
- `Parse` returns no statements and `errors.Join` of every `*parser.Error` when
  there is any error, so `errors.As` still finds the type and `Error()` prints
  one error per line in source order.
- An invalid assignment target is an ordinary `*Error` at the `=` token and goes
  through the same recovery, so there is one error path.
- `block()` also uses `declaration()`, so an error inside a block is recovered
  per statement and the block can still close.

## Alternatives considered

- **Keep stopping at the first error**: the simplest, and ADR-007 said so; but
  one run then shows one error.
- **Book's way for the assignment target** (report, do not unwind, keep
  parsing): more accurate, but it needs a second path that records an error
  without returning it.
- **Put recovery in `Parse` only**: an error in a block would skip tokens
  through the closing brace and cascade.

## Consequences

- Known limit, kept as a test: in `{ print 1 }` the error token is the `}`, and
  `synchronize` throws it away, so a second error "Expect '}' after block."
  follows. Panic mode can produce such follow-up errors.
- ADR-007 "one error only" and its "no `synchronize`" are superseded; its
  errors-as-values rule stays. ADR-008 still holds: the loop runs to EOF.
- A `Parser` now has mutable state (`syntaxErrors`), created per `Parse` call, so
  there is still no package-level state.
- `FuzzParse` and `FuzzInterpret` check that recovery terminates.

## Concept

SE_03 — error handling as language design: a compiler's error recovery,
syntax versus runtime errors. SE_10 — a known weakness is documented by a test
that states the current behaviour.
