# ADR-028: a function keeps the environment it was declared in

Date: 2026-11-27

## Context

The first version of `Function.Call` made the call's environment a child of the
global scope. A function declared inside another function or block then could not
see the variables around it, and the book's `makeCounter` failed with
"Undefined variable 'i'".

## Decision

- `Function` holds `closure *Environment`, the interpreter's current environment
  when the declaration ran. `Call` makes the new environment a child of the
  closure.
- The closure is held by reference, not copied. The function sees later changes
  to those variables, and it finds its own name, which the declaration defined in
  that same environment, so recursion needs no special case.
- The change was test first: 11 closure cases were written and 10 failed with
  the book's message before the three-line fix (`579d27e`).
- `Interpreter.globals`, added for the first version, became unused and was
  removed. Chapter 11 needs it again for the resolver.

## Alternatives considered

- **The caller's environment as parent** (dynamic scope): a name is found where
  the function is called, not where it is written.
- **Copy the captured variables** into the call: two functions declared together
  (`inc` and `get`) could no longer share one variable, and a function could not
  see its own name.

## Consequences

- Known leak, pinned on purpose by `TestInterpretKnownScopingLeakOfClosures`: a
  variable declared later in the same environment changes what an earlier written
  name refers to, so one call prints `global` and the next prints `block`. The
  book calls it a tiny bit of dynamic scoping; chapter 11's resolver fixes it and
  the test then expects `global` twice.
- A loop variable is one variable for the whole loop: functions created in a
  `for` body all see its final value (the probe printed 3). Go 1.22 changed `for`
  to one variable per iteration for this reason; here a fix would need a new
  environment per iteration in `desugarFor`.

## Concept

SE_03 — lexical versus dynamic scope, closures, first-class functions. SE_10 — a
bug fix starts with a failing test; a known limit is pinned by a test so that
fixing it later is a visible change.

## Update 2026-11-27 (chapter 11)

The known leak is fixed by the resolver (ADR-029). The test that pinned it was
flipped and renamed `TestInterpretClosureKeepsTheVariableItWasWrittenWith`: the
two calls now both print `global`. `Interpreter.globals` came back in `d5fa24c`,
because a variable use the resolver left out of its table is a global. The loop
variable limit under Consequences is unchanged.
