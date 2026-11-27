# ADR-025: a call depth limit turns runaway recursion into a runtime error

Date: 2026-11-27

## Context

ADR-022 left open that recursion needs a real answer. A Lox call uses several Go
stack frames, and a Go program that exhausts its stack ends with
`fatal error: stack overflow`, which cannot be recovered. `fun f() { f(); } f();`
would end the whole process, and would end a fuzz run too.

## Decision

- `Interpreter.callDepth` counts the calls that are running. It is mutable state
  like `environment` (ADR-015), changed in `evaluateCall` and restored with
  `defer`, so it also goes down when a call fails or returns.
- `maxCallDepth` is 1000. The call that would be the 1001st gives the runtime
  error "Stack overflow." at its closing `)`.
- Tests sit on both sides of the limit: `count(999)` makes 1000 nested calls and
  runs, `count(1000)` fails. 3000 calls one after another run, which proves the
  count is not the number of calls made so far.
- `FuzzInterpret` skips programs with `while`, `for` or `fun`
  (`mayNotTerminate`).

## Alternatives considered

- **No limit** (jlox lets the JVM throw `StackOverflowError`): here the process
  would die with exit 2 and no message from the interpreter.
- **A step budget or `context.Context`**: bounds time as well as depth, but adds
  a parameter to every method. It is the next step if the limit proves too weak.
- **A timeout around `Interpret`**: the goroutine cannot be stopped and the
  result depends on the machine.

## Consequences

- Endless recursion ends with exit 70 and a message. The real binary does this
  (`stack_overflow.src`).
- The limit bounds depth, not time. `f(18)` with two recursive calls per call is
  about 524,000 calls and took 0.17 s; `f(60)` would never finish. That is why
  the fuzz filter skips `fun`, and why function execution never sees random input.
- 1000 is a choice, not a measurement: far below what Go's stack allows (the
  tests run at depth 1000 under `-race`) and above what a sensible program needs.
- Nesting depth in the parser and in expressions is still unlimited.

## Concept

SE_03 — recursion, the call stack, the halting problem. SE_10 — boundary tests on
both sides of a limit, and a fuzz target that must finish.
