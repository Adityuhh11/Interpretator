# ADR-023: calls run values that implement `Callable`, used as pointers

Date: 2026-11-27

## Context

A call expression needs a new kind of runtime value. Two kinds exist in chapter
10, user functions and native functions such as `clock`, and chapter 12 adds
classes. Values are `any` with a type switch (ADR-010), and equality is `==` on
two `any` values.

## Decision

- `eval.Callable` is an interface with `Arity() int`, `Call(*Interpreter, []any)
  (any, error)` and `String()` (it embeds `fmt.Stringer`). It is defined in
  package `eval`, where calls are evaluated, not next to its implementations.
- `*Function` (a declared function) and `*NativeFunction` (a Go func with an
  arity) implement it. Both are always used through a pointer.
- `Stringify` has one `case Callable` and prints `<fn name>` or `<native fn>`.
- Values stay `any`. The set of value types is open: a new implementation of
  `Callable` needs no change to `Stringify` or `isTruthy`.

## Alternatives considered

- **A sealed `Value` interface** wrapping every value: closed and checked by the
  compiler, but it reopens ADR-010 and wraps numbers and strings for one new case.
- **A plain `func([]any) any` as the value**: no arity, no name to print, and
  comparing two func values with `==` panics at run time.
- **`case fmt.Stringer` in `Stringify`** (the first plan): any type with a
  `String` method would be accepted, and nothing forces a callable to have one.
  Embedding `fmt.Stringer` in `Callable` makes the compiler check it.

## Consequences

- `==` on `any` panics when the dynamic type is a struct holding a func field.
  With pointers, `==` compares identity and never panics.
  `TestNativeFunctionEquality` pins this, and `TestInterpretFunctionValues` pins
  that a function equals only itself: each run of the same declaration makes a
  new function.
- `Call` trusts that `evaluateCall` already checked the argument count, so a
  direct caller must do the same check.
- Chapter 12 adds a third implementation (a class) without touching the others.

## Concept

SE_03 — functions as first-class values; identity versus structural equality.
SE_08 — an interface belongs to its consumer. SE_10 — a test that pins a runtime
panic which would otherwise only appear in a program.

## Update 2026-11-29 (chapter 12)

A class is the third `Callable`, as planned, and `*Class` and `*Function` were not
touched to add it. One thing changed: `Stringify` now has `case fmt.Stringer`, not
`case Callable`, because an instance prints but is not callable (ADR-032, D55).
`Callable` still embeds `fmt.Stringer`, so the compiler still rejects a callable
without `String`. The arity of a class is the arity of its `init` (ADR-034).
