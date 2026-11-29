# ADR-022: the interpreter fuzz target skips programs with loops

Date: 2026-11-26

## Context

With `while` and `for` the language is Turing-complete, so `while (true) {}` is
a valid program that never stops, and no analysis can tell in general which
programs stop. `FuzzInterpret` scanned, parsed and ran arbitrary text; a run
that hangs on such an input finds nothing and blocks the fuzzer.

## Decision

- `FuzzInterpret` returns early when the tokens contain `while` or `for`
  (`containsLoop`). Programs with `if`, `and`, `or`, variables and blocks are
  still run, because without functions a program can only loop through those two
  keywords.
- Parsing of loop programs is still fuzzed by `FuzzParse`, which now has seeds
  for `if`, `while`, `for`, `and` and `or`. Execution of each loop is tested with
  terminating programs.
- The interpreter has no step limit. Chapter 10 adds recursion, which breaks the
  assumption that only two keywords can loop.
- Two 25-second runs after the change: about 1.2 million executions of
  `FuzzInterpret` and 1.3 million of `FuzzParse`, no failure.

## Alternatives considered

- **Remove the interpreter from the fuzz target** (the first plan, D36): safe,
  but variables, blocks, `if` and `and`/`or` would lose their panic check.
- **A step budget or `context.Context` in the interpreter**: a real feature that
  also protects users, but it adds a parameter to every method before there is a
  second reason for it.
- **A timeout around `Interpret`**: a goroutine that cannot be stopped keeps
  spinning, and the result depends on the machine, which is a flaky test.

## Consequences

- Loops are never executed with random input.
- A user program can run forever; only the operating system ends it.
- Chapter 10 needs a real answer (step or depth limit) before recursion.

## Concept

SE_10 — non-terminating and non-deterministic tests; a fuzz target must always
finish. SE_03 — Turing-completeness and the halting problem, the chapter's
opening point.

## Update 2026-11-27

Chapter 10 added `fun`, and with it recursion. ADR-025 adds a call depth limit, so
endless recursion is now a runtime error. The depth limit does not bound time, so
the filter was extended: `containsLoop` became `mayNotTerminate` and also skips
programs with `fun`. Without `while`, `for` and `fun` a program can only call
`clock` or something that is not callable, so it always stops. Two 25-second
runs after the change: about 5.2 million executions of `FuzzInterpret` and 6.9
million of `FuzzParse`, no failure.

## Update 2026-11-27 (chapter 11)

The resolver always terminates (ADR-029), so it needs no filter: `FuzzResolve`
runs every program the parser accepts, loops and functions included, and checks
that the only error is a `*resolver.Error`. `FuzzInterpret` now resolves before it
interprets and still skips programs with `while`, `for` or `fun`. Ceiling: depths
inside function scopes are not fuzzed, only covered by the behaviour and
end-to-end tests. Two 40-second runs: about 3.8 million executions of
`FuzzResolve` and 4.2 million of `FuzzInterpret`, no failure after the fix of
`a8ed2e2`.

## Update 2026-11-29 (chapter 12)

Chapter 12 adds `class`, and a method can recurse through `this` without any `fun`
token (`f() { this.f(); this.f(); }` makes an exponential number of calls), and an
`init` can make instances of its own class. `mayNotTerminate` therefore also skips
programs with `class` (D64). Property reads and writes on values that are not
instances are still fuzzed, because they cannot loop: the seeds `nil.x;`,
`nil.x = 1;` and `clock.x;` run the two runtime errors of `Get` and `Set`. Ceiling,
as for `fun`: the scope that holds `this` is not fuzzed, only covered by the
behaviour and end-to-end tests; `FuzzParse` and `FuzzResolve` have class seeds and
do cover those programs. Three 40-second runs: about 10.9 million executions of
`FuzzParse`, 8.8 million of `FuzzResolve` and 8.3 million of `FuzzInterpret`, no
failure.

## Update 2026-11-29 (chapter 13)

Inheritance adds `<` and `super` but no new way to loop: a subclass is a class, and
`mayNotTerminate` already skips every program with `class` (D64), so `FuzzInterpret`
keeps its filter (D77). The seeds grew. `FuzzParse` has seeds for the superclass
clause and for every shape of `super`; `FuzzResolve` has seeds for a class that names
itself, `super` outside a class, in a class without a superclass, in nested classes
and in a function inside a method; `FuzzInterpret` has `super` seeds that the
resolver rejects. Ceiling, as for `this`: the scope that holds `super` is not fuzzed
at run time, only covered by the behaviour and end-to-end tests. Two 40-second runs:
about 1.79 million executions of `FuzzParse` and 1.90 million of `FuzzResolve`, no
failure. The 40-second run of `FuzzInterpret` was not made for this chapter; its
seeds run with every `go test`.
