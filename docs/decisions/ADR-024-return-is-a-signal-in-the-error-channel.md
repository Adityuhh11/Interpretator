# ADR-024: `return` unwinds as a signal in the error channel

Date: 2026-11-27

## Context

`return` can sit deep inside ifs, loops and blocks, and the tree walker must
leave all of them at once and hand the value to the call. The book throws an
exception for this. In this project errors are values (ADR-011) and every
`execute` method already returns its error to the caller immediately.

## Decision

- `executeReturn` evaluates the value, if there is one, and returns a
  `*returnSignal{keyword, value}` as an `error`. The if, while and block code
  passes it up unchanged, and `executeBlock`'s deferred restore puts the scope
  back on the way out.
- `Function.Call` stops it with `errors.As` and returns its value. A body that
  ends without `return` gives nil, the same as a bare `return;`.
- A signal that reaches `Interpret` was written outside any function. `Interpret`
  turns it into a `*RuntimeError` "Can't return from top-level code." at the
  `return` token (D40). This is a stand-in: chapter 11's resolver rejects it
  before the program runs, and the conversion goes away.
- A failing return value (`return -nil;`) is an ordinary error and sends no signal.

## Alternatives considered

- **`panic` and `recover`** (the book's exception): a second control-flow
  mechanism next to errors, slower, and the unwinding is invisible in the code.
- **`execute` returns `(completion, error)`**: keeps non-errors out of the error
  channel, but every `execute` signature and caller changes. It is the likely
  refactor when `break` (D37) arrives.
- **The parser counts function depth** and rejects a stray `return` now: a
  static check, but chapter 11 builds the same check in the resolver.

## Consequences

- A non-error travels in the error channel: code that inspects errors must know
  about `*returnSignal`. Today only `Function.Call` and `Interpret` do.
- `returnSignal.Error()` is the user-facing text for the top-level case, which
  couples the two until chapter 11 removes it.
- `break` can use the same mechanism.

## Concept

SE_03 — control flow in a tree walker, exceptions versus return values, errors
as language design. SE_08 — the smallest change that works, with its known smell
written down.

## Update 2026-11-27 (chapter 11)

The stand-in of D40 is gone. The resolver rejects a `return` outside a function
before the program runs (ADR-031), so `Interpret` no longer converts a stray
signal into "Can't return from top-level code." and `returnSignal` no longer keeps
the `return` token (`f0f51e7`). `returnSignal.Error()` now only says that the
resolver was skipped, which a caller can cause and the user cannot. The rest of the
decision stands, and `break` can still use the same mechanism.
