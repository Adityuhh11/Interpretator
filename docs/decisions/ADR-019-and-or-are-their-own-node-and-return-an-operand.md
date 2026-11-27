# ADR-019: `and` and `or` are their own node and return one of their operands

Date: 2026-11-26

## Context

`and` and `or` look like binary operators, but they must not always evaluate
their right side: `false and 1 / 0` is `false`, not an error, and a skipped
assignment must stay skipped. The book adds a `Logical` node for this. The
other open question is the result: a Go-style `||` returns a bool, a dynamically
typed language can return the operand that decided the outcome.

## Decision

- `*ast.Logical{Left, Operator, Right}` is a separate node from `*ast.Binary`.
- `eval.evaluateLogical` evaluates the left side first. For `or` a truthy left
  is the result, for `and` a falsey left is the result, and the right side is
  not evaluated. Otherwise the result is whatever the right side gives, value or
  error.
- The result is the operand itself, not a bool: `"hi" or 2` is `"hi"`,
  `nil or "yes"` is `"yes"`, `0 or 1` is `0`. Truthiness is `isTruthy` (D20):
  only `nil` and `false` are falsey.
- Precedence, lowest first: assignment, `or`, `and`, equality. `assignment` now
  falls through to `logic_or`. Both rules are left associative and share
  `leftAssociative` with the binary rules through a node-builder parameter.
- An operator that is neither `or` nor `and` panics in `evaluateLogical`, like
  the unary and binary cases (ADR-005): only a bug can build such a node.

## Alternatives considered

- **Reuse `Binary` and branch inside `evaluateBinary`**: no new node, but
  `evaluateBinary` evaluates both operands before it looks at the operator, so
  it would need an early path for two operators and would stop being one simple
  rule.
- **Return a bool**: simpler to explain, but the "default value" idiom
  (`var b = a or 5;`) would not work and the node would convert a value it
  already has.
- **Parse `or` and `and` with two hand-written loops**: done first (`20ab13a`)
  and removed after review (`af72de7`) by giving `leftAssociative` a builder
  parameter.

## Consequences

- Every operation over `Expr` needs a case for `Logical`. `ast.Print` and
  `eval.Evaluate` have one; `ast.PrintRPN` does not and panics on it (found in
  review, see the journal).
- A skipped side has no effect the program can see; tests prove it with an
  assignment and with a runtime error on the skipped side.
- The result of `and` and `or` has the right truthiness but not always the
  type of a bool, so `print true and 1;` prints `1`.

## Concept

SE_03 — short-circuit evaluation as control flow inside an expression;
truthiness in a dynamically typed language. SE_08 — Parameterize Function
removed the duplicated loop. SE_10 — a skipped operand is observable, so it has
to be tested with a side effect.
