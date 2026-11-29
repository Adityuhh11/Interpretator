# ADR-030: the interpreter trusts the resolved depths

Date: 2026-11-27

## Context

The depths made by the resolver (ADR-029) have to reach the interpreter, and the
interpreter then reads a variable "N environments out" without searching. If N is
wrong, the lookup would read some other variable, or none.

## Decision

- The table is passed in: `Interpret(statements, locals)` (D46). The new
  parameter makes it a compile error to forget the resolver, where a setter
  called before `Interpret` would be a silent mistake.
- `Interpret` adds the new depths to the table it already has with `maps.Copy`
  instead of replacing it. Functions made by an earlier call keep running later,
  and they need their own depths. Node pointers are the keys, so two programs
  never collide. `TestInterpretKeepsTheDepthsOfAnEarlierProgram` (`9348d59`) pins
  this; replacing the table instead passed every earlier test, so the gap was
  found by changing the code, not by a failure.
- The lookup trusts the depth (D51). `Environment.GetAt` and `AssignAt` take a
  distance and a name, return no error, and panic when the distance leaves the
  chain or the name is missing. That is an internal bug, never a mistake in the
  user's program, and AGENTS.md says user errors are values and internal ones may
  panic. They are exported so that the environment tests stay black box.
- A variable use that is not in the table is a global and is looked up by name in
  `Interpreter.globals`, where it can fail for the user ("Undefined variable").
- `FuzzInterpret` runs the resolver first, so that a disagreement between the two
  would be found by the fuzzer.

## Alternatives considered

- **`interpreter.Resolve(locals)` before `Interpret`:** two calls that must come
  in the right order.
- **`Interpret` calls the resolver itself:** `eval` would own two kinds of error,
  and `main` could not give resolution errors their own exit code (ADR-031).
- **A checked lookup that returns an error for a wrong depth:** it would turn a
  bug into a message the user cannot act on.

## Consequences

- The fuzzer proved the contract worth having: it found a program whose use
  resolved to a variable that did not exist yet (`{var a=a=0;}`), and `AssignAt`
  panicked instead of quietly creating the variable as the book's code does. The
  resolver was fixed (ADR-031, `a8ed2e2`).
- A caller that passes `nil` makes every variable a global. Nothing panics, so the
  tests must resolve first; the test helper `interpret` does.
- `FuzzInterpret` still skips programs with `fun` and loops (ADR-022), so
  agreement of depths inside function scopes is covered by the behaviour tests
  and the end-to-end programs, not by the fuzzer.

## Concept

SE_03 — static analysis result consumed by the evaluator, an invariant between two
stages. SE_08 — design by contract: internal errors panic, user errors are values.
SE_10 — fuzzing finds violations of a contract; mutation checking found a missing
test.

## Update 2026-11-29 (chapter 13)

`super` is one more use that trusts its depth: `evaluateSuper` reads `super` at the
recorded distance and `this` one scope nearer. A wrong depth panics in `GetAt` with
the variable name and the distance, and the type assertions after it cannot fail
(ADR-037). What keeps this safe for users is the resolver check "A class can't
inherit from itself." (ADR-038): without it a local class would be recorded as its
own superclass at depth 0, and evaluating it would crash.
