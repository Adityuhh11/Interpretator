# ADR-040: the `%` operator takes its sign from the left operand, like `math.Mod`

Date: 2026-12-02

Status: Accepted

## Context

Lox has `+ - * /` and no way to ask for a remainder. A loop that needs "every third
item" or a wrap-around index has to compute `a - b * floor(a / b)` by hand, and Lox
has no `floor`. The language has one number type, `float64` (ADR-010, ADR-013), so the
operator has to be defined on floats.

## Decision

- `%` is a binary operator at the same precedence level as `*` and `/`, and groups
  from the left: `1 + 5 % 3` is `(+ 1 (% 5 3))` and `8 / 4 % 3` is `(% (/ 8 4) 3)`.
- Both operands must be numbers: anything else is "Operands must be numbers." at the
  operator, the message `-`, `*` and `/` already use.
- A right operand of zero (including `-0`) is the runtime error "Division by zero."
  at the operator, like `/`. The type check comes first, as it does for `/`.
- The result is `math.Mod(left, right)`: it has the sign of the left operand, so
  `7 % 3` is `1`, `-7 % 3` is `-1` and `7.5 % 2` is `1.5`.

## Alternatives considered

- **Integer-only remainder:** rejected. Lox has only `float64`, so an integer-only
  operator would need a second kind of runtime error ("Operands must be integers.")
  and a rule for where a number counts as an integer, for the sake of one operator.
- **No operator, a native `mod` function instead:** rejected. It would work, but
  every other arithmetic operation is an operator, and a function call cannot share
  the precedence rules that make `a + b % c` read like the other languages.
- **A result with the sign of the right operand (Python's `%`):** rejected. Go's
  `math.Mod` is already in the standard library and the behaviour is the one a C or
  Java programmer expects; a floored modulo would need extra code and a second
  rule to explain.

## Consequences

- One new token (`PERCENT`), one new line in the scanner's table of single-character
  tokens, one more operator in the parser's `factor` level and one new case in the
  evaluator. The resolver and the AST do not change: `%` is another `ast.Binary`.
- `Division by zero.` is now raised from two places. If the message ever changes, it
  changes twice.
- Every behaviour above has a test in the package that owns it, and an end-to-end
  program (`remainder.src`) that ends with the zero case and exit code 70.

## Concept

SE_03 — operator semantics are a language-design decision: the sign rule, the zero
rule and the precedence are the contract, not an accident of the host language.
SE_10 — the change was made test first, in red/green steps, one pipeline stage at a
time; the red and green commits are visible in the pull request's checks.
