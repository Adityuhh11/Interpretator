# ADR-010: A Lox value is a Go `any` holding a float64, string, bool or nil

Date: 2026-11-12

## Context

The book's interpreter represents every Lox value as a Java `Object`: `null`
for nil, `Boolean`, `Double`, `String`. It finds the type with `instanceof`.
ADR-004 already made `Literal.Value` and `Token.Literal` an `any` and left a
note to revisit it when the evaluator arrived, because `Evaluate` needs one
type for everything it returns.

## Decision

- A Lox value is a plain `any` holding exactly one of `float64`, `string`,
  `bool` or `nil`. The scanner already produces these types, so nothing is
  converted when a literal is evaluated.
- Code finds the type with a type switch (`isTruthy`, `Stringify`, `add`) or a
  comma-ok assertion (`numberOperands`, unary `-`).
- A `nil` value is the Lox value nil. Failure is only ever signalled by the
  error result of `Evaluate`, never by a nil value.
- `Stringify` and `Evaluate` panic on any other Go type. Only a bug in our own
  code can produce one (same rule as ADR-005).

## Alternatives considered

- **A sealed `Value` interface with `Number`, `String`, `Bool` and `Nil`
  types**: the compiler would close the set of types, but every literal would
  be wrapped and every operation would unwrap, for a set of four types that
  never changes.
- **A tagged struct (`Kind` plus one field per type)**: no interface, but every
  value carries unused fields and reading the wrong field is silent.

## Consequences

- The compiler cannot stop a stray `int` from being returned. The `default`
  branches panic, and `FuzzEvaluate` asserts that every result is one of the
  four types.
- Function and instance values in chapters 10 to 12 will be pointer types
  stored in the same `any`. `Stringify` and equality will need a case for them.
- Equality is `left == right` on two `any` values (ADR-012), which panics if
  both hold an uncomparable type such as a slice or a map. Pointers are
  comparable, so the future values must be pointers.

## Concept

SE_03 — dynamic typing: the value carries its type at run time and the
operation checks it, while the Go code around it is statically typed. SE_08 —
Beck's fourth rule, fewest elements.
